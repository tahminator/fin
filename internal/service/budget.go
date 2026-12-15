package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/metrics"
	"github.com/tahminator/fin/internal/repository"
)

const (
	maxBudgets        = 50
	overallBudgetName = "All spending"
	budgetsURL        = "/budgets"

	budgetHistoryWeeks  = 156
	budgetHistoryMonths = 36
)

var budgetAmountPattern = regexp.MustCompile(`^\d{1,15}(\.\d{1,4})?$`)

type budgetPusher interface {
	SendToUser(ctx context.Context, userID uuid.UUID, message domain.PushMessage) error
}

type customCategoryGetter interface {
	Get(ctx context.Context, userID, id uuid.UUID) (domain.CustomCategory, error)
}

type BudgetService struct {
	budgets    repository.BudgetRepository
	alerts     repository.BudgetAlertRepository
	categories customCategoryGetter
	pusher     budgetPusher
	recorder   metrics.Recorder
}

func NewBudgetService(
	budgets repository.BudgetRepository,
	alerts repository.BudgetAlertRepository,
	categories customCategoryGetter,
	pusher budgetPusher,
	recorder metrics.Recorder,
) *BudgetService {
	return &BudgetService{budgets: budgets, alerts: alerts, categories: categories, pusher: pusher, recorder: recorder}
}

func (s *BudgetService) resolveCustomCategory(ctx context.Context, userID uuid.UUID, input domain.BudgetInput) (domain.BudgetInput, error) {
	if input.CustomCategoryID == nil {
		return input, nil
	}

	category, err := s.categories.Get(ctx, userID, *input.CustomCategoryID)
	if errors.Is(err, domain.ErrNotFound) {
		return input, fmt.Errorf("%w: unknown custom category", domain.ErrInvalidBudget)
	}

	if err != nil {
		return input, fmt.Errorf("get custom category: %w", err)
	}

	input.Category = &category.Parent

	return input, nil
}

func (s *BudgetService) List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]domain.BudgetStatus, int, error) {
	statuses, err := s.budgets.ListWithSpending(ctx, userID)
	if err != nil {
		return nil, 0, fmt.Errorf("list budgets: %w", err)
	}

	return pageOf(statuses, limit, offset), len(statuses), nil
}

func (s *BudgetService) Transactions(ctx context.Context, userID, id uuid.UUID, day *time.Time, limit, offset int) ([]domain.Transaction, int, error) {
	if _, err := s.budgets.Get(ctx, userID, id); err != nil {
		return nil, 0, err
	}

	transactions, total, err := s.budgets.ListTransactions(ctx, userID, id, day, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list budget transactions: %w", err)
	}

	return transactions, total, nil
}

func (s *BudgetService) History(ctx context.Context, userID, id uuid.UUID) ([]domain.BudgetPeriodSpending, error) {
	budget, err := s.budgets.Get(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	periods := budgetHistoryMonths
	if budget.Period == domain.BudgetPeriodWeekly {
		periods = budgetHistoryWeeks
	}

	history, err := s.budgets.History(ctx, userID, id, periods)
	if err != nil {
		return nil, fmt.Errorf("budget history: %w", err)
	}

	return history, nil
}

func (s *BudgetService) Create(ctx context.Context, userID uuid.UUID, input domain.BudgetInput) (domain.BudgetStatus, error) {
	input, err := s.resolveCustomCategory(ctx, userID, input)
	if err != nil {
		return domain.BudgetStatus{}, err
	}

	if err := validateBudget(input); err != nil {
		return domain.BudgetStatus{}, err
	}

	count, err := s.budgets.Count(ctx, userID)
	if err != nil {
		return domain.BudgetStatus{}, fmt.Errorf("count budgets: %w", err)
	}

	if count >= maxBudgets {
		return domain.BudgetStatus{}, fmt.Errorf("%w: you can have at most %d budgets", domain.ErrConflict, maxBudgets)
	}

	budget, err := s.budgets.Create(ctx, userID, input)
	if err != nil {
		return domain.BudgetStatus{}, err
	}

	return s.checkAndGet(ctx, userID, budget.ID)
}

func (s *BudgetService) Update(ctx context.Context, userID, id uuid.UUID, input domain.BudgetInput) (domain.BudgetStatus, error) {
	input, err := s.resolveCustomCategory(ctx, userID, input)
	if err != nil {
		return domain.BudgetStatus{}, err
	}

	if err := validateBudget(input); err != nil {
		return domain.BudgetStatus{}, err
	}

	current, err := s.budgets.Get(ctx, userID, id)
	if err != nil {
		return domain.BudgetStatus{}, err
	}

	updated, err := s.budgets.Update(ctx, userID, id, input)
	if err != nil {
		return domain.BudgetStatus{}, err
	}

	if alertBaselineChanged(current, updated) {
		if err := s.alerts.DeleteByBudget(ctx, userID, id); err != nil {
			slog.WarnContext(ctx, "clear budget alerts", "budget_id", id, "err", err)
		}
	}

	return s.checkAndGet(ctx, userID, id)
}

func (s *BudgetService) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return s.budgets.Delete(ctx, userID, id)
}

