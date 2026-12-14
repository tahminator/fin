package mcpserver_test

import (
	"fmt"
	"slices"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
)

var writeTools = []string{"create_budget", "set_subscription", "set_transaction_category", "update_budget"}

func TestWriteToolsNeedTheWriteScope(t *testing.T) {
	readOnly, _ := newServer(t, []domain.Scope{domain.ScopeRead, domain.ScopeSync}, &fakeData{}, refusingLimiter{})
	withWrite, _ := newServer(t, []domain.Scope{domain.ScopeRead, domain.ScopeWrite}, &fakeData{}, refusingLimiter{})

	readNames, writeNames := toolNames(t, readOnly), toolNames(t, withWrite)

	if !slices.Contains(readNames, "list_budgets") {
		t.Error("list_budgets missing with fin:read")
	}

	for _, name := range writeTools {
		if slices.Contains(readNames, name) {
			t.Errorf("%s listed without fin:write", name)
		}

		if !slices.Contains(writeNames, name) {
			t.Errorf("%s missing with fin:write", name)
		}

		_, body := post(t, readOnly, bearer, "tools/call", map[string]any{"name": name, "arguments": map[string]any{}})
		if _, ok := body["error"]; !ok {
			t.Errorf("%s without fin:write = %v, want a JSON-RPC error", name, body)
		}
	}
}

func TestSetTransactionCategory(t *testing.T) {
	id := uuid.New()
	food := "FOOD_AND_DRINK"
	data := &fakeData{detail: &repository.TransactionDetail{ID: id, Amount: "-12.50", Category: &food, PostedOn: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)}}
	server, grant := newServer(t, []domain.Scope{domain.ScopeRead, domain.ScopeWrite}, data, refusingLimiter{})

	output := callTool(t, server, "set_transaction_category", map[string]any{"transaction_id": id.String(), "category": food})["structuredContent"].(map[string]any)
	if output["category_edited"] != true || output["transaction"].(map[string]any)["category"] != food {
		t.Errorf("output = %v", output)
	}

	reset := callTool(t, server, "set_transaction_category", map[string]any{"transaction_id": id.String(), "category": nil})
	if reset["isError"] == true {
		t.Fatalf("reset = %v", reset)
	}

	if len(data.categories) != 2 || *data.categories[0] != food || data.categories[1] != nil {
		t.Errorf("categories = %v", data.categories)
	}

	for _, args := range []map[string]any{
		{"transaction_id": "nope", "category": food},
		{"transaction_id": id.String(), "category": "PIZZA"},
	} {
		if result := callTool(t, server, "set_transaction_category", args); result["isError"] != true {
			t.Errorf("%v accepted: %v", args, result)
		}
	}

	if len(data.categories) != 2 {
		t.Errorf("invalid input reached the service: %v", data.categories)
	}

	for _, userID := range data.userIDs {
		if userID != grant.User.ID {
			t.Errorf("service called for user %s, want %s", userID, grant.User.ID)
		}
	}
}

func TestCreateBudget(t *testing.T) {
	data := &fakeData{}
	server, _ := newServer(t, []domain.Scope{domain.ScopeRead, domain.ScopeWrite}, data, refusingLimiter{})

	output := callTool(t, server, "create_budget", map[string]any{"category": "TRAVEL", "period": "monthly", "amount": "400", "currency": "usd"})["structuredContent"].(map[string]any)
	if output["category"] != "TRAVEL" || output["period"] != "monthly" || output["amount"] != "400" || output["currency"] != "USD" {
		t.Errorf("output = %v", output)
	}

	overall := callTool(t, server, "create_budget", map[string]any{"period": "weekly", "amount": "150", "currency": "USD"})["structuredContent"].(map[string]any)
	if overall["category"] != nil {
		t.Errorf("overall budget = %v, want null category", overall)
	}

	for _, args := range []map[string]any{
		{"category": "INCOME", "period": "monthly", "amount": "1", "currency": "USD"},
		{"period": "daily", "amount": "1", "currency": "USD"},
		{"period": "monthly", "amount": "1", "currency": "dollars"},
	} {
		if result := callTool(t, server, "create_budget", args); result["isError"] != true {
			t.Errorf("%v accepted: %v", args, result)
		}
	}

	if len(data.budgetInputs) != 2 {
		t.Errorf("budget inputs = %v, want two", data.budgetInputs)
	}

	data.writeErr = fmt.Errorf("%w: you can have at most 50 budgets", domain.ErrConflict)

	result := callTool(t, server, "create_budget", map[string]any{"period": "weekly", "amount": "150", "currency": "USD"})
	if text := result["content"].([]any)[0].(map[string]any)["text"]; text != "you can have at most 50 budgets" {
		t.Errorf("conflict text = %v", text)
	}
}

func TestUpdateBudgetKeepsFieldsLeftOut(t *testing.T) {
	id := uuid.New()
	travel := domain.SpendingCategoryTravel
	data := &fakeData{budgets: []domain.BudgetStatus{{Budget: domain.Budget{ID: id, Category: &travel, Period: domain.BudgetPeriodMonthly, Amount: "400", Currency: "USD"}}}}
	server, _ := newServer(t, []domain.Scope{domain.ScopeRead, domain.ScopeWrite}, data, refusingLimiter{})

	output := callTool(t, server, "update_budget", map[string]any{"budget_id": id.String(), "amount": "500"})["structuredContent"].(map[string]any)
	if output["amount"] != "500" || output["period"] != "monthly" || output["currency"] != "USD" || output["category"] != "TRAVEL" {
		t.Errorf("output = %v", output)
	}

	if result := callTool(t, server, "update_budget", map[string]any{"budget_id": uuid.New().String(), "amount": "500"}); result["isError"] != true {
		t.Errorf("unknown budget updated: %v", result)
	}
}

func TestSetSubscription(t *testing.T) {
	data := &fakeData{}
	server, _ := newServer(t, []domain.Scope{domain.ScopeRead, domain.ScopeWrite}, data, refusingLimiter{})
	id := uuid.New().String()

	on := callTool(t, server, "set_subscription", map[string]any{"transaction_id": id, "subscribed": true})["structuredContent"].(map[string]any)
	off := callTool(t, server, "set_subscription", map[string]any{"transaction_id": id, "subscribed": false})["structuredContent"].(map[string]any)

	if on["subscribed"] != true || off["subscribed"] != false || !slices.Equal(data.subscribed, []bool{true, false}) {
		t.Errorf("on = %v, off = %v, calls = %v", on, off, data.subscribed)
	}

	data.writeErr = fmt.Errorf("%w: only money going out can be a subscription", domain.ErrNotAllowed)

	result := callTool(t, server, "set_subscription", map[string]any{"transaction_id": id, "subscribed": true})
	if text := result["content"].([]any)[0].(map[string]any)["text"]; result["isError"] != true || text != "only money going out can be a subscription" {
		t.Errorf("not allowed = %v", result)
	}
}
