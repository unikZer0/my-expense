package services

import (
	"context"
	"math/big"
	"myexpense/backend/internal/models"
	"sort"
	"sync"
	"time"
)

type ExchangeRateProvider interface {
	Day(context.Context, string) (map[string]string, string, error)
}
type conversionRepository interface {
	ConversionEntries(context.Context, string, models.ReportFilter) ([]models.ConversionEntry, error)
}
type rateDay struct {
	rates  map[string]string
	source string
}

func (s *ReportService) convertedReport(ctx context.Context, owner string, f models.ReportFilter) (models.Report, error) {
	repo, ok := s.Repo.(conversionRepository)
	if !ok {
		return models.Report{}, models.ErrExchangeUnavailable
	}
	entries, err := repo.ConversionEntries(ctx, owner, f)
	if err != nil {
		return models.Report{}, err
	}
	loc, err := time.LoadLocation(f.Timezone)
	if err != nil {
		return models.Report{}, err
	}
	needed := map[string]bool{}
	for _, entry := range entries {
		if entry.Currency != f.Currency {
			needed[entry.Date.In(loc).Format("2006-01-02")] = true
		}
	}
	if len(needed) > 366 || (len(needed) > 0 && s.Rates == nil) {
		return models.Report{}, models.ErrExchangeUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	days := map[string]rateDay{}
	var mutex sync.Mutex
	var fetchErr error
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 6)
	for date := range needed {
		wg.Add(1)
		go func(date string) {
			defer wg.Done()
			select {
			case semaphore <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-semaphore }()
			rates, source, err := s.Rates.Day(ctx, date)
			mutex.Lock()
			defer mutex.Unlock()
			if err != nil {
				fetchErr = models.ErrExchangeUnavailable
				cancel()
				return
			}
			days[date] = rateDay{rates, source}
		}(date)
	}
	wg.Wait()
	if fetchErr != nil || ctx.Err() != nil || len(days) != len(needed) {
		return models.Report{}, models.ErrExchangeUnavailable
	}
	report := models.Report{Period: f.Period, StartDate: f.StartDate, EndDate: f.EndDate, Timezone: f.Timezone, Currency: f.Currency, CategoryID: f.CategoryID, Rows: []models.ReportRow{}, Categories: []models.ReportCategory{}, Conversion: &models.ReportConversion{Enabled: true, Rates: []models.ExchangeRate{}, Amounts: map[string]string{}}}
	total := new(big.Rat)
	type aggregate struct {
		sum   *big.Rat
		count int64
	}
	buckets := map[string]*aggregate{}
	categories := map[string]*aggregate{}
	metadata := map[string]models.ReportCategory{}
	rateKeys := map[string]bool{}
	bucketStart := func(day time.Time) time.Time {
		day = time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
		switch f.Period {
		case "weekly":
			return day.AddDate(0, 0, -(int(day.Weekday())+6)%7)
		case "monthly":
			return time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
		}
		return day
	}
	add := func(groups map[string]*aggregate, key string, amount *big.Rat) {
		if groups[key] == nil {
			groups[key] = &aggregate{sum: new(big.Rat)}
		}
		groups[key].sum.Add(groups[key].sum, amount)
		groups[key].count++
	}
	for _, entry := range entries {
		amount, ok := new(big.Rat).SetString(entry.Amount)
		if !ok {
			return models.Report{}, models.ErrExchangeUnavailable
		}
		rate := big.NewRat(1, 1)
		date := entry.Date.In(loc).Format("2006-01-02")
		if entry.Currency != f.Currency {
			day := days[date]
			from, validFrom := new(big.Rat).SetString(day.rates[entry.Currency])
			to, validTo := new(big.Rat).SetString(day.rates[f.Currency])
			if !validFrom || !validTo || from.Sign() <= 0 || to.Sign() <= 0 {
				return models.Report{}, models.ErrExchangeUnavailable
			}
			rate.Quo(to, from)
			key := date + entry.Currency
			if !rateKeys[key] {
				rateKeys[key] = true
				report.Conversion.Rates = append(report.Conversion.Rates, models.ExchangeRate{Date: date, From: entry.Currency, To: f.Currency, Rate: rate.FloatString(12), Source: day.source})
			}
		}
		converted := new(big.Rat).Mul(amount, rate)
		rounded := converted.FloatString(4)
		converted.SetString(rounded)
		report.Conversion.Amounts[entry.ID] = rounded
		total.Add(total, converted)
		add(buckets, bucketStart(entry.Date.In(loc)).Format("2006-01-02"), converted)
		add(categories, entry.CategoryID, converted)
		metadata[entry.CategoryID] = models.ReportCategory{CategoryID: entry.CategoryID, Name: entry.CategoryName, Available: entry.CategoryAvailable}
	}
	report.Count = int64(len(entries))
	report.Total = total.FloatString(4)
	report.Average = "0.0000"
	if report.Count > 0 {
		report.Average = new(big.Rat).Quo(total, big.NewRat(report.Count, 1)).FloatString(4)
	}
	for id, group := range categories {
		category := metadata[id]
		category.Total = group.sum.FloatString(4)
		category.Count = group.count
		category.Percentage = "0.00"
		if total.Sign() > 0 {
			category.Percentage = new(big.Rat).Mul(new(big.Rat).Quo(group.sum, total), big.NewRat(100, 1)).FloatString(2)
		}
		report.Categories = append(report.Categories, category)
	}
	sort.Slice(report.Categories, func(i, j int) bool {
		a, b := report.Categories[i], report.Categories[j]
		comparison := categories[a.CategoryID].sum.Cmp(categories[b.CategoryID].sum)
		if comparison == 0 {
			return a.CategoryID < b.CategoryID
		}
		return comparison > 0
	})
	sort.Slice(report.Conversion.Rates, func(i, j int) bool {
		a, b := report.Conversion.Rates[i], report.Conversion.Rates[j]
		if a.Date == b.Date {
			return a.From < b.From
		}
		return a.Date < b.Date
	})
	start, _ := time.Parse("2006-01-02", f.StartDate)
	end, _ := time.Parse("2006-01-02", f.EndDate)
	if f.Period == "summary" {
		report.Rows = append(report.Rows, models.ReportRow{StartDate: f.StartDate, EndDate: f.EndDate, Total: report.Total, Count: report.Count, Average: report.Average})
		return report, nil
	}
	for day := bucketStart(start); !day.After(end); {
		next := day.AddDate(0, 0, 1)
		if f.Period == "weekly" {
			next = day.AddDate(0, 0, 7)
		}
		if f.Period == "monthly" {
			next = day.AddDate(0, 1, 0)
		}
		row := models.ReportRow{StartDate: day.Format("2006-01-02"), EndDate: next.AddDate(0, 0, -1).Format("2006-01-02"), Total: "0.0000", Average: "0.0000", Partial: day.Before(start) || next.AddDate(0, 0, -1).After(end)}
		if group := buckets[row.StartDate]; group != nil {
			row.Total = group.sum.FloatString(4)
			row.Count = group.count
			row.Average = new(big.Rat).Quo(group.sum, big.NewRat(group.count, 1)).FloatString(4)
		}
		report.Rows = append(report.Rows, row)
		day = next
	}
	return report, nil
}
