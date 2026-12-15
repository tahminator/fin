package postgres

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/fin/internal/domain"
)

const duplicateCustomCategory = "a category with this name already exists"

type execer interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

const matchCustomCategoryRules = `
WITH matches AS (
    SELECT
        t.id,
        (
            SELECT c.id
            FROM custom_categories AS c
            CROSS JOIN LATERAL unnest(c.keywords) AS k (keyword)
            WHERE c.user_id = t.user_id
              AND k.keyword <> ''
              AND (
                  strpos(lower(t.name), lower(k.keyword)) > 0
                  OR strpos(lower(COALESCE(t.merchant_name, '')), lower(k.keyword)) > 0
              )
            ORDER BY c.created_at, c.id
            LIMIT 1
        ) AS custom_category_id
    FROM transactions AS t
    WHERE t.user_id = $1
      AND NOT t.custom_category_manual
)
UPDATE transactions AS t
SET custom_category_id = m.custom_category_id,
    updated_at         = now()
FROM matches AS m
WHERE t.id = m.id
  AND t.custom_category_id IS DISTINCT FROM m.custom_category_id;
`

const refreshTransactionCategories = `
UPDATE transactions AS t
SET category   = e.category,
    updated_at = now()
FROM (
    SELECT
        x.id,
        COALESCE(x.category_override, c.parent, x.provider_category) AS category
    FROM transactions AS x
    LEFT JOIN custom_categories AS c ON c.id = x.custom_category_id
    WHERE x.user_id = $1
      AND x.provider_category IS NOT NULL
) AS e
WHERE t.id = e.id
  AND t.category IS DISTINCT FROM e.category;
`

func applyCustomCategoryRules(ctx context.Context, db execer, userID uuid.UUID) error {
	if _, err := db.Exec(ctx, matchCustomCategoryRules, userID); err != nil {
		return fmt.Errorf("match custom category rules: %w", err)
	}

	if _, err := db.Exec(ctx, refreshTransactionCategories, userID); err != nil {
		return fmt.Errorf("refresh transaction categories: %w", err)
	}

	return nil
}

type CustomCategoryRepository struct {
	pool *pgxpool.Pool
}

func NewCustomCategoryRepository(pool *pgxpool.Pool) *CustomCategoryRepository {
	return &CustomCategoryRepository{pool: pool}
}

const customCategoryColumns = `
    c.id,
    c.user_id,
    c.name,
    c.parent,
    c.keywords,
    c.created_at,
    c.updated_at`

const listCustomCategories = `
SELECT` + customCategoryColumns + `
FROM custom_categories AS c
WHERE c.user_id = $1
ORDER BY lower(c.name), c.id;
`

func (r *CustomCategoryRepository) List(ctx context.Context, userID uuid.UUID) ([]domain.CustomCategory, error) {
	rows, err := r.pool.Query(ctx, listCustomCategories, userID)
	if err != nil {
		return nil, fmt.Errorf("query custom categories: %w", err)
	}

	categories, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.CustomCategory])
	if err != nil {
		return nil, fmt.Errorf("collect custom categories: %w", err)
	}

	return categories, nil
}

const getCustomCategory = `
SELECT` + customCategoryColumns + `
FROM custom_categories AS c
WHERE c.user_id = $1
  AND c.id = $2;
`

func (r *CustomCategoryRepository) Get(ctx context.Context, userID, id uuid.UUID) (domain.CustomCategory, error) {
	return r.findOne(ctx, r.pool, getCustomCategory, userID, id)
}

const countCustomCategories = `
SELECT COUNT(*) AS count
FROM custom_categories AS c
WHERE c.user_id = $1;
`

func (r *CustomCategoryRepository) Count(ctx context.Context, userID uuid.UUID) (int, error) {
	return count(ctx, r.pool, countCustomCategories, userID)
}

const createCustomCategory = `
INSERT INTO custom_categories AS c (
    user_id,
    name,
    parent,
    keywords
)
VALUES ($1, $2, $3, $4)
RETURNING` + customCategoryColumns + `;
`

