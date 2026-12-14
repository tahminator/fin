package postgres

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/fin/internal/domain"
)

type TransactionImportRepository struct {
	pool *pgxpool.Pool
}

func NewTransactionImportRepository(pool *pgxpool.Pool) *TransactionImportRepository {
	return &TransactionImportRepository{pool: pool}
}

const importedPattern = domain.ImportedExternalIDPrefix + "%"

const providerStart = `
SELECT MIN(t.posted_on) AS first_posted_on
FROM transactions AS t
WHERE t.user_id = $1
  AND t.account_id = $2
  AND t.external_id NOT LIKE $3;
`

func (r *TransactionImportRepository) ProviderStart(ctx context.Context, userID, accountID uuid.UUID) (*time.Time, error) {
	var start *time.Time

	err := r.pool.QueryRow(ctx, providerStart, userID, accountID, importedPattern).Scan(&start)
	if err != nil {
		return nil, fmt.Errorf("query provider start: %w", err)
	}

	return start, nil
}

const importedRange = `
SELECT
    COUNT(*)::int AS count,
    MIN(t.posted_on) AS first_posted_on,
    MAX(t.posted_on) AS last_posted_on
FROM transactions AS t
WHERE t.user_id = $1
  AND t.account_id = $2
  AND t.external_id LIKE $3;
`

func (r *TransactionImportRepository) ImportedRange(ctx context.Context, userID, accountID uuid.UUID) (domain.ImportedRange, error) {
	rows, err := r.pool.Query(ctx, importedRange, userID, accountID, importedPattern)
	if err != nil {
		return domain.ImportedRange{}, fmt.Errorf("query imported range: %w", err)
	}

	imported, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.ImportedRange])
	if err != nil {
		return domain.ImportedRange{}, fmt.Errorf("collect imported range: %w", err)
	}

	return imported, nil
}

const providerNameCategories = `
SELECT
    t.name,
    t.provider_category AS category,
    t.amount < 0 AS outflow
FROM transactions AS t
WHERE t.user_id = $1
  AND t.account_id = $2
  AND t.external_id NOT LIKE $3
  AND t.provider_category IS NOT NULL;
`

func (r *TransactionImportRepository) ProviderNameCategories(ctx context.Context, userID, accountID uuid.UUID) ([]domain.NameCategory, error) {
	rows, err := r.pool.Query(ctx, providerNameCategories, userID, accountID, importedPattern)
	if err != nil {
		return nil, fmt.Errorf("query provider categories: %w", err)
	}

	categories, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.NameCategory])
	if err != nil {
		return nil, fmt.Errorf("collect provider categories: %w", err)
	}

	return categories, nil
}

const deleteImported = `
DELETE FROM transactions
WHERE user_id = $1
  AND account_id = $2
  AND external_id LIKE $3;
`

func (r *TransactionImportRepository) DeleteImported(ctx context.Context, userID, accountID uuid.UUID) (int, error) {
	tag, err := r.pool.Exec(ctx, deleteImported, userID, accountID, importedPattern)
	if err != nil {
		return 0, fmt.Errorf("delete imported transactions: %w", err)
	}

	return int(tag.RowsAffected()), nil
}
