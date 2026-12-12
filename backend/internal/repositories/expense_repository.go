package repositories

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"myexpense/backend/internal/models"
)

type ExpenseRepository struct{ Pool *pgxpool.Pool }

const expenseColumns = `e.id::text,e.amount::text,e.currency,e.description,e.category_id::text,e.expense_date,e.notes,e.created_at,e.updated_at`

func scanExpense(row pgx.Row) (models.Expense, error) {
	var e models.Expense
	err := row.Scan(&e.ID, &e.Amount, &e.Currency, &e.Description, &e.CategoryID, &e.ExpenseDate, &e.Notes, &e.CreatedAt, &e.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = models.ErrExpenseNotFound
	}
	return e, err
}
func (r *ExpenseRepository) Get(ctx context.Context, owner, id string) (models.Expense, error) {
	return scanExpense(r.Pool.QueryRow(ctx, `SELECT `+expenseColumns+` FROM expenses e WHERE e.id=$2 AND e.user_id=$1 AND EXISTS(SELECT 1 FROM users WHERE id=$1 AND status='active')`, owner, id))
}
func (r *ExpenseRepository) Save(ctx context.Context, owner, id string, p models.ExpensePatch) (models.Expense, error) {
	tx, err := (&CategoryRepository{Pool: r.Pool}).begin(ctx, owner)
	if err != nil {
		return models.Expense{}, err
	}
	defer tx.Rollback(ctx)
	if id != "" {
		if _, err = scanExpense(tx.QueryRow(ctx, `SELECT `+expenseColumns+` FROM expenses e WHERE e.id=$2 AND e.user_id=$1 FOR UPDATE`, owner, id)); err != nil {
			return models.Expense{}, err
		}
	}
	if p.CategoryID != nil {
		var category string
		err = tx.QueryRow(ctx, `SELECT id::text FROM categories WHERE id=$2 AND (user_id=$1 OR user_id IS NULL) FOR KEY SHARE`, owner, *p.CategoryID).Scan(&category)
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Expense{}, models.ErrExpenseCategory
		}
		if err != nil {
			return models.Expense{}, err
		}
	}
	var result models.Expense
	if id == "" {
		notes := ""
		if p.Notes != nil {
			notes = *p.Notes
		}
		result, err = scanExpense(tx.QueryRow(ctx, `INSERT INTO expenses AS e(user_id,amount,currency,description,category_id,expense_date,notes) VALUES($1,$2::numeric,$3,$4,$5,$6::timestamptz,$7) RETURNING `+expenseColumns, owner, p.Amount, p.Currency, p.Description, p.CategoryID, p.ExpenseDate, notes))
	} else {
		result, err = scanExpense(tx.QueryRow(ctx, `UPDATE expenses AS e SET amount=COALESCE($3::numeric,e.amount),currency=COALESCE($4,e.currency),description=COALESCE($5,e.description),category_id=COALESCE($6::uuid,e.category_id),expense_date=COALESCE($7::timestamptz,e.expense_date),notes=COALESCE($8,e.notes),updated_at=now() WHERE e.user_id=$1 AND e.id=$2 RETURNING `+expenseColumns, owner, id, p.Amount, p.Currency, p.Description, p.CategoryID, p.ExpenseDate, p.Notes))
	}
	if err != nil {
		return result, err
	}
	return result, tx.Commit(ctx)
}
func (r *ExpenseRepository) Delete(ctx context.Context, owner, id string) error {
	tx, err := (&CategoryRepository{Pool: r.Pool}).begin(ctx, owner)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `DELETE FROM expenses WHERE user_id=$1 AND id=$2`, owner, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return models.ErrExpenseNotFound
	}
	return tx.Commit(ctx)
}

func (r *ExpenseRepository) DeleteMany(ctx context.Context, owner string, ids []string) (int64, error) {
	tx, err := (&CategoryRepository{Pool: r.Pool}).begin(ctx, owner)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `DELETE FROM expenses WHERE user_id=$1 AND id=ANY($2::uuid[])`, owner, ids)
	if err != nil {
		return 0, err
	}
	deleted := tag.RowsAffected()
	if deleted != int64(len(ids)) {
		return 0, models.ErrExpenseNotFound
	}
	return deleted, tx.Commit(ctx)
}
func (r *ExpenseRepository) List(ctx context.Context, owner string, f models.ExpenseFilter) (models.ExpenseList, error) {
	result := models.ExpenseList{Items: []models.Expense{}, Page: f.Page, Limit: f.Limit}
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
	args := []any{owner}
	where := ` WHERE e.user_id=$1`
	add := func(condition string, value any) {
		args = append(args, value)
		where += fmt.Sprintf(" AND "+condition, len(args))
	}
	if f.Start != nil {
		add("e.expense_date >= $%d", *f.Start)
	}
	if f.End != nil {
		add("e.expense_date < $%d", *f.End)
	}
	if f.CategoryID != "" {
		add("e.category_id=$%d::uuid", f.CategoryID)
	}
	if f.Currency != "" {
		add("e.currency=$%d", f.Currency)
	}
	if f.MinAmount != nil {
		add("e.amount >= $%d::numeric", *f.MinAmount)
	}
	if f.MaxAmount != nil {
		add("e.amount <= $%d::numeric", *f.MaxAmount)
	}
	if f.Search != "" {
		add("EXISTS(SELECT 1 FROM unnest($%d::text[]) AS needle(term) WHERE ((left(needle.term,7)='@label:' AND md5(lower(e.description))=substring(needle.term from 8)) OR (left(needle.term,7)<>'@label:' AND strpos(lower(e.description||' '||e.notes),needle.term)>0)))", models.ExpenseSearchTerms(f.Search))
	}
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM expenses e`+where, args...).Scan(&result.Total); err != nil {
		return result, err
	}
	sort := "e.expense_date"
	if f.SortBy == "amount" {
		sort = "e.amount"
	}
	order := "DESC"
	if f.SortOrder == "ASC" {
		order = "ASC"
	}
	args = append(args, f.Limit, (f.Page-1)*f.Limit)
	query := `SELECT ` + expenseColumns + ` FROM expenses e` + where + ` ORDER BY ` + sort + ` ` + order + `,e.id ` + order + fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args))
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		e, err := scanExpense(rows)
		if err != nil {
			rows.Close()
			return result, err
		}
		result.Items = append(result.Items, e)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return result, err
	}
	return result, tx.Commit(ctx)
}

// SearchVocabulary stays inside the backend and is used only for local suggestions.
func (r *ExpenseRepository) SearchVocabulary(ctx context.Context, owner string) ([]string, error) {
	rows, err := r.Pool.Query(ctx, `SELECT description FROM expenses WHERE user_id=$1 AND EXISTS(SELECT 1 FROM users WHERE id=$1 AND status='active') AND char_length(description) BETWEEN 2 AND 80 GROUP BY description ORDER BY max(expense_date) DESC,description LIMIT 256`, owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}
