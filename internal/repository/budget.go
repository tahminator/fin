package repository

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
)

type BudgetRepository interface {
	ListWithSpending(ctx context.Context, userID uuid.UUID) ([]domain.BudgetStatus, error)
	ListTransactions(ctx context.Context, userID, id uuid.UUID, day *time.Time, limit, offset int) ([]domain.Transaction, int, error)
	History(ctx context.Context, userID, id uuid.UUID, periods int) ([]domain.BudgetPeriodSpending, error)
	Get(ctx context.Context, userID, id uuid.UUID) (domain.Budget, error)
	Create(ctx context.Context, userID uuid.UUID, input domain.BudgetInput) (domain.Budget, error)
	Update(ctx context.Context, userID, id uuid.UUID, input domain.BudgetInput) (domain.Budget, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
	Count(ctx context.Context, userID uuid.UUID) (int, error)
}

type BudgetAlertRepository interface {
	Record(ctx context.Context, userID, budgetID uuid.UUID, periodStart time.Time, spent string) (bool, error)
	ListCurrent(ctx context.Context, userID uuid.UUID) ([]domain.BudgetAlert, error)
	DeleteByBudget(ctx context.Context, userID, budgetID uuid.UUID) error
}

type CustomCategoryRepository interface {
	List(ctx context.Context, userID uuid.UUID) ([]domain.CustomCategory, error)
	Get(ctx context.Context, userID, id uuid.UUID) (domain.CustomCategory, error)
	Count(ctx context.Context, userID uuid.UUID) (int, error)
	Create(ctx context.Context, userID uuid.UUID, input domain.CustomCategoryInput) (domain.CustomCategory, error)
	Update(ctx context.Context, userID, id uuid.UUID, input domain.CustomCategoryInput) (domain.CustomCategory, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
	SetTransaction(ctx context.Context, userID, transactionID uuid.UUID, id *uuid.UUID, manual bool) error
}
