package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
)

type RecurringStreamRepository struct {
	pool *pgxpool.Pool
}

func NewRecurringStreamRepository(pool *pgxpool.Pool) *RecurringStreamRepository {
	return &RecurringStreamRepository{pool: pool}
}

const transactionMerchantKey = `lower(regexp_replace(btrim(COALESCE(t.merchant_name, t.name)), '\s+', ' ', 'g'))`

const providerSubscription = `
    p.origin = 'provider'
    AND p.direction = 'outflow'
    AND NOT p.dismissed
    AND p.status = 'MATURE'
    AND COALESCE(p.category, '') NOT IN ('LOAN_PAYMENTS', 'INCOME', 'TRANSFER_IN', 'BANK_FEES')
    AND COALESCE(p.category_detailed, '') <> 'RENT_AND_UTILITIES_RENT'`

const isSubscription = `(
    CASE s.origin
        WHEN 'provider' THEN EXISTS (
            SELECT 1
            FROM recurring_streams AS p
            WHERE p.id = s.id
              AND ` + providerSubscription + `
        )
        ELSE s.direction = 'outflow'
            AND NOT s.dismissed
            AND NOT EXISTS (
                SELECT 1
                FROM recurring_streams AS p
                WHERE p.account_id = s.account_id
                  AND p.merchant_key = s.merchant_key
                  AND ` + providerSubscription + `
            )
    END
)`

const streamCharge = `
    t.account_id = s.account_id
    AND (
        t.external_id = ANY(s.transaction_external_ids)
        OR (
            s.origin = 'user'
            AND t.amount < 0
            AND ` + transactionMerchantKey + ` = s.merchant_key
        )
    )`

const recurringStreams = `
WITH streams AS (
    SELECT
        s.id,
        s.account_id,
        s.origin,
        s.direction,
        s.name,
        s.frequency,
        s.status,
        s.category,
        s.category_detailed,
        s.dismissed,
        s.active,
        s.merchant_key,
        COALESCE(charges.last_amount, s.last_amount)       AS last_amount,
        COALESCE(charges.average_amount, s.average_amount) AS average_amount,
        COALESCE(s.currency, 'XXX')                        AS currency,
        COALESCE(charges.first_on, s.first_on)             AS first_on,
        COALESCE(charges.last_on, s.last_on)               AS last_on,
        CASE s.origin
            WHEN 'user' THEN (
                COALESCE(charges.last_on, s.last_on) + CASE s.frequency
                    WHEN 'WEEKLY' THEN interval '7 days'
                    WHEN 'BIWEEKLY' THEN interval '14 days'
                    WHEN 'SEMI_MONTHLY' THEN interval '15 days'
                    WHEN 'ANNUALLY' THEN interval '1 year'
                    ELSE interval '1 month'
                END
            )::date
            ELSE s.next_on
        END                                                AS next_on
    FROM recurring_streams AS s
    LEFT JOIN LATERAL (
        SELECT
            MIN(t.posted_on)                                          AS first_on,
            MAX(t.posted_on)                                          AS last_on,
            (ARRAY_AGG(t.amount ORDER BY t.posted_on DESC, t.id DESC))[1] AS last_amount,
            round(AVG(t.amount), 4)                                   AS average_amount
        FROM transactions AS t
        WHERE s.origin = 'user'
          AND ` + streamCharge + `
    ) AS charges ON true
    WHERE s.user_id = $1
)
SELECT
    s.id,
    s.account_id,
    s.origin,
    s.direction,
    s.name,
    s.frequency,
    s.last_amount::text    AS last_amount,
    s.average_amount::text AS average_amount,
    round(
        CASE s.frequency
            WHEN 'WEEKLY' THEN abs(s.last_amount) * 52 / 12
            WHEN 'BIWEEKLY' THEN abs(s.last_amount) * 26 / 12
            WHEN 'SEMI_MONTHLY' THEN abs(s.last_amount) * 2
            WHEN 'ANNUALLY' THEN abs(s.last_amount) / 12
            ELSE abs(s.last_amount)
        END,
        2
    )::text                AS monthly_amount,
    s.currency,
    s.first_on,
    s.last_on,
    s.next_on,
    CASE s.origin
        WHEN 'user' THEN s.next_on + 7 >= current_date
        ELSE s.active
    END                    AS active,
    s.category,
    ` + isSubscription + ` AS subscription
FROM streams AS s
JOIN accounts AS a ON a.id = s.account_id`

