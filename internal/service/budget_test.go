package service

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
)

var (
	budgetPeriodStart = time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
	errPushDown       = errors.New("push service unavailable")
)

type budgetFixture struct {
	userID   uuid.UUID
	current  domain.Budget
	statuses []domain.BudgetStatus
	count    int
	alerted  map[uuid.UUID]string
	calls    []string
	created  domain.BudgetInput

	budgets    *fakeBudgets
	alerts     *fakeBudgetAlerts
	categories fakeCustomCategories
	pusher     *fakeBudgetPusher
	recorder   *budgetAlertRecorder
	service    *BudgetService
}

func budgetStatus(category *domain.SpendingCategory, over bool) domain.BudgetStatus {
	return domain.BudgetStatus{
		Budget: domain.Budget{
			ID:       uuid.New(),
			Category: category,
			Period:   domain.BudgetPeriodMonthly,
			Amount:   "500.0000",
			Currency: "USD",
		},
		PeriodStart: budgetPeriodStart,
		PeriodEnd:   budgetPeriodStart.AddDate(0, 1, 0),
		Spent:       "512.4000",
		Over:        over,
	}
}

func newBudgetFixture(t *testing.T) *budgetFixture {
	t.Helper()

	f := &budgetFixture{
		userID:   uuid.New(),
		alerted:  map[uuid.UUID]string{},
		pusher:   &fakeBudgetPusher{},
		recorder: &budgetAlertRecorder{},
	}

	f.current = budgetStatus(new(domain.SpendingCategoryFoodAndDrink), true).Budget
	f.current.UserID = f.userID
	f.statuses = []domain.BudgetStatus{{
		Budget:      f.current,
		PeriodStart: budgetPeriodStart,
		Spent:       "512.4000",
		Over:        true,
	}}

	f.budgets = &fakeBudgets{
		listWithSpending: func(_ context.Context, userID uuid.UUID) ([]domain.BudgetStatus, error) {
			f.record("budgets.list")

			if userID != f.userID {
				t.Errorf("ListWithSpending user = %v, want %v", userID, f.userID)
			}

			return f.statuses, nil
		},
		get: func(_ context.Context, userID, id uuid.UUID) (domain.Budget, error) {
			f.record("budgets.get")

			if userID != f.userID || id != f.current.ID {
				return domain.Budget{}, domain.ErrNotFound
			}

			return f.current, nil
		},
		create: func(_ context.Context, userID uuid.UUID, input domain.BudgetInput) (domain.Budget, error) {
			f.record("budgets.create")
			f.created = input

			return budgetFrom(f.current.ID, userID, input), nil
		},
		update: func(_ context.Context, userID, id uuid.UUID, input domain.BudgetInput) (domain.Budget, error) {
			f.record("budgets.update")

			return budgetFrom(id, userID, input), nil
		},
		count: func(context.Context, uuid.UUID) (int, error) {
			return f.count, nil
		},
	}

	f.alerts = &fakeBudgetAlerts{
		record: func(_ context.Context, userID, budgetID uuid.UUID, periodStart time.Time, spent string) (bool, error) {
			f.record("alerts.record")

			if userID != f.userID || !periodStart.Equal(budgetPeriodStart) {
				t.Errorf("Record got (%v, %v), want (%v, %v)", userID, periodStart, f.userID, budgetPeriodStart)
			}

			previous, ok := f.alerted[budgetID]
			if ok && parseDecimal(spent).Cmp(parseDecimal(previous)) <= 0 {
				return false, nil
			}

			f.alerted[budgetID] = spent

			return true, nil
		},
		deleteByBudget: func(_ context.Context, userID, budgetID uuid.UUID) error {
			f.record("alerts.deleteByBudget")

			if userID == f.userID {
				delete(f.alerted, budgetID)
			}

			return nil
		},
	}

	f.service = NewBudgetService(f.budgets, f.alerts, f.categories, f.pusher, f.recorder)

	return f
}

func budgetFrom(id, userID uuid.UUID, input domain.BudgetInput) domain.Budget {
	return domain.Budget{
		ID:               id,
		UserID:           userID,
		Category:         input.Category,
		CustomCategoryID: input.CustomCategoryID,
		Period:           input.Period,
		Amount:           input.Amount,
		Currency:         input.Currency,
	}
}

