package repository

import (
	"context"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
)

type TransactionFilter struct {
	AccountID           *uuid.UUID
	ExcludeAccountID    []uuid.UUID
	ExcludeAccountTypes []domain.AccountType
	Category            *string
	Uncategorized       bool
	SubscriptionID      *uuid.UUID
}

type LocatedTransactionFilter struct {
	Days                *int
	AccountID           *uuid.UUID
	ExcludeAccountID    []uuid.UUID
	ExcludeAccountTypes []domain.AccountType
}

type TransactionRepository interface {
	Get(ctx context.Context, userID, id uuid.UUID) (domain.Transaction, error)
	ListByUser(ctx context.Context, userID uuid.UUID, filter TransactionFilter, limit, offset int) ([]domain.Transaction, int, error)
	ListLocated(ctx context.Context, userID uuid.UUID, filter LocatedTransactionFilter, limit int) ([]domain.LocatedTransaction, error)
	SetCategory(ctx context.Context, userID, id uuid.UUID, category *string) error
	Upsert(ctx context.Context, userID uuid.UUID, transactions []domain.Transaction) error
	DeleteByExternalIDs(ctx context.Context, userID uuid.UUID, externalIDs []string) error
}
