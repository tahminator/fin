package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/fin/internal/service"
)

type BudgetHandler struct {
	budgets *service.BudgetService
}

func NewBudgetHandler(budgets *service.BudgetService) *BudgetHandler {
	return &BudgetHandler{budgets: budgets}
}

func (h *BudgetHandler) Register(api huma.API) {
	tags := []string{"budgets"}

	huma.Register(api, huma.Operation{
		OperationID: "list-budgets",
		Method:      http.MethodGet,
		Path:        "/budgets",
		Summary:     "Budgets with spending in the current period, overall first",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID: "list-budget-transactions",
		Method:      http.MethodGet,
		Path:        "/budgets/{budgetId}/transactions",
		Summary:     "Transactions counted toward a budget in its current period, newest first",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.transactions)

	huma.Register(api, huma.Operation{
		OperationID: "get-budget-history",
		Method:      http.MethodGet,
		Path:        "/budgets/{budgetId}/history",
		Summary:     "Spending per period, up to 52 weeks or 36 months back, measured against the budget's current amount",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.history)

	huma.Register(api, huma.Operation{
		OperationID:   "create-budget",
		Method:        http.MethodPost,
		Path:          "/budgets",
		Summary:       "Create a monthly or weekly budget",
		Tags:          tags,
		Security:      cookieAuth,
		DefaultStatus: http.StatusCreated,
	}, h.create)

	huma.Register(api, huma.Operation{
		OperationID: "update-budget",
		Method:      http.MethodPut,
		Path:        "/budgets/{budgetId}",
		Summary:     "Change a budget",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.update)

	huma.Register(api, huma.Operation{
		OperationID:   "delete-budget",
		Method:        http.MethodDelete,
		Path:          "/budgets/{budgetId}",
		Summary:       "Delete a budget",
		Tags:          tags,
		Security:      cookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.remove)
}

func (h *BudgetHandler) list(ctx context.Context, input *ListBudgetsInput) (*PageOutput[Budget], error) {
	budgets, total, err := h.budgets.List(ctx, UserFrom(ctx).ID, input.Limit(), input.Offset())
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &PageOutput[Budget]{Body: NewPage(mapItems(budgets, newBudget), input.PageParams, total)}, nil
}

func (h *BudgetHandler) transactions(ctx context.Context, input *ListBudgetTransactionsInput) (*PageOutput[Transaction], error) {
	id, err := parseID(input.BudgetID)
	if err != nil {
		return nil, err
	}

	var day *time.Time

	if input.Period != "" {
		parsed, err := time.Parse(dateLayout, input.Period)
		if err != nil {
			return nil, huma.Error422UnprocessableEntity("period must be a date")
		}

		day = &parsed
	}

	transactions, total, err := h.budgets.Transactions(ctx, UserFrom(ctx).ID, id, day, input.Limit(), input.Offset())
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &PageOutput[Transaction]{Body: NewPage(mapItems(transactions, newTransaction), input.PageParams, total)}, nil
}

func (h *BudgetHandler) history(ctx context.Context, input *BudgetPathInput) (*BudgetHistoryOutput, error) {
	id, err := parseID(input.BudgetID)
	if err != nil {
		return nil, err
	}

	history, err := h.budgets.History(ctx, UserFrom(ctx).ID, id)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &BudgetHistoryOutput{Body: BudgetHistory{Periods: mapItems(history, newBudgetPeriodSpending)}}, nil
}

func (h *BudgetHandler) create(ctx context.Context, input *CreateBudgetInput) (*BudgetOutput, error) {
	budget, err := h.budgets.Create(ctx, UserFrom(ctx).ID, input.Body.input())
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &BudgetOutput{Body: newBudget(budget)}, nil
}

func (h *BudgetHandler) update(ctx context.Context, input *UpdateBudgetInput) (*BudgetOutput, error) {
	id, err := parseID(input.BudgetID)
	if err != nil {
		return nil, err
	}

	budget, err := h.budgets.Update(ctx, UserFrom(ctx).ID, id, input.Body.input())
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &BudgetOutput{Body: newBudget(budget)}, nil
}

func (h *BudgetHandler) remove(ctx context.Context, input *BudgetPathInput) (*struct{}, error) {
	id, err := parseID(input.BudgetID)
	if err != nil {
		return nil, err
	}

	if err := h.budgets.Delete(ctx, UserFrom(ctx).ID, id); err != nil {
		return nil, problem(ctx, err)
	}

	return nil, nil
}