func (f *budgetFixture) record(call string) {
	f.calls = append(f.calls, call)
}

func (f *budgetFixture) callCount(call string) int {
	total := 0

	for _, made := range f.calls {
		if made == call {
			total++
		}
	}

	return total
}

func (f *budgetFixture) input() domain.BudgetInput {
	return domain.BudgetInput{
		Category: f.current.Category,
		Period:   f.current.Period,
		Amount:   f.current.Amount,
		Currency: f.current.Currency,
	}
}

func TestBudgetInputValidation(t *testing.T) {
	tests := []struct {
		name    string
		change  func(input *domain.BudgetInput)
		wantErr bool
	}{
		{name: "category budget", change: func(*domain.BudgetInput) {}},
		{name: "overall budget", change: func(input *domain.BudgetInput) { input.Category = nil }},
		{name: "weekly", change: func(input *domain.BudgetInput) { input.Period = domain.BudgetPeriodWeekly }},
		{name: "smallest amount", change: func(input *domain.BudgetInput) { input.Amount = "0.0001" }},
		{name: "whole amount", change: func(input *domain.BudgetInput) { input.Amount = "250" }},
		{name: "non-spending category", change: func(input *domain.BudgetInput) { input.Category = new(domain.SpendingCategory("INCOME")) }, wantErr: true},
		{name: "lowercase category", change: func(input *domain.BudgetInput) { input.Category = new(domain.SpendingCategory("food_and_drink")) }, wantErr: true},
		{name: "unknown period", change: func(input *domain.BudgetInput) { input.Period = "yearly" }, wantErr: true},
		{name: "empty period", change: func(input *domain.BudgetInput) { input.Period = "" }, wantErr: true},
		{name: "zero amount", change: func(input *domain.BudgetInput) { input.Amount = "0" }, wantErr: true},
		{name: "zero with decimals", change: func(input *domain.BudgetInput) { input.Amount = "0.0000" }, wantErr: true},
		{name: "negative amount", change: func(input *domain.BudgetInput) { input.Amount = "-5" }, wantErr: true},
		{name: "exponent", change: func(input *domain.BudgetInput) { input.Amount = "1e3" }, wantErr: true},
		{name: "too many decimals", change: func(input *domain.BudgetInput) { input.Amount = "1.00001" }, wantErr: true},
		{name: "empty amount", change: func(input *domain.BudgetInput) { input.Amount = "" }, wantErr: true},
	}

	operations := []struct {
		name  string
		write string
		run   func(f *budgetFixture, ctx context.Context, input domain.BudgetInput) error
	}{
		{
			name:  "create",
			write: "budgets.create",
			run: func(f *budgetFixture, ctx context.Context, input domain.BudgetInput) error {
				_, err := f.service.Create(ctx, f.userID, input)

				return err
			},
		},
		{
			name:  "update",
			write: "budgets.update",
			run: func(f *budgetFixture, ctx context.Context, input domain.BudgetInput) error {
				_, err := f.service.Update(ctx, f.userID, f.current.ID, input)

				return err
			},
		},
	}

	for _, operation := range operations {
		for _, tt := range tests {
			t.Run(operation.name+" "+tt.name, func(t *testing.T) {
				f := newBudgetFixture(t)
				input := f.input()
				tt.change(&input)

				err := operation.run(f, t.Context(), input)

				if !tt.wantErr {
					if err != nil {
						t.Fatalf("error = %v, want nil", err)
					}

					return
				}

				if !errors.Is(err, domain.ErrInvalidBudget) {
					t.Fatalf("error = %v, want %v", err, domain.ErrInvalidBudget)
				}

				if slices.Contains(f.calls, operation.write) {
					t.Errorf("%s called for invalid input", operation.write)
				}
			})
		}
	}
}

