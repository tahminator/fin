package mcpserver

import (
	"context"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
)

type BudgetReader interface {
	ListWithSpending(ctx context.Context, userID uuid.UUID) ([]domain.BudgetStatus, error)
}

type ListBudgetsInput struct{}

type BudgetOutput struct {
	ID          string  `json:"id"`
	Category    *string `json:"category" jsonschema:"Plaid primary category the budget limits, or null for all spending"`
	Period      string  `json:"period" jsonschema:"weekly (Monday to Sunday) or monthly (calendar month)"`
	Amount      string  `json:"amount" jsonschema:"Decimal string; the spending limit per period"`
	Currency    string  `json:"currency"`
	PeriodStart string  `json:"period_start" jsonschema:"First day of the current period (YYYY-MM-DD)"`
	PeriodEnd   string  `json:"period_end" jsonschema:"Last day of the current period (YYYY-MM-DD)"`
	Spent       string  `json:"spent" jsonschema:"Decimal string; net spending so far this period, as a positive amount"`
	Remaining   string  `json:"remaining" jsonschema:"Decimal string; amount minus spent, negative when over budget"`
	Over        bool    `json:"over" jsonschema:"True when spending this period is above the amount"`
}

type ListBudgetsOutput struct {
	Budgets []BudgetOutput `json:"budgets"`
}

func (t *toolset) listBudgets(ctx context.Context, _ ListBudgetsInput) (ListBudgetsOutput, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	budgets, err := t.deps.Budgets.ListWithSpending(ctx, t.userID())
	if err != nil {
		return ListBudgetsOutput{}, err
	}

	output := ListBudgetsOutput{Budgets: make([]BudgetOutput, 0, len(budgets))}

	for _, budget := range budgets {
		var category *string

		if budget.Category != nil {
			value := string(*budget.Category)
			category = &value
		}

		output.Budgets = append(output.Budgets, BudgetOutput{
			ID:          budget.ID.String(),
			Category:    category,
			Period:      string(budget.Period),
			Amount:      budget.Amount,
			Currency:    budget.Currency,
			PeriodStart: formatDate(budget.PeriodStart),
			PeriodEnd:   formatDate(budget.PeriodEnd.AddDate(0, 0, -1)),
			Spent:       budget.Spent,
			Remaining:   budget.Remaining,
			Over:        budget.Over,
		})
	}

	return output, nil
}
