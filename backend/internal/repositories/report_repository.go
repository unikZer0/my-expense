package repositories

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"myexpense/backend/internal/models"
)

type ReportRepository struct{ Pool *pgxpool.Pool }

// Coarse instant bounds retain the date-index benefit; the local-date predicate is authoritative,
// including skipped/repeated midnight transitions and differences from the Go timezone database.
const reportWhere = ` WHERE e.user_id=$1
 AND e.expense_date >= ($2::date::timestamp AT TIME ZONE $6::text)-interval '48 hours'
 AND e.expense_date < (($3::date+1)::timestamp AT TIME ZONE $6::text)+interval '48 hours'
 AND (e.expense_date AT TIME ZONE $6::text)::date BETWEEN $2::date AND $3::date
 AND e.currency=$4 AND ($5::uuid IS NULL OR e.category_id=$5::uuid)`

func (r *ReportRepository) Query(ctx context.Context, owner string, f models.ReportFilter) (models.Report, error) {
	report := models.Report{Period: f.Period, StartDate: f.StartDate, EndDate: f.EndDate, Timezone: f.Timezone, Currency: f.Currency, CategoryID: f.CategoryID, Rows: []models.ReportRow{}, Categories: []models.ReportCategory{}}
	tx, err := r.Pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return report, err
	}
	defer tx.Rollback(ctx)
	var active bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id=$1 AND status='active')`, owner).Scan(&active); err != nil {
		return report, err
	}
	if !active {
		return report, models.ErrUnauthorized
	}
	args := []any{owner, f.StartDate, f.EndDate, f.Currency, f.CategoryID, f.Timezone, models.ExpenseSearchTerms(f.Search)}
	where := reportWhere + ` AND (cardinality($7::text[])=0 OR EXISTS(SELECT 1 FROM unnest($7::text[]) AS needle(term) WHERE ((left(needle.term,7)='@label:' AND md5(lower(e.description))=substring(needle.term from 8)) OR (left(needle.term,7)<>'@label:' AND strpos(lower(e.description||' '||e.notes),needle.term)>0))))`
	err = tx.QueryRow(ctx, `SELECT round(COALESCE(sum(e.amount),0),4)::text,count(*),round(COALESCE(avg(e.amount),0),4)::text FROM expenses e`+where, args...).Scan(&report.Total, &report.Count, &report.Average)
	if err != nil {
		return report, err
	}
	categories, err := tx.Query(ctx, `SELECT e.category_id::text,COALESCE(c.name,''),(c.id IS NOT NULL),round(sum(e.amount),4)::text,count(*),round(sum(e.amount)*100/sum(sum(e.amount)) OVER(),2)::text FROM expenses e LEFT JOIN categories c ON c.id=e.category_id AND (c.user_id=$1 OR c.user_id IS NULL)`+where+` GROUP BY e.category_id,c.id,c.name ORDER BY sum(e.amount) DESC,e.category_id`, args...)
	if err != nil {
		return report, err
	}
	for categories.Next() {
		var category models.ReportCategory
		if err = categories.Scan(&category.CategoryID, &category.Name, &category.Available, &category.Total, &category.Count, &category.Percentage); err != nil {
			categories.Close()
			return report, err
		}
		report.Categories = append(report.Categories, category)
	}
	categories.Close()
	if err = categories.Err(); err != nil {
		return report, err
	}
	if f.Period == "summary" {
		report.Rows = append(report.Rows, models.ReportRow{StartDate: f.StartDate, EndDate: f.EndDate, Total: report.Total, Count: report.Count, Average: report.Average})
		return report, tx.Commit(ctx)
	}
	unit, step := "day", "1 day"
	if f.Period == "weekly" {
		unit, step = "week", "1 week"
	}
	if f.Period == "monthly" {
		unit, step = "month", "1 month"
	}
	args = append(args, unit, f.StartDate, f.EndDate, step)
	rows, err := tx.Query(ctx, `WITH grouped AS (
 SELECT date_trunc($8::text,e.expense_date AT TIME ZONE $6::text)::date AS bucket,sum(e.amount) AS total,count(*) AS count,avg(e.amount) AS average
 FROM expenses e`+where+` GROUP BY 1
 ), buckets AS (
 SELECT generate_series(date_trunc($8::text,$9::timestamp),date_trunc($8::text,$10::timestamp),$11::interval)::date AS bucket
 ) SELECT b.bucket::text,(b.bucket+$11::interval-interval '1 day')::date::text,round(COALESCE(g.total,0),4)::text,COALESCE(g.count,0),round(COALESCE(g.average,0),4)::text,
 (b.bucket<$9::date OR (b.bucket+$11::interval-interval '1 day')::date>$10::date)
 FROM buckets b LEFT JOIN grouped g USING(bucket) ORDER BY b.bucket`, args...)
	if err != nil {
		return report, err
	}
	for rows.Next() {
		var row models.ReportRow
		if err = rows.Scan(&row.StartDate, &row.EndDate, &row.Total, &row.Count, &row.Average, &row.Partial); err != nil {
			rows.Close()
			return report, err
		}
		report.Rows = append(report.Rows, row)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return report, err
	}
	return report, tx.Commit(ctx)
}
