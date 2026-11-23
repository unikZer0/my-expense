package repositories

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"myexpense/backend/internal/models"
)

type CategoryRepository struct{ Pool *pgxpool.Pool }

const categoryColumns = `id::text,parent_id::text,name,icon,color,(user_id IS NULL),created_at,updated_at`

func scanCategory(row pgx.Row) (models.Category, error) {
	var c models.Category
	err := row.Scan(&c.ID, &c.ParentID, &c.Name, &c.Icon, &c.Color, &c.System, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = models.ErrCategoryNotFound
	}
	return c, err
}
func (r *CategoryRepository) List(ctx context.Context, owner string) ([]models.Category, error) {
	var active bool
	if err := r.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id=$1 AND status='active')`, owner).Scan(&active); err != nil {
		return nil, err
	}
	if !active {
		return nil, models.ErrUnauthorized
	}
	rows, err := r.Pool.Query(ctx, `SELECT `+categoryColumns+` FROM categories WHERE user_id IS NULL OR user_id=$1 ORDER BY (user_id IS NULL) DESC,lower(name),id`, owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []models.Category{}
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	return result, rows.Err()
}
func (r *CategoryRepository) Get(ctx context.Context, owner, id string) (models.Category, error) {
	return scanCategory(r.Pool.QueryRow(ctx, `SELECT `+categoryColumns+` FROM categories WHERE id=$2 AND (user_id IS NULL OR user_id=$1) AND EXISTS(SELECT 1 FROM users WHERE id=$1 AND status='active')`, owner, id))
}

// Serialize a user's category mutations, including ancestor checks, to prevent concurrent cycles.
func (r *CategoryRepository) begin(ctx context.Context, owner string) (pgx.Tx, error) {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	var id string
	if err = tx.QueryRow(ctx, `SELECT id::text FROM users WHERE id=$1 AND status='active' FOR UPDATE`, owner).Scan(&id); err != nil {
		tx.Rollback(ctx)
		return nil, authError(err)
	}
	return tx, nil
}
func (r *CategoryRepository) Save(ctx context.Context, owner, id string, p models.CategoryPatch) (models.Category, error) {
	tx, err := r.begin(ctx, owner)
	if err != nil {
		return models.Category{}, err
	}
	defer tx.Rollback(ctx)
	c := models.Category{Icon: "tag", Color: "#688261"}
	if id != "" {
		c, err = scanCategory(tx.QueryRow(ctx, `SELECT `+categoryColumns+` FROM categories WHERE id=$2 AND (user_id IS NULL OR user_id=$1)`, owner, id))
		if err != nil {
			return c, err
		}
		if c.System {
			return c, models.ErrCategoryReadOnly
		}
	}
	if p.Name != nil {
		c.Name = *p.Name
	}
	if p.Icon != nil {
		c.Icon = *p.Icon
	}
	if p.Color != nil {
		c.Color = *p.Color
	}
	if p.ParentID.Set {
		c.ParentID = p.ParentID.Value
	}
	var duplicate bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM categories WHERE (user_id=$1 OR user_id IS NULL) AND lower(name)=lower($2) AND id::text<>$3)`, owner, c.Name, id).Scan(&duplicate); err != nil {
		return c, err
	}
	if duplicate {
		return c, models.ErrCategoryDuplicate
	}
	if c.ParentID != nil {
		ancestor := *c.ParentID
		visited := map[string]bool{}
		for ancestor != "" {
			if ancestor == id || visited[ancestor] {
				return c, models.ErrCategoryCycle
			}
			visited[ancestor] = true
			var parent *string
			err = tx.QueryRow(ctx, `SELECT parent_id::text FROM categories WHERE id=$2 AND (user_id=$1 OR user_id IS NULL)`, owner, ancestor).Scan(&parent)
			if errors.Is(err, pgx.ErrNoRows) {
				return c, models.ErrCategoryParent
			}
			if err != nil {
				return c, err
			}
			ancestor = ""
			if parent != nil {
				ancestor = *parent
			}
		}
	}
	if id == "" {
		c, err = scanCategory(tx.QueryRow(ctx, `INSERT INTO categories(user_id,name,parent_id,icon,color) VALUES($1,$2,$3,$4,$5) RETURNING `+categoryColumns, owner, c.Name, c.ParentID, c.Icon, c.Color))
	} else {
		c, err = scanCategory(tx.QueryRow(ctx, `UPDATE categories SET name=$3,parent_id=$4,icon=$5,color=$6,updated_at=now() WHERE id=$2 AND user_id=$1 RETURNING `+categoryColumns, owner, id, c.Name, c.ParentID, c.Icon, c.Color))
	}
	if err != nil {
		return c, err
	}
	return c, tx.Commit(ctx)
}
func (r *CategoryRepository) Delete(ctx context.Context, owner, id string) error {
	tx, err := r.begin(ctx, owner)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	c, err := scanCategory(tx.QueryRow(ctx, `SELECT `+categoryColumns+` FROM categories WHERE id=$2 AND (user_id=$1 OR user_id IS NULL)`, owner, id))
	if err != nil {
		return err
	}
	if c.System {
		return models.ErrCategoryReadOnly
	}
	var used bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM categories WHERE parent_id=$1) OR EXISTS(SELECT 1 FROM expenses WHERE category_id=$1)`, id).Scan(&used); err != nil {
		return err
	}
	if used {
		return models.ErrCategoryInUse
	}
	_, err = tx.Exec(ctx, `DELETE FROM categories WHERE id=$2 AND user_id=$1`, owner, id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return models.ErrCategoryInUse
	}
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
