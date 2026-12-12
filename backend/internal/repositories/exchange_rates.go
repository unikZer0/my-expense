package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"io"
	"math/big"
	"myexpense/backend/internal/models"
	"net/http"
	"strings"
	"time"
)

type ExchangeRates struct {
	Pool   *pgxpool.Pool
	Client *http.Client
}

func (r *ExchangeRates) Day(ctx context.Context, date string) (map[string]string, string, error) {
	parsed, err := time.Parse("2006-01-02", date)
	if err != nil || parsed.Format("2006-01-02") != date {
		return nil, "", models.ErrExchangeUnavailable
	}
	var raw []byte
	var source string
	err = r.Pool.QueryRow(ctx, `SELECT rates,source FROM exchange_rate_days WHERE rate_date=$1`, date).Scan(&raw, &source)
	if err == nil {
		rates, ok := decodeExchangeRates(raw)
		if ok {
			return rates, source, nil
		}
	}
	client := r.Client
	if client == nil {
		client = &http.Client{Timeout: 6 * time.Second}
	}
	urls := []string{fmt.Sprintf("https://cdn.jsdelivr.net/npm/@fawazahmed0/currency-api@%s/v1/currencies/usd.min.json", date), fmt.Sprintf("https://%s.currency-api.pages.dev/v1/currencies/usd.min.json", date)}
	for _, endpoint := range urls {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			continue
		}
		response, err := client.Do(req)
		if err != nil {
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(response.Body, 256*1024))
		response.Body.Close()
		if response.StatusCode != 200 || readErr != nil {
			continue
		}
		var day struct {
			Date string          `json:"date"`
			USD  json.RawMessage `json:"usd"`
		}
		if json.Unmarshal(body, &day) != nil || day.Date != date {
			continue
		}
		_, ok := decodeExchangeRates(day.USD)
		if !ok {
			continue
		}
		source = "fawazahmed0/currency-api"
		_, err = r.Pool.Exec(ctx, `INSERT INTO exchange_rate_days(rate_date,source,rates) VALUES($1,$2,$3::jsonb) ON CONFLICT(rate_date) DO NOTHING`, date, source, string(day.USD))
		if err != nil {
			return nil, "", err
		}
		if err := r.Pool.QueryRow(ctx, `SELECT rates,source FROM exchange_rate_days WHERE rate_date=$1`, date).Scan(&raw, &source); err != nil {
			return nil, "", err
		}
		pinned, ok := decodeExchangeRates(raw)
		if !ok {
			return nil, "", models.ErrExchangeUnavailable
		}
		return pinned, source, nil
	}
	return nil, "", models.ErrExchangeUnavailable
}
func decodeExchangeRates(raw []byte) (map[string]string, bool) {
	var values map[string]json.Number
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.UseNumber()
	if decoder.Decode(&values) != nil || len(values) == 0 {
		return nil, false
	}
	rates := map[string]string{}
	for key, value := range values {
		if len(value.String()) > 64 {
			continue
		}
		n, ok := new(big.Rat).SetString(value.String())
		if !ok || n.Sign() <= 0 {
			continue
		}
		rates[strings.ToUpper(key)] = n.RatString()
	}
	if rates["USD"] != "1" {
		return nil, false
	}
	return rates, true
}
func (r *ReportRepository) ConversionEntries(ctx context.Context, owner string, f models.ReportFilter) ([]models.ConversionEntry, error) {
	where := reportWhere
	where = strings.Replace(where, "AND e.currency=$4", "AND ($4::text IS NOT NULL)", 1)
	where += ` AND (cardinality($7::text[])=0 OR EXISTS(SELECT 1 FROM unnest($7::text[]) AS needle(term) WHERE ((left(needle.term,7)='@label:' AND md5(lower(e.description))=substring(needle.term from 8)) OR (left(needle.term,7)<>'@label:' AND strpos(lower(e.description||' '||e.notes),needle.term)>0)))) AND EXISTS(SELECT 1 FROM users WHERE id=$1 AND status='active')`
	rows, err := r.Pool.Query(ctx, `SELECT e.id::text,e.amount::text,e.currency,e.expense_date,e.category_id::text,COALESCE(c.name,''),(c.id IS NOT NULL) FROM expenses e LEFT JOIN categories c ON c.id=e.category_id AND (c.user_id=$1 OR c.user_id IS NULL)`+where+` ORDER BY e.expense_date,e.id LIMIT 10001`, owner, f.StartDate, f.EndDate, f.Currency, f.CategoryID, f.Timezone, models.ExpenseSearchTerms(f.Search))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := []models.ConversionEntry{}
	for rows.Next() {
		var entry models.ConversionEntry
		if err := rows.Scan(&entry.ID, &entry.Amount, &entry.Currency, &entry.Date, &entry.CategoryID, &entry.CategoryName, &entry.CategoryAvailable); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	if len(entries) > 10000 {
		return nil, models.ErrExchangeUnavailable
	}
	return entries, rows.Err()
}
