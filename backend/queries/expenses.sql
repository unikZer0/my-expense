-- name: ListExpenses :many
SELECT id, user_id, category_id, amount, currency, description, expense_date, notes, created_at, updated_at
FROM expenses WHERE user_id = $1
ORDER BY expense_date DESC, id DESC LIMIT $2 OFFSET $3;

-- name: GetExpense :one
SELECT id, user_id, category_id, amount, currency, description, expense_date, notes, created_at, updated_at
FROM expenses WHERE id = $1 AND user_id = $2;
