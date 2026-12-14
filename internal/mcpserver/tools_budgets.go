package mcpserver

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
)

const maxListedBudgets = 50

var budgetCategories = []string{
	"BANK_FEES", "ENTERTAINMENT", "FOOD_AND_DRINK", "GENERAL_MERCHANDISE", "GENERAL_SERVICES", "GOVERNMENT_AND_NON_PROFIT",
	"HOME_IMPROVEMENT", "MEDICAL", "PERSONAL_CARE", "RENT_AND_UTILITIES", "TRANSPORTATION", "TRAVEL", "OTHER",
}

type BudgetOutput struct {
	ID          string  `json:"id"`
	Category    *string `json:"category" jsonschema:"Spending category, or null for a budget on all spending; for a custom category, its parent"`
	Custom      *string `json:"custom_category,omitempty" jsonschema:"Name of the person's own category this budget limits, when it is one"`
	Period      string  `json:"period" jsonschema:"monthly or weekly"`
	Amount      string  `json:"amount" jsonschema:"Limit per period, positive"`
	Currency    string  `json:"currency"`
	PeriodStart string  `json:"period_start" jsonschema:"First day of the current period"`
	PeriodEnd   string  `json:"period_end" jsonschema:"First day after the current period"`
	Spent       string  `json:"spent" jsonschema:"Net spending in the current period, never negative"`
	Remaining   string  `json:"remaining" jsonschema:"Amount minus spent; negative when over budget"`
	Over        bool    `json:"over"`
}

func newBudgetOutput(status domain.BudgetStatus) BudgetOutput {
	output := BudgetOutput{
		ID:          status.ID.String(),
		Period:      string(status.Period),
		Amount:      status.Amount,
		Currency:    status.Currency,
		PeriodStart: status.PeriodStart.Format(dateLayout),
		PeriodEnd:   status.PeriodEnd.Format(dateLayout),
		Spent:       status.Spent,
		Remaining:   status.Remaining,
		Over:        status.Over,
		Custom:      status.CustomCategoryName,
	}

	if status.Category != nil {
		category := string(*status.Category)
		output.Category = &category
	}

	return output
}

type ListBudgetsInput struct{}

type ListBudgetsOutput struct {
	Budgets []BudgetOutput `json:"budgets" jsonschema:"Every budget with its spending in the current period"`
}

func (t *toolset) listBudgets(ctx context.Context, _ ListBudgetsInput) (ListBudgetsOutput, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	statuses, _, err := t.deps.Budgets.List(ctx, t.userID(), maxListedBudgets, 0)
	if err != nil {
		return ListBudgetsOutput{}, err
	}

	output := ListBudgetsOutput{Budgets: make([]BudgetOutput, 0, len(statuses))}

	for _, status := range statuses {
		output.Budgets = append(output.Budgets, newBudgetOutput(status))
	}

	return output, nil
}

type CreateBudgetInput struct {
	Category string `json:"category,omitempty" jsonschema:"Spending category to limit. Leave it out for a budget on all spending."`
	Period   string `json:"period" jsonschema:"monthly or weekly"`
	Amount   string `json:"amount" jsonschema:"Positive decimal limit per period, such as 400 or 250.50"`
	Currency string `json:"currency" jsonschema:"ISO 4217 code of the transactions to count, such as USD"`
}

func (t *toolset) createBudget(ctx context.Context, input CreateBudgetInput) (BudgetOutput, error) {
	budget, err := budgetInput(input.Category, input.Period, input.Amount, input.Currency)
	if err != nil {
		return BudgetOutput{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	status, err := t.deps.Budgets.Create(ctx, t.userID(), budget)
	if err != nil {
		return BudgetOutput{}, err
	}

	return newBudgetOutput(status), nil
}

type UpdateBudgetInput struct {
	BudgetID string `json:"budget_id" jsonschema:"ID returned by list_budgets or create_budget"`
	Period   string `json:"period,omitempty" jsonschema:"New period, monthly or weekly. Leave it out to keep the current one."`
	Amount   string `json:"amount,omitempty" jsonschema:"New positive decimal limit per period. Leave it out to keep the current one."`
	Currency string `json:"currency,omitempty" jsonschema:"New ISO 4217 currency code. Leave it out to keep the current one."`
}

func (t *toolset) updateBudget(ctx context.Context, input UpdateBudgetInput) (BudgetOutput, error) {
	id, err := uuid.Parse(input.BudgetID)
	if err != nil {
		return BudgetOutput{}, invalidParams("budget_id must be an ID returned by list_budgets")
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	statuses, _, err := t.deps.Budgets.List(ctx, t.userID(), maxListedBudgets, 0)
	if err != nil {
		return BudgetOutput{}, err
	}

	index := slices.IndexFunc(statuses, func(status domain.BudgetStatus) bool { return status.ID == id })
	if index < 0 {
		return BudgetOutput{}, domain.ErrNotFound
	}

	current := statuses[index]

	category := ""
	if current.Category != nil {
		category = string(*current.Category)
	}

	budget, err := budgetInput(category, cmp.Or(input.Period, string(current.Period)), cmp.Or(input.Amount, current.Amount), cmp.Or(input.Currency, current.Currency))
	if err != nil {
		return BudgetOutput{}, err
	}

	budget.CustomCategoryID = current.CustomCategoryID

	status, err := t.deps.Budgets.Update(ctx, t.userID(), id, budget)
	if err != nil {
		return BudgetOutput{}, err
	}

	return newBudgetOutput(status), nil
}

func budgetInput(category, period, amount, currency string) (domain.BudgetInput, error) {
	input := domain.BudgetInput{Period: domain.BudgetPeriod(period), Amount: amount, Currency: strings.ToUpper(currency)}

	if category != "" {
		if !slices.Contains(budgetCategories, category) {
			return domain.BudgetInput{}, invalidParams("category must be one of %s, or left out for all spending", strings.Join(budgetCategories, ", "))
		}

		spending := domain.SpendingCategory(category)
		input.Category = &spending
	}

	if !input.Period.Valid() {
		return domain.BudgetInput{}, invalidParams("period must be monthly or weekly")
	}

	if len(input.Currency) != 3 || strings.Trim(input.Currency, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
		return domain.BudgetInput{}, invalidParams("currency must be a 3-letter ISO 4217 code such as USD")
	}

	return input, nil
}
