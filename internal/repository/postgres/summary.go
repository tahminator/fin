package postgres

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/fin/internal/domain"
)

type SummaryRepository struct {
	pool *pgxpool.Pool
}

func NewSummaryRepository(pool *pgxpool.Pool) *SummaryRepository {
	return &SummaryRepository{pool: pool}
}

const summaryBalances = `
WITH totals AS (
    SELECT
        COALESCE(a.currency, 'XXX') AS currency,
        COALESCE(SUM(a.current_balance) FILTER (WHERE a.type NOT IN ('credit', 'loan')), 0) AS assets,
        COALESCE(SUM(a.current_balance) FILTER (WHERE a.type IN ('credit', 'loan')), 0)     AS liabilities
    FROM accounts AS a
    WHERE a.user_id = $1
      AND a.current_balance IS NOT NULL
      AND a.id <> ALL(COALESCE($2::uuid[], '{}'))
      AND a.type <> ALL($3::text[])
    GROUP BY COALESCE(a.currency, 'XXX')
)
SELECT
    t.currency,
    t.assets::text                   AS assets,
    t.liabilities::text              AS liabilities,
    (t.assets - t.liabilities)::text AS net
FROM totals AS t
ORDER BY t.currency;
`

func (r *SummaryRepository) Balances(ctx context.Context, userID uuid.UUID, excludeAccountIDs []uuid.UUID, excludeAccountTypes []domain.AccountType) ([]domain.CurrencyBalance, error) {
	rows, err := r.pool.Query(ctx, summaryBalances, userID, excludeAccountIDs, accountTypeStrings(excludeAccountTypes))
	if err != nil {
		return nil, fmt.Errorf("query balances: %w", err)
	}

	balances, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.CurrencyBalance])
	if err != nil {
		return nil, fmt.Errorf("collect balances: %w", err)
	}

	return balances, nil
}

const summaryCounts = `
WITH connection_count AS (
    SELECT COUNT(*)::int AS total
    FROM connections AS c
    WHERE c.user_id = $1
)
SELECT
    cc.total AS connections,
    GREATEST(
        cc.total,
        (SELECT u.connections_linked FROM users AS u WHERE u.id = $1)
    ) AS connections_linked,
    (SELECT COUNT(*) FROM accounts AS a WHERE a.user_id = $1) AS accounts
FROM connection_count AS cc;
`

func (r *SummaryRepository) Counts(ctx context.Context, userID uuid.UUID) (domain.SummaryCounts, error) {
	rows, err := r.pool.Query(ctx, summaryCounts, userID)
	if err != nil {
		return domain.SummaryCounts{}, fmt.Errorf("query counts: %w", err)
	}

	counts, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.SummaryCounts])
	if err != nil {
		return domain.SummaryCounts{}, fmt.Errorf("collect counts: %w", err)
	}

	return counts, nil
}

const summaryCashFlow = `
WITH flows AS (
    SELECT
        COALESCE(t.currency, 'XXX')                       AS currency,
        t.posted_on                                       AS day,
        COALESCE(SUM(t.amount) FILTER (WHERE t.amount > 0), 0)  AS money_in,
        COALESCE(-SUM(t.amount) FILTER (WHERE t.amount < 0), 0) AS money_out
    FROM transactions AS t
    JOIN accounts AS a ON a.id = t.account_id
    WHERE t.user_id = $1
      AND ($2::int IS NULL OR t.posted_on > current_date - $2::int)
      AND t.posted_on <= current_date
      AND t.account_id <> ALL(COALESCE($3::uuid[], '{}'))
      AND a.type <> ALL($4::text[])
      AND (t.category IS NULL OR t.category NOT IN ('TRANSFER_IN', 'TRANSFER_OUT', 'LOAN_PAYMENTS'))
    GROUP BY COALESCE(t.currency, 'XXX'), t.posted_on
),
days AS (
    SELECT generate_series(
        COALESCE(current_date - ($2::int - 1), (SELECT MIN(day) FROM flows), current_date),
        current_date,
        interval '1 day'
    )::date AS day
)
SELECT
    c.currency,
    d.day,
    COALESCE(f.money_in, 0)::text  AS money_in,
    COALESCE(f.money_out, 0)::text AS money_out
FROM (SELECT DISTINCT currency FROM flows) AS c
CROSS JOIN days AS d
LEFT JOIN flows AS f ON f.currency = c.currency AND f.day = d.day
ORDER BY c.currency, d.day;
`

