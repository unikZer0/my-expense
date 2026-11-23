package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"myexpense/backend/internal/models"
)

type IncomeRepository struct{ Pool *pgxpool.Pool }

const incomeColumns = `i.id::text,i.amount::text,i.currency,i.source,i.description,i.income_date,i.notes,i.created_at,i.updated_at`
const incomeWindow = ` WHERE i.user_id=$1 AND i.currency=$4 AND i.income_date>=($2::date::timestamp AT TIME ZONE $5::text)-interval '48 hours' AND i.income_date<(($3::date+1)::timestamp AT TIME ZONE $5::text)+interval '48 hours' AND (i.income_date AT TIME ZONE $5::text)::date BETWEEN $2::date AND $3::date`

func scanIncome(row pgx.Row) (models.Income, error) {
	var i models.Income
	err := row.Scan(&i.ID, &i.Amount, &i.Currency, &i.Source, &i.Description, &i.Date, &i.Notes, &i.CreatedAt, &i.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = models.ErrIncomeNotFound
	}
	return i, err
}
func (r *IncomeRepository) Get(ctx context.Context, owner, id string) (models.Income, error) {
	return scanIncome(r.Pool.QueryRow(ctx, `SELECT `+incomeColumns+` FROM incomes i WHERE i.user_id=$1 AND i.id=$2 AND EXISTS(SELECT 1 FROM users WHERE id=$1 AND status='active')`, owner, id))
}
func insertIncome(ctx context.Context, tx pgx.Tx, owner string, p models.IncomePatch) (models.Income, error) {
	notes := ""
	if p.Notes != nil {
		notes = *p.Notes
	}
	return scanIncome(tx.QueryRow(ctx, `INSERT INTO incomes AS i(user_id,amount,currency,source,description,income_date,notes) VALUES($1,$2::numeric,$3,$4,$5,$6::timestamptz,$7) RETURNING `+incomeColumns, owner, p.Amount, p.Currency, p.Source, p.Description, p.Date, notes))
}
func (r *IncomeRepository) Save(ctx context.Context, owner, id string, p models.IncomePatch) (models.Income, error) {
	tx, err := (&CategoryRepository{Pool: r.Pool}).begin(ctx, owner)
	if err != nil {
		return models.Income{}, err
	}
	defer tx.Rollback(ctx)
	var result models.Income
	if id == "" {
		result, err = insertIncome(ctx, tx, owner, p)
	} else {
		result, err = scanIncome(tx.QueryRow(ctx, `UPDATE incomes AS i SET amount=$3::numeric,currency=$4,source=$5,description=$6,income_date=$7::timestamptz,notes=COALESCE($8,notes),updated_at=clock_timestamp() WHERE user_id=$1 AND id=$2 RETURNING `+incomeColumns, owner, id, p.Amount, p.Currency, p.Source, p.Description, p.Date, p.Notes))
	}
	if err != nil {
		return result, err
	}
	return result, tx.Commit(ctx)
}
func (r *IncomeRepository) Delete(ctx context.Context, owner, id string) error {
	tx, err := (&CategoryRepository{Pool: r.Pool}).begin(ctx, owner)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `DELETE FROM incomes WHERE user_id=$1 AND id=$2`, owner, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return models.ErrIncomeNotFound
	}
	return tx.Commit(ctx)
}
func (r *IncomeRepository) List(ctx context.Context, owner string, f models.IncomeFilter) (models.IncomeList, error) {
	result := models.IncomeList{Items: []models.Income{}, Page: f.Page, Limit: f.Limit, Start: f.Start, End: f.End, Currency: f.Currency, Timezone: f.Timezone, Summary: models.IncomeSummary{Sources: []models.IncomeSourceTotal{}}}
	tx, err := r.Pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return result, err
	}
	defer tx.Rollback(ctx)
	var active bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id=$1 AND status='active')`, owner).Scan(&active); err != nil {
		return result, err
	}
	if !active {
		return result, models.ErrUnauthorized
	}
	args := []any{owner, f.Start, f.End, f.Currency, f.Timezone}
	if err = tx.QueryRow(ctx, `SELECT round(COALESCE(sum(i.amount),0),4)::text,count(*) FROM incomes i`+incomeWindow, args...).Scan(&result.Summary.Received, &result.Total); err != nil {
		return result, err
	}
	if err = tx.QueryRow(ctx, `SELECT round(COALESCE(sum(e.amount),0),4)::text FROM expenses e`+reportWhere, owner, f.Start, f.End, f.Currency, nil, f.Timezone).Scan(&result.Summary.Spent); err != nil {
		return result, err
	}
	if err = tx.QueryRow(ctx, `SELECT ($1::numeric-$2::numeric)::text`, result.Summary.Received, result.Summary.Spent).Scan(&result.Summary.Net); err != nil {
		return result, err
	}
	rows, err := tx.Query(ctx, `SELECT i.source,round(sum(i.amount),4)::text,count(*) FROM incomes i`+incomeWindow+` GROUP BY i.source ORDER BY sum(i.amount) DESC,i.source`, args...)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var source models.IncomeSourceTotal
		if err = rows.Scan(&source.Source, &source.Total, &source.Count); err != nil {
			rows.Close()
			return result, err
		}
		result.Summary.Sources = append(result.Summary.Sources, source)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return result, err
	}
	args = append(args, f.Limit, (f.Page-1)*f.Limit)
	rows, err = tx.Query(ctx, `SELECT `+incomeColumns+` FROM incomes i`+incomeWindow+` ORDER BY i.income_date DESC,i.id LIMIT $6 OFFSET $7`, args...)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		record, e := scanIncome(rows)
		if e != nil {
			rows.Close()
			return result, e
		}
		result.Items = append(result.Items, record)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return result, err
	}
	return result, tx.Commit(ctx)
}
func scanLineIncome(row pgx.Row) (models.LineIncomeBatch, error) {
	var b models.LineIncomeBatch
	var raw []byte
	err := row.Scan(&b.EventID, &raw, &b.ExpiresAt, &b.Undone)
	if errors.Is(err, pgx.ErrNoRows) {
		return b, models.ErrIncomeNotFound
	}
	if err != nil {
		return b, err
	}
	err = json.Unmarshal(raw, &b.Incomes)
	return b, err
}

const lineIncomeQuery = `SELECT b.event_id::text,b.incomes,b.expires_at,b.undone_at IS NOT NULL FROM line_income_batches b JOIN user_platform_accounts a ON a.id=b.account_id JOIN users u ON u.id=a.user_id WHERE a.user_id=$1 AND b.event_id=$2 AND b.account_id=$3 AND a.platform='line' AND u.status='active'`

func (r *IncomeRepository) SavedForLine(ctx context.Context, owner, event, account string) (models.LineIncomeBatch, error) {
	return scanLineIncome(r.Pool.QueryRow(ctx, lineIncomeQuery, owner, event, account))
}
func (r *IncomeRepository) SaveForLine(ctx context.Context, owner, account string, job models.LineJob, patches []models.IncomePatch) (models.LineIncomeBatch, error) {
	var batch models.LineIncomeBatch
	tx, err := (&CategoryRepository{Pool: r.Pool}).begin(ctx, owner)
	if err != nil {
		return batch, err
	}
	defer tx.Rollback(ctx)
	old, err := scanLineIncome(tx.QueryRow(ctx, lineIncomeQuery, owner, job.ID, account))
	if err == nil {
		return old, tx.Commit(ctx)
	}
	if !errors.Is(err, models.ErrIncomeNotFound) {
		return batch, err
	}
	var event string
	err = tx.QueryRow(ctx, `SELECT e.id::text FROM webhook_events e JOIN user_platform_accounts a ON a.id=e.account_id AND a.user_id=e.owner_id WHERE e.id=$1 AND e.owner_id=$2 AND e.account_id=$3 AND e.lease_token=$4 AND e.status='processing' AND e.locked_until>clock_timestamp() AND a.platform='line' FOR UPDATE OF e`, job.ID, owner, account, job.Lease).Scan(&event)
	if errors.Is(err, pgx.ErrNoRows) {
		return batch, models.ErrLineLease
	}
	if err != nil {
		return batch, err
	}
	batch.EventID = job.ID
	batch.Incomes = []models.Income{}
	for _, p := range patches {
		i, err := insertIncome(ctx, tx, owner, p)
		if err != nil {
			return batch, err
		}
		batch.Incomes = append(batch.Incomes, i)
	}
	raw, err := json.Marshal(batch.Incomes)
	if err != nil {
		return batch, err
	}
	if err = tx.QueryRow(ctx, `INSERT INTO line_income_batches(event_id,account_id,incomes) VALUES($1,$2,$3::jsonb) RETURNING expires_at`, job.ID, account, raw).Scan(&batch.ExpiresAt); err != nil {
		return batch, err
	}
	return batch, tx.Commit(ctx)
}
func (r *IncomeRepository) AddLineAction(ctx context.Context, owner, account, event, hash string) error {
	tag, err := r.Pool.Exec(ctx, `INSERT INTO line_income_actions(token_hash,event_id,account_id,expires_at) SELECT $4,b.event_id,b.account_id,b.expires_at FROM line_income_batches b JOIN user_platform_accounts a ON a.id=b.account_id JOIN users u ON u.id=a.user_id WHERE a.user_id=$1 AND b.account_id=$2 AND b.event_id=$3 AND b.expires_at>clock_timestamp() AND u.status='active'`, owner, account, event, hash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return models.ErrLineAction
	}
	return nil
}
func (r *IncomeRepository) UndoForLine(ctx context.Context, owner, account, hash string) error {
	tx, err := (&CategoryRepository{Pool: r.Pool}).begin(ctx, owner)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	batch, err := scanLineIncome(tx.QueryRow(ctx, `SELECT b.event_id::text,b.incomes,b.expires_at,b.undone_at IS NOT NULL FROM line_income_actions x JOIN line_income_batches b ON b.event_id=x.event_id JOIN user_platform_accounts a ON a.id=b.account_id WHERE x.token_hash=$3 AND x.account_id=$2 AND a.user_id=$1 AND a.id=$2 AND a.platform='line' AND x.expires_at>clock_timestamp() FOR UPDATE OF b`, owner, account, hash))
	if errors.Is(err, models.ErrIncomeNotFound) {
		return models.ErrLineAction
	}
	if err != nil {
		return err
	}
	if batch.Undone {
		return tx.Commit(ctx)
	}
	for _, i := range batch.Incomes {
		if _, err = tx.Exec(ctx, `DELETE FROM incomes WHERE user_id=$1 AND id=$2`, owner, i.ID); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(ctx, `UPDATE line_income_batches SET undone_at=clock_timestamp() WHERE event_id=$1`, batch.EventID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