const subscriptionsByUser = `
SELECT *
FROM (` + recurringStreams + `
    WHERE s.account_id <> ALL(COALESCE($2::uuid[], '{}'))
      AND a.type <> ALL($3::text[])
) AS s
WHERE s.subscription`

const listRecurringStreamsByUser = recurringStreams + `
ORDER BY s.next_on NULLS LAST, s.name, s.id;
`

func (r *RecurringStreamRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.RecurringStream, error) {
	rows, err := r.pool.Query(ctx, listRecurringStreamsByUser, userID)
	if err != nil {
		return nil, fmt.Errorf("query recurring streams: %w", err)
	}

	streams, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.RecurringStream])
	if err != nil {
		return nil, fmt.Errorf("collect recurring streams: %w", err)
	}

	return streams, nil
}

const listSubscriptionsByUser = subscriptionsByUser + `
ORDER BY
    s.currency,
    s.active DESC,
    CASE WHEN s.active THEN s.monthly_amount::numeric END DESC,
    s.last_on DESC,
    s.name,
    s.id;
`

func (r *RecurringStreamRepository) ListSubscriptions(ctx context.Context, userID uuid.UUID, filter repository.SubscriptionFilter) ([]domain.RecurringStream, error) {
	rows, err := r.pool.Query(ctx, listSubscriptionsByUser, userID, filter.ExcludeAccountIDs, accountTypeStrings(filter.ExcludeAccountTypes))
	if err != nil {
		return nil, fmt.Errorf("query subscriptions: %w", err)
	}

	subscriptions, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.RecurringStream])
	if err != nil {
		return nil, fmt.Errorf("collect subscriptions: %w", err)
	}

	return subscriptions, nil
}

const subscriptionTotalsByUser = `
SELECT
    s.currency,
    SUM(s.monthly_amount::numeric)::text AS monthly_total
FROM (` + subscriptionsByUser + `
) AS s
WHERE s.active
GROUP BY s.currency
ORDER BY s.currency;
`

func (r *RecurringStreamRepository) SubscriptionTotals(ctx context.Context, userID uuid.UUID, filter repository.SubscriptionFilter) ([]domain.CurrencyMonthlyTotal, error) {
	rows, err := r.pool.Query(ctx, subscriptionTotalsByUser, userID, filter.ExcludeAccountIDs, accountTypeStrings(filter.ExcludeAccountTypes))
	if err != nil {
		return nil, fmt.Errorf("query subscription totals: %w", err)
	}

	totals, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.CurrencyMonthlyTotal])
	if err != nil {
		return nil, fmt.Errorf("collect subscription totals: %w", err)
	}

	return totals, nil
}

const getSubscriptionByUser = `
SELECT *
FROM (` + recurringStreams + `
    WHERE s.id = $2
) AS s
WHERE s.subscription;
`

func (r *RecurringStreamRepository) GetSubscription(ctx context.Context, userID, id uuid.UUID) (domain.RecurringStream, error) {
	rows, err := r.pool.Query(ctx, getSubscriptionByUser, userID, id)
	if err != nil {
		return domain.RecurringStream{}, fmt.Errorf("query subscription: %w", err)
	}

	subscription, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.RecurringStream])
	if err != nil {
		return domain.RecurringStream{}, notFound(err)
	}

	return subscription, nil
}

const dismissRecurringStream = `
WITH removed AS (
    DELETE FROM recurring_streams AS s
    WHERE s.user_id = $1
      AND s.id = $2
      AND s.origin = 'user'
    RETURNING s.id
),
dismissed AS (
    UPDATE recurring_streams AS s
    SET dismissed  = true,
        updated_at = now()
    WHERE s.user_id = $1
      AND s.id = $2
      AND s.origin = 'provider'
    RETURNING s.id
)
SELECT (SELECT COUNT(*) FROM removed) + (SELECT COUNT(*) FROM dismissed) AS count;
`

func (r *RecurringStreamRepository) Dismiss(ctx context.Context, userID, id uuid.UUID) error {
	changed, err := count(ctx, r.pool, dismissRecurringStream, userID, id)
	if err != nil {
		return fmt.Errorf("dismiss recurring stream: %w", err)
	}

	if changed == 0 {
		return domain.ErrNotFound
	}

	return nil
}

const restoreRecurringStream = `
UPDATE recurring_streams AS s
SET dismissed  = false,
    updated_at = now()
WHERE s.user_id = $1
  AND s.id = $2
  AND s.origin = 'provider';
`

