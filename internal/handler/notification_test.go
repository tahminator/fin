package handler_test

import (
	"context"
	"maps"
	"net/http"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/handler"
	"github.com/tahminator/fin/internal/service"
)

func TestNotificationsCarryExactlyTheirKindsObject(t *testing.T) {
	owner := newUser()
	since := time.Date(2026, time.March, 14, 9, 0, 0, 0, time.UTC)

	connection := ownedConnection(t, owner, domain.ConnectionStatusNeedsReauth)
	connection.StatusChangedAt = since.Add(-time.Hour)

	overall := spendingStatus(owner.ID, domain.BudgetInput{Period: domain.BudgetPeriodWeekly, Amount: "100.0000", Currency: "USD"}, "120.0000")
	overall.Over = true

	connections := &fakeConnections{
		listByUserAndStatus: func(_ context.Context, userID uuid.UUID, status domain.ConnectionStatus, _, _ int) ([]domain.Connection, int, error) {
			if userID != owner.ID || status != domain.ConnectionStatusNeedsReauth {
				return nil, 0, nil
			}

			return []domain.Connection{connection}, 1, nil
		},
	}
	budgets := &fakeBudgets{statuses: []domain.BudgetStatus{overall}}
	alerts := &fakeBudgetAlerts{current: []domain.BudgetAlert{{BudgetID: overall.ID, PeriodStart: overall.PeriodStart, CreatedAt: since}}}

	api := newAPI(t, owner, handler.NewNotificationHandler(service.NewNotificationService(connections, budgets, alerts)))

	rec := api.Get("/api/notifications")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body %s", rec.Code, rec.Body.String())
	}

	page := decode[handler.Page[map[string]any]](t, rec)
	if page.Total != 2 || len(page.Items) != 2 {
		t.Fatalf("page = %+v, want two notifications", page)
	}

	budget, reauth := page.Items[0], page.Items[1]

	if budget["kind"] != "budget_exceeded" || reauth["kind"] != "reauth_required" {
		t.Fatalf("kinds = (%v, %v), want budget_exceeded newest, then reauth_required", budget["kind"], reauth["kind"])
	}

	if _, ok := budget["reauth"]; ok {
		t.Errorf("budget notification carries reauth: %v", budget)
	}

	if _, ok := reauth["budget"]; ok {
		t.Errorf("reauth notification carries budget: %v", reauth)
	}

	wantBudget := map[string]any{
		"budgetId":           overall.ID.String(),
		"category":           nil,
		"customCategoryName": nil,
		"period":             "weekly",
		"amount":             "100.0000",
		"spent":              "120.0000",
		"currency":           "USD",
	}

	if got, ok := budget["budget"].(map[string]any); !ok || !maps.Equal(got, wantBudget) {
		t.Errorf("budget = %v, want %v", budget["budget"], wantBudget)
	}

	wantReauth := map[string]any{"connectionId": connection.ID.String(), "institutionName": "First Platypus Bank"}

	if got, ok := reauth["reauth"].(map[string]any); !ok || !maps.Equal(got, wantReauth) {
		t.Errorf("reauth = %v, want %v", reauth["reauth"], wantReauth)
	}
}
