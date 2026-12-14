package handler_test

import (
	"net/http"
	"reflect"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/handler"
)

func foodBudget(owner domain.User) domain.BudgetStatus {
	status := spendingStatus(owner.ID, domain.BudgetInput{
		Category: new(domain.SpendingCategoryFoodAndDrink),
		Period:   domain.BudgetPeriodMonthly,
		Amount:   "500.0000",
		Currency: "USD",
	}, "512.4000")
	status.Remaining = "-12.4000"
	status.Over = true

	return status
}

func budgetBody(category any, period, amount, currency string) map[string]any {
	return map[string]any{"category": category, "period": period, "amount": amount, "currency": currency}
}

func TestBudgetTenancy(t *testing.T) {
	owner := newUser()
	intruder := newUser()
	budget := foodBudget(owner)
	budgets := &fakeBudgets{statuses: []domain.BudgetStatus{budget}}
	api := newAPI(t, intruder, newBudgetHandler(budgets))
	path := "/api/budgets/" + budget.ID.String()

	if rec := api.Put(path, budgetBody(nil, "weekly", "10", "USD")); rec.Code != http.StatusNotFound {
		t.Errorf("PUT status = %d, want %d; body %s", rec.Code, http.StatusNotFound, rec.Body.String())
	}

	if rec := api.Delete(path); rec.Code != http.StatusNotFound {
		t.Errorf("DELETE status = %d, want %d; body %s", rec.Code, http.StatusNotFound, rec.Body.String())
	}

	rec := api.Get("/api/budgets")
	if page := decode[handler.Page[handler.Budget]](t, rec); page.Total != 0 || len(page.Items) != 0 {
		t.Errorf("intruder list = %+v, want empty", page)
	}

	if len(budgets.statuses) != 1 || budgets.statuses[0] != budget {
		t.Errorf("owner's budget changed: %+v", budgets.statuses)
	}
}

func TestBudgetListMapsSpending(t *testing.T) {
	owner := newUser()
	budget := foodBudget(owner)
	api := newAPI(t, owner, newBudgetHandler(&fakeBudgets{statuses: []domain.BudgetStatus{budget}}))

	rec := api.Get("/api/budgets")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body %s", rec.Code, rec.Body.String())
	}

	page := decode[handler.Page[handler.Budget]](t, rec)

	want := handler.Budget{
		ID:          budget.ID,
		Category:    budget.Category,
		Period:      domain.BudgetPeriodMonthly,
		Amount:      "500.0000",
		Currency:    "USD",
		PeriodStart: "2026-03-01",
		PeriodEnd:   "2026-04-01",
		Spent:       "512.4000",
		Remaining:   "-12.4000",
		Over:        true,
	}

	if page.Total != 1 || !reflect.DeepEqual(page.Items, []handler.Budget{want}) {
		t.Errorf("page = %+v, want one item %+v", page, want)
	}
}