func (r *CustomCategoryRepository) Create(ctx context.Context, userID uuid.UUID, input domain.CustomCategoryInput) (domain.CustomCategory, error) {
	return r.write(ctx, userID, createCustomCategory, userID, input.Name, input.Parent, input.Keywords)
}

const updateCustomCategory = `
UPDATE custom_categories AS c
SET name       = $3,
    parent     = $4,
    keywords   = $5,
    updated_at = now()
WHERE c.user_id = $1
  AND c.id = $2
RETURNING` + customCategoryColumns + `;
`

const updateCustomCategoryBudgets = `
UPDATE budgets AS b
SET category   = $3,
    updated_at = now()
WHERE b.user_id = $1
  AND b.custom_category_id = $2;
`

const resetCustomCategoryBudgetAlerts = `
DELETE FROM budget_alerts AS a
USING budgets AS b, custom_categories AS c
WHERE a.budget_id = b.id
  AND b.custom_category_id = c.id
  AND c.user_id = $1
  AND c.id = $2
  AND (c.parent IS DISTINCT FROM $3 OR c.keywords IS DISTINCT FROM $4::text[]);
`

func (r *CustomCategoryRepository) Update(ctx context.Context, userID, id uuid.UUID, input domain.CustomCategoryInput) (domain.CustomCategory, error) {
	if _, err := r.pool.Exec(ctx, resetCustomCategoryBudgetAlerts, userID, id, input.Parent, input.Keywords); err != nil {
		return domain.CustomCategory{}, fmt.Errorf("reset custom category budget alerts: %w", err)
	}

	category, err := r.write(ctx, userID, updateCustomCategory, userID, id, input.Name, input.Parent, input.Keywords)
	if err != nil {
		return domain.CustomCategory{}, err
	}

	if _, err := r.pool.Exec(ctx, updateCustomCategoryBudgets, userID, id, input.Parent); err != nil {
		return domain.CustomCategory{}, conflict(fmt.Errorf("move custom category budgets: %w", err), "a budget for this category, period and currency already exists")
	}

	return category, nil
}

const deleteCustomCategory = `
DELETE FROM custom_categories
WHERE user_id = $1
  AND id = $2;
`

func (r *CustomCategoryRepository) Delete(ctx context.Context, userID, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, deleteCustomCategory, userID, id)
	if err != nil {
		return fmt.Errorf("delete custom category: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return applyCustomCategoryRules(ctx, r.pool, userID)
}

const setTransactionCustomCategory = `
UPDATE transactions AS t
SET custom_category_id     = $3,
    custom_category_manual = $4,
    updated_at             = now()
WHERE t.user_id = $1
  AND t.id = $2
  AND (
      $3::uuid IS NULL
      OR EXISTS (
          SELECT 1
          FROM custom_categories AS c
          WHERE c.user_id = $1
            AND c.id = $3
      )
  );
`

func (r *CustomCategoryRepository) SetTransaction(ctx context.Context, userID, transactionID uuid.UUID, id *uuid.UUID, manual bool) error {
	tag, err := r.pool.Exec(ctx, setTransactionCustomCategory, userID, transactionID, id, manual)
	if err != nil {
		return fmt.Errorf("set transaction custom category: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return applyCustomCategoryRules(ctx, r.pool, userID)
}

func (r *CustomCategoryRepository) write(ctx context.Context, userID uuid.UUID, query string, args ...any) (domain.CustomCategory, error) {
	category, err := r.findOne(ctx, r.pool, query, args...)
	if err != nil {
		return domain.CustomCategory{}, err
	}

	if err := applyCustomCategoryRules(ctx, r.pool, userID); err != nil {
		return domain.CustomCategory{}, err
	}

	return category, nil
}

func (r *CustomCategoryRepository) findOne(ctx context.Context, db *pgxpool.Pool, query string, args ...any) (domain.CustomCategory, error) {
	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return domain.CustomCategory{}, conflict(fmt.Errorf("query custom category: %w", err), duplicateCustomCategory)
	}

	category, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.CustomCategory])
	if err != nil {
		return domain.CustomCategory{}, conflict(notFound(err), duplicateCustomCategory)
	}

	return category, nil
}
