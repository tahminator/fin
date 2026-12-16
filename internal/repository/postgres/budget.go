package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/fin/internal/domain"
)

const duplicateBudget = "a budget for this category, period and currency already exists"

type BudgetRepository struct {
	pool *pgxpool.Pool
}

func NewBudgetRepository(pool *pgxpool.Pool) *BudgetRepository {
	return &BudgetRepository{pool: pool}
}

func budgetPeriodWindow(day string) string {
	return strings.NewReplacer("{day}", day).Replace(`
    CROSS JOIN LATERAL (
        SELECT
            CASE b.period
                WHEN 'weekly' THEN date_trunc('week', {day})::date
                ELSE date_trunc('month', {day})::date
            END AS period_start,
            CASE b.period
                WHEN 'weekly' THEN (date_trunc('week', {day}) + interval '7 days')::date
                ELSE (date_trunc('month', {day}) + interval '1 month')::date
            END AS period_end
    ) AS w`)
}

const budgetCountsTransaction = `
        ON t.user_id = b.user_id
       AND t.currency = b.currency
       AND t.posted_on >= w.period_start
       AND t.posted_on < w.period_end
       AND (
           (b.custom_category_id IS NOT NULL AND t.custom_category_id = b.custom_category_id)
           OR (b.custom_category_id IS NULL AND (b.category IS NULL OR t.category = b.category))
       )
       AND NOT t.excluded
       AND (t.category IS NULL OR t.category NOT IN ('INCOME', 'TRANSFER_IN', 'TRANSFER_OUT', 'LOAN_PAYMENTS', 'LOAN_DISBURSEMENTS'))`

var listBudgetsWithSpending = `
WITH spending AS (
    SELECT
        b.id,
        b.user_id,
        b.category,
        b.custom_category_id,
        b.period,
        b.amount,
        b.currency,
        b.created_at,
        b.updated_at,
        w.period_start,
        w.period_end,
        GREATEST(-SUM(t.amount), 0::numeric(19, 4)) AS spent
    FROM budgets AS b` + budgetPeriodWindow("current_date") + `
    LEFT JOIN transactions AS t` + budgetCountsTransaction + `
    WHERE b.user_id = $1
    GROUP BY b.id, w.period_start, w.period_end
)
SELECT
    s.id,
    s.user_id,
    s.category,
    s.custom_category_id,
    c.name                     AS custom_category_name,
    s.period,
    s.amount::text             AS amount,
    s.currency,
    s.created_at,
    s.updated_at,
    s.period_start,
    s.period_end,
    s.spent::text              AS spent,
    (s.amount - s.spent)::text AS remaining,
    s.spent > s.amount         AS over_budget
FROM spending AS s
LEFT JOIN custom_categories AS c ON c.id = s.custom_category_id
ORDER BY s.category NULLS FIRST, lower(c.name) NULLS FIRST, s.period, s.currency, s.id;
`

func (r *BudgetRepository) ListWithSpending(ctx context.Context, userID uuid.UUID) ([]domain.BudgetStatus, error) {
	rows, err := r.pool.Query(ctx, listBudgetsWithSpending, userID)
	if err != nil {
		return nil, fmt.Errorf("query budgets: %w", err)
	}

	statuses, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.BudgetStatus])
	if err != nil {
		return nil, fmt.Errorf("collect budgets: %w", err)
	}

	return statuses, nil
}

var listBudgetTransactions = `
SELECT
    t.id,
    t.account_id,
    COALESCE(a.nickname, a.name) AS account_name,
    t.external_id,
    t.amount::text               AS amount,
    t.currency,
    t.posted_on,
    t.authorized_on,
    t.name,
    t.merchant_name,
    t.category,
    t.pending,
    t.category_override IS NOT NULL AS category_edited,
    t.custom_category_id,
    t.custom_category_manual,
    t.excluded,
    t.note
FROM budgets AS b` + budgetPeriodWindow("COALESCE($5::date, current_date)") + `
JOIN transactions AS t` + budgetCountsTransaction + `
JOIN accounts AS a ON a.id = t.account_id
WHERE b.user_id = $1
  AND b.id = $2
ORDER BY t.posted_on DESC, t.id DESC
LIMIT $3
OFFSET $4;
`

var countBudgetTransactions = `
SELECT COUNT(*) AS count
FROM budgets AS b` + budgetPeriodWindow("COALESCE($3::date, current_date)") + `
JOIN transactions AS t` + budgetCountsTransaction + `
WHERE b.user_id = $1
  AND b.id = $2;
`

func (r *BudgetRepository) ListTransactions(ctx context.Context, userID, id uuid.UUID, day *time.Time, limit, offset int) ([]domain.Transaction, int, error) {
	rows, err := r.pool.Query(ctx, listBudgetTransactions, userID, id, limit, offset, day)
	if err != nil {
		return nil, 0, fmt.Errorf("query budget transactions: %w", err)
	}

	transactions, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Transaction])
	if err != nil {
		return nil, 0, fmt.Errorf("collect budget transactions: %w", err)
	}

	total, err := count(ctx, r.pool, countBudgetTransactions, userID, id, day)
	if err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