func TestBudgetTransactions(t *testing.T) {
	owner := newUser()
	budget := foodBudget(owner)
	coffee := domain.Transaction{
		ID:           uuid.New(),
		AccountID:    uuid.New(),
		AccountName:  "Checking",
		Amount:       "-4.5000",
		Currency:     new("USD"),
		PostedOn:     time.Date(2026, time.March, 12, 0, 0, 0, 0, time.UTC),
		Name:         "BLUE BOTTLE 123",
		MerchantName: new("Blue Bottle"),
		Category:     new("FOOD_AND_DRINK"),
	}
	groceries := domain.Transaction{
		ID:          uuid.New(),
		AccountID:   coffee.AccountID,
		AccountName: "Checking",
		Amount:      "-59.5000",
		Currency:    new("USD"),
		PostedOn:    time.Date(2026, time.March, 3, 0, 0, 0, 0, time.UTC),
		Name:        "Market",
		Category:    new("FOOD_AND_DRINK"),
		Pending:     true,
	}
	budgets := &fakeBudgets{
		statuses:     []domain.BudgetStatus{budget},
		transactions: map[uuid.UUID][]domain.Transaction{budget.ID: {coffee, groceries}},
	}
	path := "/api/budgets/" + budget.ID.String() + "/transactions"

	t.Run("owner", func(t *testing.T) {
		rec := newAPI(t, owner, newBudgetHandler(budgets)).Get(path)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d; body %s", rec.Code, rec.Body.String())
		}

		page := decode[handler.Page[handler.Transaction]](t, rec)

		if page.Total != 2 || len(page.Items) != 2 {
			t.Fatalf("page = %+v, want two items", page)
		}

		if got := page.Items[0]; got.ID != coffee.ID || got.PostedOn != "2026-03-12" || got.Amount != "-4.5000" || *got.MerchantName != "Blue Bottle" {
			t.Errorf("first item = %+v, want the coffee", got)
		}

		if got := page.Items[1]; got.ID != groceries.ID || !got.Pending {
			t.Errorf("second item = %+v, want the pending groceries", got)
		}
	})

	t.Run("pages", func(t *testing.T) {
		rec := newAPI(t, owner, newBudgetHandler(budgets)).Get(path + "?page=2&pageSize=1")
		page := decode[handler.Page[handler.Transaction]](t, rec)

		if page.Total != 2 || page.HasNext || len(page.Items) != 1 || page.Items[0].ID != groceries.ID {
			t.Errorf("page 2 = %+v, want only the groceries", page)
		}
	})

	t.Run("period", func(t *testing.T) {
		rec := newAPI(t, owner, newBudgetHandler(budgets)).Get(path + "?period=2026-02-10")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d; body %s", rec.Code, rec.Body.String())
		}

		if want := time.Date(2026, time.February, 10, 0, 0, 0, 0, time.UTC); budgets.listedDay == nil || !budgets.listedDay.Equal(want) {
			t.Errorf("listed day = %v, want %v", budgets.listedDay, want)
		}

		rec = newAPI(t, owner, newBudgetHandler(budgets)).Get(path)
		if rec.Code != http.StatusOK || budgets.listedDay != nil {
			t.Errorf("without period: status %d, day %v; want the current period", rec.Code, budgets.listedDay)
		}

		if rec := newAPI(t, owner, newBudgetHandler(budgets)).Get(path + "?period=last-week"); rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("bad period status = %d, want 422", rec.Code)
		}
	})

	t.Run("another user", func(t *testing.T) {
		rec := newAPI(t, newUser(), newBudgetHandler(budgets)).Get(path)
		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want %d; body %s", rec.Code, http.StatusNotFound, rec.Body.String())
		}
	})

	t.Run("not a uuid", func(t *testing.T) {
		rec := newAPI(t, owner, newBudgetHandler(budgets)).Get("/api/budgets/nope/transactions")
		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
		}
	})
}

