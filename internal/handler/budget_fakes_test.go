package handler_test

import (
	"context"
	"fmt"
	"slices"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/handler"
	"github.com/tahminator/fin/internal/metrics"
	"github.com/tahminator/fin/internal/repository"
	"github.com/tahminator/fin/internal/service"
)

var budgetPeriodStart = time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)

type fakeBudgets struct {
	repository.BudgetRepository
	statuses     []domain.BudgetStatus
	transactions map[uuid.UUID][]domain.Transaction
	history      []domain.BudgetPeriodSpending
	listedDay    *time.Time
	periods      int
}

func (f *fakeBudgets) ListTransactions(_ context.Context, userID, id uuid.UUID, day *time.Time, limit, offset int) ([]domain.Transaction, int, error) {
	if f.find(userID, id) < 0 {
		return nil, 0, nil
	}

	f.listedDay = day
	all := f.transactions[id]
	start := min(offset, len(all))
	end := min(start+limit, len(all))

	return all[start:end], len(all), nil
}

func (f *fakeBudgets) ListWithSpending(_ context.Context, userID uuid.UUID) ([]domain.BudgetStatus, error) {
	var owned []domain.BudgetStatus

	for _, status := range f.statuses {
		if status.UserID == userID {
			owned = append(owned, status)
		}
	}

	return owned, nil
}

func (f *fakeBudgets) History(_ context.Context, userID, id uuid.UUID, periods int) ([]domain.BudgetPeriodSpending, error) {
	if f.find(userID, id) < 0 {
		return nil, nil
	}

	f.periods = periods

	return f.history, nil
}

func (f *fakeBudgets) Get(_ context.Context, userID, id uuid.UUID) (domain.Budget, error) {
	index := f.find(userID, id)
	if index < 0 {
		return domain.Budget{}, domain.ErrNotFound
	}

	return f.statuses[index].Budget, nil
}

func (f *fakeBudgets) Create(_ context.Context, userID uuid.UUID, input domain.BudgetInput) (domain.Budget, error) {
	if f.duplicates(userID, uuid.UUID{}, input) {
		return domain.Budget{}, fmt.Errorf("%w: duplicate budget", domain.ErrConflict)
	}

	status := spendingStatus(userID, input, "0.0000")
	f.statuses = append(f.statuses, status)

	return status.Budget, nil
}

func (f *fakeBudgets) Update(_ context.Context, userID, id uuid.UUID, input domain.BudgetInput) (domain.Budget, error) {
	index := f.find(userID, id)
	if index < 0 {
		return domain.Budget{}, domain.ErrNotFound
	}

	if f.duplicates(userID, id, input) {
		return domain.Budget{}, fmt.Errorf("%w: duplicate budget", domain.ErrConflict)
	}

	status := spendingStatus(userID, input, f.statuses[index].Spent)
	status.ID = id
	f.statuses[index] = status

	return status.Budget, nil
}

func (f *fakeBudgets) Delete(_ context.Context, userID, id uuid.UUID) error {
	index := f.find(userID, id)
	if index < 0 {
		return domain.ErrNotFound
	}

	f.statuses = slices.Delete(f.statuses, index, index+1)

	return nil
}

func (f *fakeBudgets) Count(ctx context.Context, userID uuid.UUID) (int, error) {
	owned, err := f.ListWithSpending(ctx, userID)

	return len(owned), err
}

func (f *fakeBudgets) find(userID, id uuid.UUID) int {
	return slices.IndexFunc(f.statuses, func(status domain.BudgetStatus) bool {
		return status.UserID == userID && status.ID == id
	})
}

func (f *fakeBudgets) duplicates(userID, except uuid.UUID, input domain.BudgetInput) bool {
	return slices.ContainsFunc(f.statuses, func(status domain.BudgetStatus) bool {
		sameCategory := (status.Category == nil && input.Category == nil) ||
			(status.Category != nil && input.Category != nil && *status.Category == *input.Category)

		return status.UserID == userID && status.ID != except && sameCategory &&
			status.Period == input.Period && status.Currency == input.Currency
	})
}

func spendingStatus(userID uuid.UUID, input domain.BudgetInput, spent string) domain.BudgetStatus {
	return domain.BudgetStatus{
		Budget: domain.Budget{
			ID:       uuid.New(),
			UserID:   userID,
			Category: input.Category,
			Period:   input.Period,
			Amount:   input.Amount,
			Currency: input.Currency,
		},
		PeriodStart: budgetPeriodStart,
		PeriodEnd:   budgetPeriodStart.AddDate(0, 1, 0),
		Spent:       spent,
		Remaining:   input.Amount,
	}
}

type fakeBudgetAlerts struct {
	repository.BudgetAlertRepository
	current []domain.BudgetAlert
}

func (f *fakeBudgetAlerts) Record(context.Context, uuid.UUID, uuid.UUID, time.Time, string) (bool, error) {
	return false, nil
}

func (f *fakeBudgetAlerts) ListCurrent(context.Context, uuid.UUID) ([]domain.BudgetAlert, error) {
	return f.current, nil
}

func (f *fakeBudgetAlerts) DeleteByBudget(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

type silentPusher struct{}

func (silentPusher) SendToUser(context.Context, uuid.UUID, domain.PushMessage) error {
	return nil
}

func newBudgetHandler(budgets *fakeBudgets) *handler.BudgetHandler {
	return handler.NewBudgetHandler(service.NewBudgetService(budgets, &fakeBudgetAlerts{}, nil, silentPusher{}, metrics.Noop{}))
}
