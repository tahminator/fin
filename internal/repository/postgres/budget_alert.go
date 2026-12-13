package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/fin/internal/domain"
)

type BudgetAlertRepository struct {
	pool *pgxpool.Pool
}

func NewBudgetAlertRepository(pool *pgxpool.Pool) *BudgetAlertRepository {
	return &BudgetAlertRepository{pool: pool}
}

const recordBudgetAlert = `
INSERT INTO budget_alerts AS a (
    budget_id,
    period_start,
    notified_spent
)
SELECT
    b.id,
    $3::date,
    $4::numeric
FROM budgets AS b
WHERE b.user_id = $1
  AND b.id = $2
ON CONFLICT (budget_id, period_start) DO UPDATE
SET notified_spent = EXCLUDED.notified_spent
WHERE a.notified_spent IS NULL
   OR EXCLUDED.notified_spent > a.notified_spent
RETURNING a.budget_id;
`

func (r *BudgetAlertRepository) Record(ctx context.Context, userID, budgetID uuid.UUID, periodStart time.Time, spent string) (bool, error) {
	var recorded uuid.UUID

	err := r.pool.QueryRow(ctx, recordBudgetAlert, userID, budgetID, periodStart, spent).Scan(&recorded)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("record budget alert: %w", err)
	}

	return true, nil
}

const listCurrentBudgetAlerts = `
SELECT
    a.budget_id,
    a.period_start,
    a.created_at
FROM budget_alerts AS a
JOIN budgets AS b ON b.id = a.budget_id
WHERE b.user_id = $1
  AND a.period_start = CASE b.period
                           WHEN 'weekly' THEN date_trunc('week', current_date)::date
                           ELSE date_trunc('month', current_date)::date
                       END
ORDER BY a.created_at DESC, a.budget_id;
`

func (r *BudgetAlertRepository) ListCurrent(ctx context.Context, userID uuid.UUID) ([]domain.BudgetAlert, error) {
	rows, err := r.pool.Query(ctx, listCurrentBudgetAlerts, userID)
	if err != nil {
		return nil, fmt.Errorf("query budget alerts: %w", err)
	}

	alerts, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.BudgetAlert])
	if err != nil {
		return nil, fmt.Errorf("collect budget alerts: %w", err)
	}

	return alerts, nil
}

const deleteBudgetAlerts = `
DELETE FROM budget_alerts AS a
USING budgets AS b
WHERE b.id = a.budget_id
  AND b.user_id = $1
  AND a.budget_id = $2;
`

func (r *BudgetAlertRepository) DeleteByBudget(ctx context.Context, userID, budgetID uuid.UUID) error {
	if _, err := r.pool.Exec(ctx, deleteBudgetAlerts, userID, budgetID); err != nil {
		return fmt.Errorf("delete budget alerts: %w", err)
	}

	return nil
}