func TestBudgetCreateRefusesMoreThanFiftyBudgets(t *testing.T) {
	tests := []struct {
		name    string
		count   int
		wantErr error
	}{
		{name: "forty-ninth existing", count: 49},
		{name: "at the limit", count: 50, wantErr: domain.ErrConflict},
		{name: "beyond the limit", count: 51, wantErr: domain.ErrConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newBudgetFixture(t)
			f.count = tt.count

			status, err := f.service.Create(t.Context(), f.userID, f.input())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}

			created := slices.Contains(f.calls, "budgets.create")

			if tt.wantErr != nil {
				if created {
					t.Error("budget created beyond the limit")
				}

				return
			}

			if !created || status.ID != f.current.ID || status.Spent != "512.4000" {
				t.Errorf("Create = %+v (created %t), want the created budget with its spending", status, created)
			}
		})
	}
}

func TestBudgetCheckPushesOnlyForNewlyRecordedAlerts(t *testing.T) {
	f := newBudgetFixture(t)

	fresh := budgetStatus(new(domain.SpendingCategoryFoodAndDrink), true)
	alreadyAlerted := budgetStatus(new(domain.SpendingCategoryTravel), true)
	under := budgetStatus(nil, false)
	f.statuses = []domain.BudgetStatus{under, fresh, alreadyAlerted}
	f.alerted[alreadyAlerted.ID] = alreadyAlerted.Spent

	for range 2 {
		if err := f.service.Check(t.Context(), f.userID); err != nil {
			t.Fatalf("Check: %v", err)
		}
	}

	if got := f.callCount("alerts.record"); got != 4 {
		t.Errorf("Record called %d times, want 4 (two over budgets, twice)", got)
	}

	if _, ok := f.alerted[under.ID]; ok {
		t.Error("budget under its limit was recorded")
	}

	if f.recorder.alerted != 1 {
		t.Errorf("BudgetAlerted = %d, want 1", f.recorder.alerted)
	}

	want := []domain.PushMessage{budgetMessage(fresh)}
	if !slices.Equal(f.pusher.messages, want) || !slices.Equal(f.pusher.users, []uuid.UUID{f.userID}) {
		t.Errorf("pushes = %+v to %v, want %+v to %v", f.pusher.messages, f.pusher.users, want, f.userID)
	}
}

func TestBudgetCheckPushesAgainWhenSpendingRisesWhileOver(t *testing.T) {
	f := newBudgetFixture(t)

	status := budgetStatus(new(domain.SpendingCategoryFoodAndDrink), true)
	f.statuses = []domain.BudgetStatus{status}

	spending := []string{"512.4000", "512.4000", "530.0000", "520.0000", "530.0000", "541.1000"}
	for _, spent := range spending {
		f.statuses[0].Spent = spent

		if err := f.service.Check(t.Context(), f.userID); err != nil {
			t.Fatalf("Check: %v", err)
		}
	}

	var got []string
	for _, message := range f.pusher.messages {
		got = append(got, message.Tag)
	}

	tag := func(spent string) string {
		status.Spent = spent

		return budgetMessage(status).Tag
	}

	want := []string{tag("512.4000"), tag("530.0000"), tag("541.1000")}
	if !slices.Equal(got, want) {
		t.Errorf("push tags = %v, want %v", got, want)
	}

	if f.recorder.alerted != len(want) {
		t.Errorf("BudgetAlerted = %d, want %d", f.recorder.alerted, len(want))
	}
}