func (r *SummaryRepository) CashFlow(ctx context.Context, userID uuid.UUID, days *int, excludeAccountIDs []uuid.UUID, excludeAccountTypes []domain.AccountType) ([]domain.DailyCashFlow, error) {
	rows, err := r.pool.Query(ctx, summaryCashFlow, userID, days, excludeAccountIDs, accountTypeStrings(excludeAccountTypes))
	if err != nil {
		return nil, fmt.Errorf("query cash flow: %w", err)
	}

	flows, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.DailyCashFlow])
	if err != nil {
		return nil, fmt.Errorf("collect cash flow: %w", err)
	}

	return flows, nil
}

const summaryNetWorth = `
WITH included AS (
    SELECT
        a.id,
        COALESCE(a.currency, 'XXX')                            AS currency,
        CASE WHEN a.type IN ('credit', 'loan') THEN -1 ELSE 1 END AS sign
    FROM accounts AS a
    WHERE a.user_id = $1
      AND a.id <> ALL(COALESCE($3::uuid[], '{}'))
      AND a.type <> ALL($4::text[])
),
days AS (
    SELECT generate_series(
        COALESCE(
            current_date - $2::int,
            (SELECT MIN(s.day) FROM account_balance_snapshots AS s WHERE s.user_id = $1),
            current_date
        ),
        current_date,
        interval '1 day'
    )::date AS day
)
SELECT
    i.currency,
    d.day,
    SUM(i.sign * latest.current_balance)::text AS net
FROM days AS d
CROSS JOIN included AS i
CROSS JOIN LATERAL (
    SELECT s.current_balance
    FROM account_balance_snapshots AS s
    WHERE s.account_id = i.id
      AND s.day <= d.day
    ORDER BY s.day DESC
    LIMIT 1
) AS latest
GROUP BY i.currency, d.day
ORDER BY i.currency, d.day;
`

func (r *SummaryRepository) NetWorth(ctx context.Context, userID uuid.UUID, days *int, excludeAccountIDs []uuid.UUID, excludeAccountTypes []domain.AccountType) ([]domain.DailyNetWorth, error) {
	rows, err := r.pool.Query(ctx, summaryNetWorth, userID, days, excludeAccountIDs, accountTypeStrings(excludeAccountTypes))
	if err != nil {
		return nil, fmt.Errorf("query net worth: %w", err)
	}

	points, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.DailyNetWorth])
	if err != nil {
		return nil, fmt.Errorf("collect net worth: %w", err)
	}

	return points, nil
}

const summarySpendingByCategory = `
SELECT
    COALESCE(t.currency, 'XXX') AS currency,
    t.category,
    (-SUM(t.amount))::text      AS spent
FROM transactions AS t
JOIN accounts AS a ON a.id = t.account_id
WHERE t.user_id = $1
  AND ($2::int IS NULL OR t.posted_on > current_date - $2::int)
  AND t.posted_on <= current_date
  AND t.account_id <> ALL(COALESCE($3::uuid[], '{}'))
  AND a.type <> ALL($4::text[])
  AND (t.category IS NULL OR t.category NOT IN ('INCOME', 'TRANSFER_IN', 'TRANSFER_OUT', 'LOAN_PAYMENTS', 'LOAN_DISBURSEMENTS'))
GROUP BY COALESCE(t.currency, 'XXX'), t.category
HAVING SUM(t.amount) < 0
ORDER BY COALESCE(t.currency, 'XXX'), SUM(t.amount), t.category NULLS LAST;
`

func (r *SummaryRepository) SpendingByCategory(ctx context.Context, userID uuid.UUID, days *int, excludeAccountIDs []uuid.UUID, excludeAccountTypes []domain.AccountType) ([]domain.CategorySpending, error) {
	rows, err := r.pool.Query(ctx, summarySpendingByCategory, userID, days, excludeAccountIDs, accountTypeStrings(excludeAccountTypes))
	if err != nil {
		return nil, fmt.Errorf("query spending by category: %w", err)
	}

	spending, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.CategorySpending])
	if err != nil {
		return nil, fmt.Errorf("collect spending by category: %w", err)
	}

	return spending, nil
}
