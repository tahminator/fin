package repository

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
)

type SubscriptionFilter struct {
	ExcludeAccountIDs   []uuid.UUID
	ExcludeAccountTypes []domain.AccountType
}

type RecurringStreamRepository interface {
	ReplaceForConnection(ctx context.Context, userID, connectionID uuid.UUID, streams []domain.ProviderRecurringStream) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.RecurringStream, error)
	ListSubscriptions(ctx context.Context, userID uuid.UUID, filter SubscriptionFilter) ([]domain.RecurringStream, error)
	SubscriptionTotals(ctx context.Context, userID uuid.UUID, filter SubscriptionFilter) ([]domain.CurrencyMonthlyTotal, error)
	GetSubscription(ctx context.Context, userID, id uuid.UUID) (domain.RecurringStream, error)
	Dismiss(ctx context.Context, userID, id uuid.UUID) error
	Restore(ctx context.Context, userID, id uuid.UUID) error
	ListForTransaction(ctx context.Context, userID, transactionID uuid.UUID) ([]domain.TransactionStream, error)
	MerchantChargeDates(ctx context.Context, userID, transactionID uuid.UUID) ([]time.Time, error)
	CreateFromTransaction(ctx context.Context, userID, transactionID uuid.UUID, frequency domain.RecurringFrequency) error
}
