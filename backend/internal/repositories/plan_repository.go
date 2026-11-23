package repositories

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"myexpense/backend/internal/models"
	"myexpense/backend/internal/services"
	"time"
)

type PlanRepository struct{ Pool *pgxpool.Pool }

const planQuery = `SELECT p.id::text,p.kind,p.name,p.amount::text,p.currency,COALESCE(p.category_id::text,'') AS category_id,p.plan_date::text,p.frequency,p.enabled,p.timezone,p.anchor_day,round(s.spent,4)::text,round(p.amount-s.spent,4)::text,round(s.spent*100/p.amount,2)::text FROM plans p CROSS JOIN LATERAL(SELECT CASE WHEN p.kind='budget' THEN COALESCE(sum(e.amount),0) ELSE 0 END AS spent FROM expenses e WHERE e.user_id=p.user_id AND (p.category_id IS NULL OR e.category_id=p.category_id) AND e.currency=p.currency AND e.expense_date>=(p.plan_date::timestamp AT TIME ZONE p.timezone)-interval '48 hours' AND e.expense_date<((p.plan_date+interval '1 month')::timestamp AT TIME ZONE p.timezone)+interval '48 hours' AND (e.expense_date AT TIME ZONE p.timezone)::date>=p.plan_date AND (e.expense_date AT TIME ZONE p.timezone)::date<(p.plan_date+interval '1 month')::date) s WHERE p.user_id=$1 AND p.kind=$2 AND EXISTS(SELECT 1 FROM users WHERE id=$1 AND status='active')`

