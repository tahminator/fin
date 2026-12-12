package handler_test

import (
	"net/http"
	"reflect"
	"testing"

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