func (r *RecurringStreamRepository) Restore(ctx context.Context, userID, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, restoreRecurringStream, userID, id)
	if err != nil {
		return fmt.Errorf("restore recurring stream: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}

const listStreamsForTransaction = `
SELECT
    s.id,
    s.origin,
    s.dismissed,
    ` + isSubscription + ` AS subscription
FROM transactions AS t
JOIN recurring_streams AS s
    ON s.user_id = t.user_id
   AND (
        ` + streamCharge + `
        OR (
            t.account_id = s.account_id
            AND t.amount < 0
            AND ` + transactionMerchantKey + ` = s.merchant_key
        )
   )
WHERE t.user_id = $1
  AND t.id = $2
ORDER BY
    subscription DESC,
    s.origin = 'provider' DESC,
    s.id;
`

func (r *RecurringStreamRepository) ListForTransaction(ctx context.Context, userID, transactionID uuid.UUID) ([]domain.TransactionStream, error) {
	rows, err := r.pool.Query(ctx, listStreamsForTransaction, userID, transactionID)
	if err != nil {
		return nil, fmt.Errorf("query streams for transaction: %w", err)
	}

	streams, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.TransactionStream])
	if err != nil {
		return nil, fmt.Errorf("collect streams for transaction: %w", err)
	}

	return streams, nil
}

const listMerchantChargeDates = `
WITH charge AS (
    SELECT
        t.account_id,
        ` + transactionMerchantKey + ` AS merchant_key
    FROM transactions AS t
    WHERE t.user_id = $1
      AND t.id = $2
)
SELECT DISTINCT t.posted_on
FROM charge AS c
JOIN transactions AS t
    ON t.account_id = c.account_id
   AND t.amount < 0
   AND ` + transactionMerchantKey + ` = c.merchant_key
ORDER BY t.posted_on;
`

func (r *RecurringStreamRepository) MerchantChargeDates(ctx context.Context, userID, transactionID uuid.UUID) ([]time.Time, error) {
	rows, err := r.pool.Query(ctx, listMerchantChargeDates, userID, transactionID)
	if err != nil {
		return nil, fmt.Errorf("query merchant charge dates: %w", err)
	}

	dates, err := pgx.CollectRows(rows, pgx.RowTo[time.Time])
	if err != nil {
		return nil, fmt.Errorf("collect merchant charge dates: %w", err)
	}

	return dates, nil
}

const createRecurringStreamFromTransaction = `
INSERT INTO recurring_streams (
    user_id,
    account_id,
    origin,
    direction,
    name,
    merchant_key,
    frequency,
    last_amount,
    average_amount,
    currency,
    first_on,
    last_on,
    status,
    active,
    category
)
SELECT
    t.user_id,
    t.account_id,
    'user',
    'outflow',
    COALESCE(t.merchant_name, t.name),
    ` + transactionMerchantKey + `,
    $3,
    t.amount,
    t.amount,
    COALESCE(t.currency, a.currency),
    t.posted_on,
    t.posted_on,
    'MATURE',
    true,
    t.category
FROM transactions AS t
JOIN accounts AS a ON a.id = t.account_id
WHERE t.user_id = $1
  AND t.id = $2
  AND t.amount < 0
ON CONFLICT (account_id, merchant_key) WHERE origin = 'user' DO NOTHING;
`

func (r *RecurringStreamRepository) CreateFromTransaction(ctx context.Context, userID, transactionID uuid.UUID, frequency domain.RecurringFrequency) error {
	if _, err := r.pool.Exec(ctx, createRecurringStreamFromTransaction, userID, transactionID, frequency); err != nil {
		return fmt.Errorf("create recurring stream: %w", err)
	}

	return nil
}

type providerStreamRow struct {
	AccountID              uuid.UUID `json:"account_id"`
	ExternalID             string    `json:"external_id"`
	Direction              string    `json:"direction"`
	Name                   string    `json:"name"`
	Frequency              string    `json:"frequency"`
	LastAmount             string    `json:"last_amount"`
	AverageAmount          string    `json:"average_amount"`
	Currency               *string   `json:"currency"`
	FirstOn                string    `json:"first_on"`
	LastOn                 string    `json:"last_on"`
	NextOn                 *string   `json:"next_on"`
	Status                 string    `json:"status"`
	Active                 bool      `json:"active"`
	Category               *string   `json:"category"`
	CategoryDetailed       *string   `json:"category_detailed"`
	TransactionExternalIDs []string  `json:"transaction_external_ids"`
}