const budgetHistory = `
SELECT
    w.period_start,
    w.period_end,
    GREATEST(-COALESCE(SUM(t.amount), 0), 0)::numeric(19, 4)::text             AS spent,
    (b.amount - GREATEST(-COALESCE(SUM(t.amount), 0), 0))::numeric(19, 4)::text AS remaining,
    GREATEST(-COALESCE(SUM(t.amount), 0), 0) > b.amount                         AS over_budget
FROM budgets AS b
CROSS JOIN LATERAL (
    SELECT
        CASE b.period WHEN 'weekly' THEN 'week' ELSE 'month' END                         AS unit,
        CASE b.period WHEN 'weekly' THEN interval '7 days' ELSE interval '1 month' END AS step
) AS s
CROSS JOIN LATERAL (
    SELECT
        GREATEST(
            date_trunc(s.unit, current_date) - s.step * ($3 - 1),
            date_trunc(s.unit, COALESCE((
                SELECT MIN(f.posted_on)
                FROM transactions AS f
                WHERE f.user_id = b.user_id
            ), current_date))
        ) AS first_start
) AS f
CROSS JOIN LATERAL (
    SELECT
        g::date            AS period_start,
        (g + s.step)::date AS period_end
    FROM generate_series(f.first_start, date_trunc(s.unit, current_date), s.step) AS g
) AS w
LEFT JOIN transactions AS t` + budgetCountsTransaction + `
WHERE b.user_id = $1
  AND b.id = $2
GROUP BY w.period_start, w.period_end, b.amount
ORDER BY w.period_start;
`

func (r *BudgetRepository) History(ctx context.Context, userID, id uuid.UUID, periods int) ([]domain.BudgetPeriodSpending, error) {
	rows, err := r.pool.Query(ctx, budgetHistory, userID, id, periods)
	if err != nil {
		return nil, fmt.Errorf("query budget history: %w", err)
	}

	history, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.BudgetPeriodSpending])
	if err != nil {
		return nil, fmt.Errorf("collect budget history: %w", err)
	}

	return history, nil
}

const getBudget = `
SELECT
    b.id,
    b.user_id,
    b.category,
    b.custom_category_id,
    (
        SELECT c.name
        FROM custom_categories AS c
        WHERE c.id = b.custom_category_id
    ) AS custom_category_name,
    b.period,
    b.amount::text AS amount,
    b.currency,
    b.created_at,
    b.updated_at
FROM budgets AS b
WHERE b.user_id = $1
  AND b.id = $2;
`

func (r *BudgetRepository) Get(ctx context.Context, userID, id uuid.UUID) (domain.Budget, error) {
	return r.findOne(ctx, getBudget, userID, id)
}

const createBudget = `
INSERT INTO budgets AS b (
    user_id,
    category,
    period,
    amount,
    currency,
    custom_category_id
)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING
    b.id,
    b.user_id,
    b.category,
    b.custom_category_id,
    (
        SELECT c.name
        FROM custom_categories AS c
        WHERE c.id = b.custom_category_id
    ) AS custom_category_name,
    b.period,
    b.amount::text AS amount,
    b.currency,
    b.created_at,
    b.updated_at;
`

func (r *BudgetRepository) Create(ctx context.Context, userID uuid.UUID, input domain.BudgetInput) (domain.Budget, error) {
	return r.findOne(ctx, createBudget, userID, input.Category, input.Period, input.Amount, input.Currency, input.CustomCategoryID)
}

const updateBudget = `
UPDATE budgets AS b
SET category           = $3,
    period             = $4,
    amount             = $5,
    currency           = $6,
    custom_category_id = $7,
    updated_at         = now()
WHERE b.user_id = $1
  AND b.id = $2
RETURNING
    b.id,
    b.user_id,
    b.category,
    b.custom_category_id,
    (
        SELECT c.name
        FROM custom_categories AS c
        WHERE c.id = b.custom_category_id
    ) AS custom_category_name,
    b.period,
    b.amount::text AS amount,
    b.currency,
    b.created_at,
    b.updated_at;
`

func (r *BudgetRepository) Update(ctx context.Context, userID, id uuid.UUID, input domain.BudgetInput) (domain.Budget, error) {
	return r.findOne(ctx, updateBudget, userID, id, input.Category, input.Period, input.Amount, input.Currency, input.CustomCategoryID)
}

const deleteBudget = `
DELETE FROM budgets
WHERE user_id = $1
  AND id = $2;
`

func (r *BudgetRepository) Delete(ctx context.Context, userID, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, deleteBudget, userID, id)
	if err != nil {
		return fmt.Errorf("delete budget: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}

const countBudgets = `
SELECT COUNT(*) AS count
FROM budgets AS b
WHERE b.user_id = $1;
`

func (r *BudgetRepository) Count(ctx context.Context, userID uuid.UUID) (int, error) {
	return count(ctx, r.pool, countBudgets, userID)
}

func (r *BudgetRepository) findOne(ctx context.Context, query string, args ...any) (domain.Budget, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return domain.Budget{}, conflict(fmt.Errorf("query budget: %w", err), duplicateBudget)
	}

	budget, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.Budget])
	if err != nil {
		return domain.Budget{}, conflict(notFound(err), duplicateBudget)
	}

	return budget, nil
}
