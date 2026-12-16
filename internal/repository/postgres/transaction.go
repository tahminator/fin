package postgres

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
)

type TransactionRepository struct {
	pool *pgxpool.Pool
}

func NewTransactionRepository(pool *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{pool: pool}
}

const getTransactionByUser = `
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
FROM transactions AS t
JOIN accounts AS a ON a.id = t.account_id
WHERE t.user_id = $1
  AND t.id = $2;
`

func (r *TransactionRepository) Get(ctx context.Context, userID, id uuid.UUID) (domain.Transaction, error) {
	rows, err := r.pool.Query(ctx, getTransactionByUser, userID, id)
	if err != nil {
		return domain.Transaction{}, fmt.Errorf("query transaction: %w", err)
	}

	transaction, err := pgx.CollectExactlyOneRow(
		rows,
		pgx.RowToStructByName[domain.Transaction],
	)
	if err != nil {
		return domain.Transaction{}, notFound(err)
	}

	return transaction, nil
}

const listTransactionsByUser = `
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
FROM transactions AS t
JOIN accounts AS a ON a.id = t.account_id
WHERE t.user_id = $1
  AND ($2::uuid IS NULL OR t.account_id = $2)
  AND ($5::uuid[] IS NULL OR t.account_id <> ALL($5::uuid[]))
  AND a.type <> ALL($6::text[])
  AND ($7::text IS NULL OR t.category = $7)
  AND (NOT $8::bool OR t.category IS NULL)
  AND ($9::uuid IS NULL OR EXISTS (
      SELECT 1
      FROM recurring_streams AS s
      WHERE s.user_id = $1
        AND s.id = $9
        AND ` + streamCharge + `
  ))
  AND ($10::text IS NULL
       OR t.name ILIKE $10 ESCAPE '\'
       OR t.merchant_name ILIKE $10 ESCAPE '\'
       OR abs(t.amount) = $11::numeric)
  AND ($12::date IS NULL OR t.posted_on >= $12)
  AND ($13::date IS NULL OR t.posted_on <= $13)
  AND ($14::numeric IS NULL OR abs(t.amount) >= $14)
  AND ($15::numeric IS NULL OR abs(t.amount) <= $15)
ORDER BY t.posted_on DESC, t.id DESC
LIMIT $3
OFFSET $4;
`

const countTransactionsByUser = `
SELECT COUNT(*) AS count
FROM transactions AS t
JOIN accounts AS a ON a.id = t.account_id
WHERE t.user_id = $1
  AND ($2::uuid IS NULL OR t.account_id = $2)
  AND ($3::uuid[] IS NULL OR t.account_id <> ALL($3::uuid[]))
  AND a.type <> ALL($4::text[])
  AND ($5::text IS NULL OR t.category = $5)
  AND (NOT $6::bool OR t.category IS NULL)
  AND ($7::uuid IS NULL OR EXISTS (
      SELECT 1
      FROM recurring_streams AS s
      WHERE s.user_id = $1
        AND s.id = $7
        AND ` + streamCharge + `
  ))
  AND ($8::text IS NULL
       OR t.name ILIKE $8 ESCAPE '\'
       OR t.merchant_name ILIKE $8 ESCAPE '\'
       OR abs(t.amount) = $9::numeric)
  AND ($10::date IS NULL OR t.posted_on >= $10)
  AND ($11::date IS NULL OR t.posted_on <= $11)
  AND ($12::numeric IS NULL OR abs(t.amount) >= $12)
  AND ($13::numeric IS NULL OR abs(t.amount) <= $13);
`