func newProviderStreamRows(streams []domain.ProviderRecurringStream) []providerStreamRow {
	rows := make([]providerStreamRow, 0, len(streams))

	for _, stream := range streams {
		row := providerStreamRow{
			AccountID:              stream.AccountID,
			ExternalID:             stream.ExternalID,
			Direction:              string(stream.Direction),
			Name:                   stream.Name,
			Frequency:              string(stream.Frequency),
			LastAmount:             stream.LastAmount,
			AverageAmount:          stream.AverageAmount,
			Currency:               stream.Currency,
			FirstOn:                stream.FirstOn.Format(time.DateOnly),
			LastOn:                 stream.LastOn.Format(time.DateOnly),
			Status:                 string(stream.Status),
			Active:                 stream.Active,
			Category:               stream.Category,
			CategoryDetailed:       stream.CategoryDetailed,
			TransactionExternalIDs: stream.TransactionExternalIDs,
		}

		if stream.NextOn != nil {
			nextOn := stream.NextOn.Format(time.DateOnly)
			row.NextOn = &nextOn
		}

		if row.TransactionExternalIDs == nil {
			row.TransactionExternalIDs = []string{}
		}

		rows = append(rows, row)
	}

	return rows
}

const upsertProviderRecurringStreams = `
INSERT INTO recurring_streams (
    user_id,
    account_id,
    external_id,
    origin,
    direction,
    name,
    merchant_key,
    frequency,
    last_amount,
    average_amount,
    currency,
    first_on,
    last_on,
    next_on,
    status,
    active,
    category,
    category_detailed,
    transaction_external_ids
)
SELECT
    a.user_id,
    a.id,
    input.external_id,
    'provider',
    input.direction,
    input.name,
    lower(regexp_replace(btrim(input.name), '\s+', ' ', 'g')),
    input.frequency,
    input.last_amount,
    input.average_amount,
    COALESCE(input.currency, a.currency),
    input.first_on,
    input.last_on,
    input.next_on,
    input.status,
    input.active,
    input.category,
    input.category_detailed,
    input.transaction_external_ids
FROM jsonb_to_recordset($3::jsonb) AS input (
    account_id                uuid,
    external_id               text,
    direction                 text,
    name                      text,
    frequency                 text,
    last_amount               numeric,
    average_amount            numeric,
    currency                  text,
    first_on                  date,
    last_on                   date,
    next_on                   date,
    status                    text,
    active                    boolean,
    category                  text,
    category_detailed         text,
    transaction_external_ids  text[]
)
JOIN accounts AS a ON a.id = input.account_id
WHERE a.user_id = $1
  AND a.connection_id = $2
ON CONFLICT (account_id, external_id) DO UPDATE
SET direction                = EXCLUDED.direction,
    name                     = EXCLUDED.name,
    merchant_key             = EXCLUDED.merchant_key,
    frequency                = EXCLUDED.frequency,
    last_amount              = EXCLUDED.last_amount,
    average_amount           = EXCLUDED.average_amount,
    currency                 = EXCLUDED.currency,
    first_on                 = EXCLUDED.first_on,
    last_on                  = EXCLUDED.last_on,
    next_on                  = EXCLUDED.next_on,
    status                   = EXCLUDED.status,
    active                   = EXCLUDED.active,
    category                 = EXCLUDED.category,
    category_detailed        = EXCLUDED.category_detailed,
    transaction_external_ids = EXCLUDED.transaction_external_ids,
    updated_at               = now();
`

const deleteStaleProviderRecurringStreams = `
DELETE FROM recurring_streams AS s
USING accounts AS a
WHERE a.id = s.account_id
  AND a.user_id = $1
  AND a.connection_id = $2
  AND s.origin = 'provider'
  AND s.external_id <> ALL($3::text[]);
`

func (r *RecurringStreamRepository) ReplaceForConnection(ctx context.Context, userID, connectionID uuid.UUID, streams []domain.ProviderRecurringStream) error {
	rows, err := json.Marshal(newProviderStreamRows(streams))
	if err != nil {
		return fmt.Errorf("encode recurring streams: %w", err)
	}

	if _, err := r.pool.Exec(ctx, upsertProviderRecurringStreams, userID, connectionID, string(rows)); err != nil {
		return fmt.Errorf("upsert recurring streams: %w", err)
	}

	externalIDs := make([]string, 0, len(streams))
	for _, stream := range streams {
		externalIDs = append(externalIDs, stream.ExternalID)
	}

	if _, err := r.pool.Exec(ctx, deleteStaleProviderRecurringStreams, userID, connectionID, externalIDs); err != nil {
		return fmt.Errorf("delete stale recurring streams: %w", err)
	}

	return nil
}