func TestBudgetAlertMessage(t *testing.T) {
	tests := []struct {
		name     string
		category *domain.SpendingCategory
		custom   *string
		period   domain.BudgetPeriod
		currency string
		amount   string
		spent    string
		wantBody string
	}{
		{
			name:     "monthly category in dollars",
			category: new(domain.SpendingCategoryFoodAndDrink),
			period:   domain.BudgetPeriodMonthly,
			currency: "USD",
			amount:   "500.0000",
			spent:    "512.4000",
			wantBody: "Food and drink: $512.40 of $500.00 this month",
		},
		{
			name:     "weekly overall in euros",
			period:   domain.BudgetPeriodWeekly,
			currency: "EUR",
			amount:   "60.0000",
			spent:    "75.5",
			wantBody: "All spending: EUR 75.50 of EUR 60.00 this week",
		},
		{
			name:     "multi-word category rounds to cents",
			category: new(domain.SpendingCategoryGovernmentAndNonProfit),
			period:   domain.BudgetPeriodMonthly,
			currency: "CAD",
			amount:   "1000.0000",
			spent:    "1000.0050",
			wantBody: "Government and non profit: CAD 1000.01 of CAD 1000.00 this month",
		},
		{
			name:     "custom category uses its own name",
			category: new(domain.SpendingCategoryFoodAndDrink),
			custom:   new("Coffee"),
			period:   domain.BudgetPeriodWeekly,
			currency: "USD",
			amount:   "20.0000",
			spent:    "24",
			wantBody: "Coffee: $24.00 of $20.00 this week",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := budgetStatus(tt.category, true)
			status.CustomCategoryName = tt.custom
			status.Period = tt.period
			status.Currency = tt.currency
			status.Amount = tt.amount
			status.Spent = tt.spent

			want := domain.PushMessage{
				Title: "Over budget",
				Body:  tt.wantBody,
				Tag:   "budget-" + status.ID.String() + "-2026-03-01-" + tt.spent,
				URL:   "/budgets",
			}

			if got := budgetMessage(status); got != want {
				t.Errorf("budgetMessage = %+v, want %+v", got, want)
			}
		})
	}
}

func TestBudgetUpdateClearsAlertsWhenLimitOrCategoryChanges(t *testing.T) {
	tests := []struct {
		name      string
		change    func(input *domain.BudgetInput)
		wantClear bool
	}{
		{name: "amount", change: func(input *domain.BudgetInput) { input.Amount = "450.0000" }, wantClear: true},
		{name: "period", change: func(input *domain.BudgetInput) { input.Period = domain.BudgetPeriodWeekly }, wantClear: true},
		{name: "currency", change: func(input *domain.BudgetInput) { input.Currency = "EUR" }, wantClear: true},
		{name: "category", change: func(input *domain.BudgetInput) { input.Category = new(domain.SpendingCategoryTravel) }, wantClear: true},
		{name: "nothing", change: func(*domain.BudgetInput) {}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newBudgetFixture(t)
			f.alerted[f.current.ID] = "512.4000"

			input := f.input()
			tt.change(&input)

			if _, err := f.service.Update(t.Context(), f.userID, f.current.ID, input); err != nil {
				t.Fatalf("Update: %v", err)
			}

			cleared := slices.Index(f.calls, "alerts.deleteByBudget")

			if (cleared >= 0) != tt.wantClear {
				t.Fatalf("alerts cleared = %t, want %t; calls %v", cleared >= 0, tt.wantClear, f.calls)
			}

			wantPushes := 0
			if tt.wantClear {
				wantPushes = 1

				if cleared > slices.Index(f.calls, "alerts.record") {
					t.Errorf("calls = %v, want alerts cleared before the check", f.calls)
				}
			}

			if len(f.pusher.messages) != wantPushes {
				t.Errorf("pushes = %d, want %d", len(f.pusher.messages), wantPushes)
			}
		})
	}
}

func TestBudgetMovedToCustomCategoryAlertsAtItsLowerSpending(t *testing.T) {
	f := newBudgetFixture(t)
	transit := domain.CustomCategory{ID: uuid.New(), UserID: f.userID, Name: "Transportation", Parent: domain.SpendingCategoryFoodAndDrink}
	f.categories = fakeCustomCategories{transit.ID: transit}
	f.service = NewBudgetService(f.budgets, f.alerts, f.categories, f.pusher, f.recorder)
	f.alerted[f.current.ID] = "251.4800"

	input := f.input()
	input.CustomCategoryID = &transit.ID
	f.statuses[0].Spent = "225.5800"

	if _, err := f.service.Update(t.Context(), f.userID, f.current.ID, input); err != nil {
		t.Fatalf("Update: %v", err)
	}

	f.statuses[0].Spent = "228.5800"

	if err := f.service.Check(t.Context(), f.userID); err != nil {
		t.Fatalf("Check: %v", err)
	}

	if len(f.pusher.messages) != 2 {
		t.Errorf("pushes = %d, want 2 (on the move and when spending rose to 228.58)", len(f.pusher.messages))
	}
}