func (r *TransactionRepository) ListByUser(
	ctx context.Context,
	userID uuid.UUID,
	filter repository.TransactionFilter,
	limit, offset int,
) ([]domain.Transaction, int, error) {
	excludeAccountTypes := accountTypeStrings(filter.ExcludeAccountTypes)
	search := searchPattern(filter.Search)

	rows, err := r.pool.Query(ctx, listTransactionsByUser, userID, filter.AccountID, limit, offset, filter.ExcludeAccountID, excludeAccountTypes, filter.Category, filter.Uncategorized, filter.SubscriptionID, search, filter.SearchAmount, filter.From, filter.To, filter.MinAmount, filter.MaxAmount)
	if err != nil {
		return nil, 0, fmt.Errorf("query transactions: %w", err)
	}

	transactions, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Transaction])
	if err != nil {
		return nil, 0, fmt.Errorf("collect transactions: %w", err)
	}

	total, err := count(ctx, r.pool, countTransactionsByUser, userID, filter.AccountID, filter.ExcludeAccountID, excludeAccountTypes, filter.Category, filter.Uncategorized, filter.SubscriptionID, search, filter.SearchAmount, filter.From, filter.To, filter.MinAmount, filter.MaxAmount)
	if err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

func searchPattern(search *string) *string {
	if search == nil {
		return nil
	}

	pattern := "%" + escapeLike(*search) + "%"

	return &pattern
}

const listLocatedTransactionsByUser = `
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
    t.note,
    COALESCE(t.latitude, g.latitude)   AS latitude,
    COALESCE(t.longitude, g.longitude) AS longitude,
    t.address,
    t.city,
    t.region,
    t.country
FROM transactions AS t
JOIN accounts AS a ON a.id = t.account_id
LEFT JOIN geocodes AS g ON g.place_key = t.place_key
WHERE t.user_id = $1
  AND COALESCE(t.latitude, g.latitude) IS NOT NULL
  AND COALESCE(t.longitude, g.longitude) IS NOT NULL
  AND ($2::int IS NULL OR t.posted_on > current_date - $2::int)
  AND ($3::uuid IS NULL OR t.account_id = $3)
  AND ($4::uuid[] IS NULL OR t.account_id <> ALL($4::uuid[]))
  AND a.type <> ALL($5::text[])
ORDER BY t.posted_on DESC, t.id DESC
LIMIT $6;
`

func (r *TransactionRepository) ListLocated(
	ctx context.Context,
	userID uuid.UUID,
	filter repository.LocatedTransactionFilter,
	limit int,
) ([]domain.LocatedTransaction, error) {
	rows, err := r.pool.Query(
		ctx,
		listLocatedTransactionsByUser,
		userID,
		filter.Days,
		filter.AccountID,
		filter.ExcludeAccountID,
		accountTypeStrings(filter.ExcludeAccountTypes),
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("query located transactions: %w", err)
	}

	transactions, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.LocatedTransaction])
	if err != nil {
		return nil, fmt.Errorf("collect located transactions: %w", err)
	}

	return transactions, nil
}

const setTransactionCategory = `
UPDATE transactions AS t
SET category_override = $3,
    category          = COALESCE($3, (
        SELECT c.parent
        FROM custom_categories AS c
        WHERE c.id = t.custom_category_id
    ), t.provider_category),
    updated_at        = now()
WHERE t.user_id = $1
  AND t.id = $2;
`

const setTransactionExcluded = `
UPDATE transactions
SET excluded   = $3,
    updated_at = now()
WHERE user_id = $1
  AND id = $2;
`