func TestBudgetWrites(t *testing.T) {
	owner := newUser()
	existing := foodBudget(owner)
	overall := spendingStatus(owner.ID, domain.BudgetInput{Period: domain.BudgetPeriodWeekly, Amount: "100.0000", Currency: "USD"}, "0.0000")

	tests := []struct {
		name     string
		statuses func() []domain.BudgetStatus
		method   string
		path     string
		body     map[string]any
		want     int
	}{
		{
			name:   "create",
			method: http.MethodPost,
			path:   "/api/budgets",
			body:   budgetBody("TRAVEL", "monthly", "1200.50", "USD"),
			want:   http.StatusCreated,
		},
		{
			name:   "create overall",
			method: http.MethodPost,
			path:   "/api/budgets",
			body:   budgetBody(nil, "monthly", "3000", "USD"),
			want:   http.StatusCreated,
		},
		{
			name:   "create duplicate",
			method: http.MethodPost,
			path:   "/api/budgets",
			body:   budgetBody("FOOD_AND_DRINK", "monthly", "300", "USD"),
			want:   http.StatusConflict,
		},
		{
			name:   "create over the limit",
			method: http.MethodPost,
			path:   "/api/budgets",
			statuses: func() []domain.BudgetStatus {
				statuses := make([]domain.BudgetStatus, 0, 50)

				for range 50 {
					statuses = append(statuses, spendingStatus(owner.ID, domain.BudgetInput{Period: domain.BudgetPeriodMonthly, Amount: "1", Currency: "XXX"}, "0"))
				}

				return statuses
			},
			body: budgetBody("TRAVEL", "monthly", "100", "USD"),
			want: http.StatusConflict,
		},
		{
			name:   "update into a duplicate",
			method: http.MethodPut,
			path:   "/api/budgets/" + overall.ID.String(),
			body:   budgetBody("FOOD_AND_DRINK", "monthly", "300", "USD"),
			want:   http.StatusConflict,
		},
		{
			name:   "update",
			method: http.MethodPut,
			path:   "/api/budgets/" + existing.ID.String(),
			body:   budgetBody("FOOD_AND_DRINK", "weekly", "120", "USD"),
			want:   http.StatusOK,
		},
		{
			name:   "delete",
			method: http.MethodDelete,
			path:   "/api/budgets/" + existing.ID.String(),
			want:   http.StatusNoContent,
		},
		{
			name:   "zero amount",
			method: http.MethodPost,
			path:   "/api/budgets",
			body:   budgetBody("TRAVEL", "monthly", "0.00", "USD"),
			want:   http.StatusUnprocessableEntity,
		},
		{
			name:   "negative amount",
			method: http.MethodPut,
			path:   "/api/budgets/" + existing.ID.String(),
			body:   budgetBody("TRAVEL", "monthly", "-5", "USD"),
			want:   http.StatusUnprocessableEntity,
		},
		{
			name:   "non-spending category",
			method: http.MethodPost,
			path:   "/api/budgets",
			body:   budgetBody("INCOME", "monthly", "100", "USD"),
			want:   http.StatusUnprocessableEntity,
		},
		{
			name:   "unknown period",
			method: http.MethodPost,
			path:   "/api/budgets",
			body:   budgetBody("TRAVEL", "yearly", "100", "USD"),
			want:   http.StatusUnprocessableEntity,
		},
		{
			name:   "lowercase currency",
			method: http.MethodPost,
			path:   "/api/budgets",
			body:   budgetBody("TRAVEL", "monthly", "100", "usd"),
			want:   http.StatusUnprocessableEntity,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			statuses := []domain.BudgetStatus{existing, overall}
			if tt.statuses != nil {
				statuses = tt.statuses()
			}

			api := newAPI(t, owner, newBudgetHandler(&fakeBudgets{statuses: statuses}))

			var args []any
			if tt.body != nil {
				args = append(args, tt.body)
			}

			rec := api.Do(tt.method, tt.path, args...)
			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d; body %s", rec.Code, tt.want, rec.Body.String())
			}
		})
	}
}

func TestBudgetHistory(t *testing.T) {
	owner := newUser()
	monthly := foodBudget(owner)
	weekly := spendingStatus(owner.ID, domain.BudgetInput{Period: domain.BudgetPeriodWeekly, Amount: "100.0000", Currency: "USD"}, "0")
	january := domain.BudgetPeriodSpending{
		PeriodStart: time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
		PeriodEnd:   time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC),
		Spent:       "520.0000",
		Remaining:   "-20.0000",
		Over:        true,
	}

	tests := []struct {
		name    string
		budget  domain.BudgetStatus
		periods int
	}{
		{name: "monthly goes back 36 months", budget: monthly, periods: 36},
		{name: "weekly goes back 156 weeks", budget: weekly, periods: 156},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			budgets := &fakeBudgets{statuses: []domain.BudgetStatus{monthly, weekly}, history: []domain.BudgetPeriodSpending{january}}

			rec := newAPI(t, owner, newBudgetHandler(budgets)).Get("/api/budgets/" + tt.budget.ID.String() + "/history")
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d; body %s", rec.Code, rec.Body.String())
			}

			got := decode[handler.BudgetHistory](t, rec)
			want := []handler.BudgetPeriodSpending{{PeriodStart: "2026-01-01", PeriodEnd: "2026-02-01", Spent: "520.0000", Remaining: "-20.0000", Over: true}}

			if !reflect.DeepEqual(got.Periods, want) {
				t.Errorf("periods = %+v, want %+v", got.Periods, want)
			}

			if budgets.periods != tt.periods {
				t.Errorf("periods asked = %d, want %d", budgets.periods, tt.periods)
			}
		})
	}

	t.Run("another user", func(t *testing.T) {
		budgets := &fakeBudgets{statuses: []domain.BudgetStatus{monthly}}

		if rec := newAPI(t, newUser(), newBudgetHandler(budgets)).Get("/api/budgets/" + monthly.ID.String() + "/history"); rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", rec.Code)
		}
	})
}