func (s *BudgetService) Check(ctx context.Context, userID uuid.UUID) error {
	statuses, err := s.budgets.ListWithSpending(ctx, userID)
	if err != nil {
		return fmt.Errorf("list budgets: %w", err)
	}

	return s.alert(ctx, userID, statuses)
}

func (s *BudgetService) checkAndGet(ctx context.Context, userID, id uuid.UUID) (domain.BudgetStatus, error) {
	statuses, err := s.budgets.ListWithSpending(ctx, userID)
	if err != nil {
		return domain.BudgetStatus{}, fmt.Errorf("list budgets: %w", err)
	}

	if err := s.alert(ctx, userID, statuses); err != nil {
		slog.WarnContext(ctx, "check budgets", "user_id", userID, "err", err)
	}

	index := slices.IndexFunc(statuses, func(status domain.BudgetStatus) bool {
		return status.ID == id
	})
	if index < 0 {
		return domain.BudgetStatus{}, domain.ErrNotFound
	}

	return statuses[index], nil
}

func (s *BudgetService) alert(ctx context.Context, userID uuid.UUID, statuses []domain.BudgetStatus) error {
	var errs []error

	for _, status := range statuses {
		if !status.Over {
			continue
		}

		created, err := s.alerts.Record(ctx, userID, status.ID, status.PeriodStart, status.Spent)
		if err != nil {
			errs = append(errs, fmt.Errorf("record alert for budget %s: %w", status.ID, err))

			continue
		}

		if !created {
			continue
		}

		s.recorder.BudgetAlerted()

		if err := s.pusher.SendToUser(ctx, userID, budgetMessage(status)); err != nil {
			slog.WarnContext(ctx, "send budget alert", "budget_id", status.ID, "err", err)
		}
	}

	return errors.Join(errs...)
}

func validateBudget(input domain.BudgetInput) error {
	if input.Category != nil && !input.Category.Valid() {
		return fmt.Errorf("%w: unknown category %q", domain.ErrInvalidBudget, *input.Category)
	}

	if !input.Period.Valid() {
		return fmt.Errorf("%w: unknown period %q", domain.ErrInvalidBudget, input.Period)
	}

	if !budgetAmountPattern.MatchString(input.Amount) || !strings.ContainsAny(input.Amount, "123456789") {
		return fmt.Errorf("%w: amount must be a positive number", domain.ErrInvalidBudget)
	}

	return nil
}

func alertBaselineChanged(current, updated domain.Budget) bool {
	return current.Amount != updated.Amount ||
		current.Period != updated.Period ||
		current.Currency != updated.Currency ||
		!equalPointers(current.Category, updated.Category) ||
		!equalPointers(current.CustomCategoryID, updated.CustomCategoryID)
}

func equalPointers[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}

	return *a == *b
}

func budgetMessage(status domain.BudgetStatus) domain.PushMessage {
	body := fmt.Sprintf(
		"%s: %s of %s %s",
		budgetName(status.Budget),
		formatCurrency(status.Spent, status.Currency),
		formatCurrency(status.Amount, status.Currency),
		periodPhrase(status.Period),
	)

	return domain.PushMessage{
		Title: "Over budget",
		Body:  body,
		Tag:   fmt.Sprintf("budget-%s-%s-%s", status.ID, status.PeriodStart.Format(time.DateOnly), status.Spent),
		URL:   budgetsURL,
	}
}

func budgetName(budget domain.Budget) string {
	if budget.CustomCategoryName != nil {
		return *budget.CustomCategoryName
	}

	category := budget.Category

	if category == nil {
		return overallBudgetName
	}

	words := strings.ToLower(strings.ReplaceAll(string(*category), "_", " "))

	return strings.ToUpper(words[:1]) + words[1:]
}

func periodPhrase(period domain.BudgetPeriod) string {
	if period == domain.BudgetPeriodWeekly {
		return "this week"
	}

	return "this month"
}

func formatCurrency(amount, currency string) string {
	formatted := formatMoney(parseDecimal(amount))

	if currency == "USD" {
		return "$" + formatted
	}

	return currency + " " + formatted
}