func (r *TransactionRepository) SetExcluded(ctx context.Context, userID, id uuid.UUID, excluded bool) error {
	tag, err := r.pool.Exec(ctx, setTransactionExcluded, userID, id, excluded)
	if err != nil {
		return fmt.Errorf("set transaction excluded: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}

const setTransactionNote = `
UPDATE transactions
SET note       = $3,
    updated_at = now()
WHERE user_id = $1
  AND id = $2;
`

func (r *TransactionRepository) SetNote(ctx context.Context, userID, id uuid.UUID, note *string) error {
	tag, err := r.pool.Exec(ctx, setTransactionNote, userID, id, note)
	if err != nil {
		return fmt.Errorf("set transaction note: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *TransactionRepository) SetCategory(ctx context.Context, userID, id uuid.UUID, category *string) error {
	tag, err := r.pool.Exec(ctx, setTransactionCategory, userID, id, category)
	if err != nil {
		return fmt.Errorf("set transaction category: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}

const upsertTransactions = `
INSERT INTO transactions (
    user_id,
    account_id,
    external_id,
    amount,
    currency,
    posted_on,
    authorized_on,
    name,
    merchant_name,
    category,
    provider_category,
    category_override,
    custom_category_id,
    custom_category_manual,
    excluded,
    note,
    pending,
    latitude,
    longitude,
    address,
    city,
    region,
    postal_code,
    country
)
SELECT
    a.user_id,
    a.id,
    input.external_id,
    input.amount::numeric,
    input.currency,
    input.posted_on,
    input.authorized_on,
    input.name,
    input.merchant_name,
    COALESCE(p.category_override, pc.parent, input.category),
    input.category,
    p.category_override,
    p.custom_category_id,
    COALESCE(p.custom_category_manual, false),
    COALESCE(p.excluded, false),
    p.note,
    input.pending,
    input.latitude,
    input.longitude,
    input.address,
    input.city,
    input.region,
    input.postal_code,
    input.country
FROM unnest(
    $2::uuid[],
    $3::text[],
    $4::text[],
    $5::text[],
    $6::date[],
    $7::date[],
    $8::text[],
    $9::text[],
    $10::text[],
    $11::boolean[],
    $12::text[],
    $13::float8[],
    $14::float8[],
    $15::text[],
    $16::text[],
    $17::text[],
    $18::text[],
    $19::text[]
) AS input (
    account_id,
    external_id,
    amount,
    currency,
    posted_on,
    authorized_on,
    name,
    merchant_name,
    category,
    pending,
    pending_external_id,
    latitude,
    longitude,
    address,
    city,
    region,
    postal_code,
    country
)
JOIN accounts AS a ON a.id = input.account_id
LEFT JOIN transactions AS p
    ON p.account_id = a.id
   AND p.external_id = input.pending_external_id
LEFT JOIN custom_categories AS pc ON pc.id = p.custom_category_id
WHERE a.user_id = $1
ON CONFLICT (account_id, external_id) DO UPDATE
SET amount            = EXCLUDED.amount,
    currency          = EXCLUDED.currency,
    posted_on         = EXCLUDED.posted_on,
    authorized_on     = EXCLUDED.authorized_on,
    name              = EXCLUDED.name,
    merchant_name     = EXCLUDED.merchant_name,
    category          = COALESCE(transactions.category_override, (
        SELECT c.parent
        FROM custom_categories AS c
        WHERE c.id = transactions.custom_category_id
    ), EXCLUDED.provider_category),
    provider_category = EXCLUDED.provider_category,
    pending           = EXCLUDED.pending,
    latitude          = EXCLUDED.latitude,
    longitude         = EXCLUDED.longitude,
    address           = EXCLUDED.address,
    city              = EXCLUDED.city,
    region            = EXCLUDED.region,
    postal_code       = EXCLUDED.postal_code,
    country           = EXCLUDED.country,
    updated_at        = now();
`

func (r *TransactionRepository) Upsert(ctx context.Context, userID uuid.UUID, transactions []domain.Transaction) error {
	if len(transactions) == 0 {
		return nil
	}

	columns := newTransactionColumns(transactions)

	_, err := r.pool.Exec(
		ctx,
		upsertTransactions,
		userID,
		columns.accountIDs,
		columns.externalIDs,
		columns.amounts,
		columns.currencies,
		columns.postedOn,
		columns.authorizedOn,
		columns.names,
		columns.merchantNames,
		columns.categories,
		columns.pending,
		columns.pendingIDs,
		columns.latitudes,
		columns.longitudes,
		columns.addresses,
		columns.cities,
		columns.regions,
		columns.postalCodes,
		columns.countries,
	)
	if err != nil {
		return fmt.Errorf("upsert transactions: %w", err)
	}

	return applyCustomCategoryRules(ctx, r.pool, userID)
}

const deleteTransactionsByExternalIDs = `
DELETE FROM transactions
WHERE user_id = $1
  AND external_id = ANY($2::text[]);
`

func (r *TransactionRepository) DeleteByExternalIDs(ctx context.Context, userID uuid.UUID, externalIDs []string) error {
	if len(externalIDs) == 0 {
		return nil
	}

	_, err := r.pool.Exec(ctx, deleteTransactionsByExternalIDs, userID, externalIDs)
	if err != nil {
		return fmt.Errorf("delete transactions: %w", err)
	}

	return nil
}