func TestBudgetUpdateOfUnknownBudgetIsNotFound(t *testing.T) {
	f := newBudgetFixture(t)

	_, err := f.service.Update(t.Context(), uuid.New(), f.current.ID, f.input())
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update error = %v, want %v", err, domain.ErrNotFound)
	}

	if slices.Contains(f.calls, "budgets.update") {
		t.Error("another user's budget was updated")
	}
}

func TestPushErrorsNeverFailBudgetOperations(t *testing.T) {
	tests := []struct {
		name string
		run  func(f *budgetFixture, ctx context.Context) error
	}{
		{
			name: "create",
			run: func(f *budgetFixture, ctx context.Context) error {
				_, err := f.service.Create(ctx, f.userID, f.input())

				return err
			},
		},
		{
			name: "update",
			run: func(f *budgetFixture, ctx context.Context) error {
				input := f.input()
				input.Amount = "400.0000"

				_, err := f.service.Update(ctx, f.userID, f.current.ID, input)

				return err
			},
		},
		{
			name: "check",
			run: func(f *budgetFixture, ctx context.Context) error {
				return f.service.Check(ctx, f.userID)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newBudgetFixture(t)
			f.pusher.err = errPushDown

			if err := tt.run(f, t.Context()); err != nil {
				t.Fatalf("error = %v, want nil", err)
			}

			if len(f.pusher.messages) != 1 || f.recorder.alerted != 1 {
				t.Errorf("pushes = %d, alerts = %d, want one of each", len(f.pusher.messages), f.recorder.alerted)
			}
		})
	}
}

func TestBudgetRecordErrorFailsCheckButNotCreate(t *testing.T) {
	errDatabase := errors.New("database unavailable")

	f := newBudgetFixture(t)
	f.alerts.record = func(context.Context, uuid.UUID, uuid.UUID, time.Time, string) (bool, error) {
		return false, errDatabase
	}

	if err := f.service.Check(t.Context(), f.userID); !errors.Is(err, errDatabase) {
		t.Errorf("Check error = %v, want %v", err, errDatabase)
	}

	if _, err := f.service.Create(t.Context(), f.userID, f.input()); err != nil {
		t.Errorf("Create error = %v, want nil", err)
	}

	if len(f.pusher.messages) != 0 {
		t.Errorf("pushed %d messages without a recorded alert", len(f.pusher.messages))
	}
}

type fakeCustomCategories map[uuid.UUID]domain.CustomCategory

func (f fakeCustomCategories) Get(_ context.Context, userID, id uuid.UUID) (domain.CustomCategory, error) {
	category, ok := f[id]
	if !ok || category.UserID != userID {
		return domain.CustomCategory{}, domain.ErrNotFound
	}

	return category, nil
}

func TestBudgetCreateWithCustomCategoryUsesItsParent(t *testing.T) {
	f := newBudgetFixture(t)
	coffee := domain.CustomCategory{ID: uuid.New(), UserID: f.userID, Name: "Coffee", Parent: domain.SpendingCategoryFoodAndDrink}
	someoneElses := domain.CustomCategory{ID: uuid.New(), UserID: uuid.New(), Name: "Kids", Parent: domain.SpendingCategoryGeneralMerchandise}
	f.categories = fakeCustomCategories{coffee.ID: coffee, someoneElses.ID: someoneElses}
	f.service = NewBudgetService(f.budgets, f.alerts, f.categories, f.pusher, f.recorder)

	input := domain.BudgetInput{CustomCategoryID: &coffee.ID, Period: domain.BudgetPeriodWeekly, Amount: "20", Currency: "USD"}

	if _, err := f.service.Create(t.Context(), f.userID, input); err != nil {
		t.Fatalf("Create: %v", err)
	}

	if f.created.Category == nil || *f.created.Category != domain.SpendingCategoryFoodAndDrink || *f.created.CustomCategoryID != coffee.ID {
		t.Errorf("created = %+v, want Food and drink with the Coffee custom category", f.created)
	}

	for _, id := range []uuid.UUID{someoneElses.ID, uuid.New()} {
		input.CustomCategoryID = &id

		if _, err := f.service.Create(t.Context(), f.userID, input); !errors.Is(err, domain.ErrInvalidBudget) {
			t.Errorf("Create with custom category %s: err = %v, want ErrInvalidBudget", id, err)
		}
	}
}
