package repository

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
)

type TransactionImportRepository interface {
	ProviderStart(ctx context.Context, userID, accountID uuid.UUID) (*time.Time, error)
	ImportedRange(ctx context.Context, userID, accountID uuid.UUID) (domain.ImportedRange, error)
	ProviderNameCategories(ctx context.Context, userID, accountID uuid.UUID) ([]domain.NameCategory, error)
	DeleteImported(ctx context.Context, userID, accountID uuid.UUID) (int, error)
}