func scanPlan(row pgx.Row) (models.Plan, error) {
	var p models.Plan
	err := row.Scan(&p.ID, &p.Kind, &p.Name, &p.Amount, &p.Currency, &p.CategoryID, &p.Date, &p.Frequency, &p.Enabled, &p.Timezone, &p.AnchorDay, &p.Spent, &p.Remaining, &p.Percentage)
	if errors.Is(err, pgx.ErrNoRows) {
		err = models.ErrPlanNotFound
	}
	return p, err
}
func (r *PlanRepository) List(ctx context.Context, owner, kind string) ([]models.Plan, error) {
	rows, err := r.Pool.Query(ctx, planQuery+` ORDER BY p.plan_date,p.created_at,p.id`, owner, kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []models.Plan{}
	for rows.Next() {
		p, err := scanPlan(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, rows.Err()
}
func (r *PlanRepository) Get(ctx context.Context, owner, kind, id string) (models.Plan, error) {
	return scanPlan(r.Pool.QueryRow(ctx, planQuery+` AND p.id=$3`, owner, kind, id))
}
func (r *PlanRepository) Save(ctx context.Context, owner string, p models.Plan) (models.Plan, error) {
	tx, err := (&CategoryRepository{Pool: r.Pool}).begin(ctx, owner)
	if err != nil {
		return p, err
	}
	defer tx.Rollback(ctx)
	if p.CategoryID != "" {
		var category string
		if err = tx.QueryRow(ctx, `SELECT id::text FROM categories WHERE id=$2 AND (user_id=$1 OR user_id IS NULL) FOR KEY SHARE`, owner, p.CategoryID).Scan(&category); errors.Is(err, pgx.ErrNoRows) {
			return p, models.ErrExpenseCategory
		} else if err != nil {
			return p, err
		}
	}
	if p.ID == "" {
		var count int
		if err = tx.QueryRow(ctx, `SELECT count(*) FROM plans WHERE user_id=$1`, owner).Scan(&count); err != nil {
			return p, err
		}
		if count >= 500 {
			return p, models.ErrPlanConflict
		}
		err = tx.QueryRow(ctx, `INSERT INTO plans(user_id,kind,name,amount,currency,category_id,plan_date,frequency,enabled,timezone,anchor_day) VALUES($1,$2,$3,$4::numeric,$5,NULLIF($6,'')::uuid,$7::date,$8,$9,$10,$11) RETURNING id::text`, owner, p.Kind, p.Name, p.Amount, p.Currency, p.CategoryID, p.Date, p.Frequency, p.Enabled, p.Timezone, p.AnchorDay).Scan(&p.ID)
	} else {
		var tag pgconn.CommandTag
		tag, err = tx.Exec(ctx, `UPDATE plans SET name=$4,amount=$5::numeric,currency=$6,category_id=NULLIF($7,'')::uuid,plan_date=$8::date,frequency=$9,enabled=$10,anchor_day=$11,updated_at=clock_timestamp() WHERE user_id=$1 AND kind=$2 AND id=$3`, owner, p.Kind, p.ID, p.Name, p.Amount, p.Currency, p.CategoryID, p.Date, p.Frequency, p.Enabled, p.AnchorDay)
		if err == nil && tag.RowsAffected() == 0 {
			return p, models.ErrPlanNotFound
		}
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return p, models.ErrPlanConflict
	}
	if err != nil {
		return p, err
	}
	if err = tx.Commit(ctx); err != nil {
		return p, err
	}
	return r.Get(ctx, owner, p.Kind, p.ID)
}
func (r *PlanRepository) Delete(ctx context.Context, owner, kind, id string) error {
	tx, err := (&CategoryRepository{Pool: r.Pool}).begin(ctx, owner)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `DELETE FROM plans WHERE user_id=$1 AND kind=$2 AND id=$3`, owner, kind, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return models.ErrPlanNotFound
	}
	return tx.Commit(ctx)
}

// The owner lock matches CRUD lock ordering; occurrence creation and advancement
// commit together, so concurrent workers and restarts cannot duplicate a date.
func (r *PlanRepository) GenerateDue(ctx context.Context) (bool, error) {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	var owner string
	err = tx.QueryRow(ctx, `SELECT u.id::text FROM users u WHERE u.status='active' AND EXISTS(SELECT 1 FROM plans p WHERE p.user_id=u.id AND p.kind='recurring' AND p.enabled AND p.plan_date<=(clock_timestamp() AT TIME ZONE p.timezone)::date) ORDER BY u.id FOR UPDATE OF u SKIP LOCKED LIMIT 1`).Scan(&owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var p models.Plan
	err = tx.QueryRow(ctx, `SELECT id::text,name,amount::text,currency,category_id::text,plan_date::text,frequency,timezone,anchor_day FROM plans WHERE user_id=$1 AND kind='recurring' AND enabled AND plan_date<=(clock_timestamp() AT TIME ZONE timezone)::date ORDER BY plan_date,id FOR UPDATE LIMIT 1`, owner).Scan(&p.ID, &p.Name, &p.Amount, &p.Currency, &p.CategoryID, &p.Date, &p.Frequency, &p.Timezone, &p.AnchorDay)
	if err != nil {
		return false, err
	}
	var expenseID string
	err = tx.QueryRow(ctx, `INSERT INTO expenses(user_id,amount,currency,description,category_id,expense_date,notes) SELECT $1,$2::numeric,$3,$4,$5,($6::date::timestamp AT TIME ZONE $7),'Recurring expense' WHERE NOT EXISTS(SELECT 1 FROM recurring_occurrences WHERE plan_id=$8 AND occurrence_date=$6::date) AND EXISTS(SELECT 1 FROM categories WHERE id=$5 AND (user_id=$1 OR user_id IS NULL)) RETURNING id::text`, owner, p.Amount, p.Currency, p.Name, p.CategoryID, p.Date, p.Timezone, p.ID).Scan(&expenseID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return false, err
	}
	if err == nil {
		if _, err = tx.Exec(ctx, `INSERT INTO recurring_occurrences(plan_id,occurrence_date,expense_id) VALUES($1,$2::date,$3)`, p.ID, p.Date, expenseID); err != nil {
			return false, err
		}
	}
	date, err := time.Parse("2006-01-02", p.Date)
	if err != nil {
		return false, err
	}
	next := services.NextPlanDate(date, p.Frequency, p.AnchorDay)
	if _, err = tx.Exec(ctx, `UPDATE plans SET plan_date=$2::date,updated_at=clock_timestamp() WHERE id=$1`, p.ID, next.Format("2006-01-02")); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}
