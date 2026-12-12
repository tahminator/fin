package mcpserver

import (
	"cmp"
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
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
		output.Budgets = append(output.Budgets, newBudgetOutput(budget))
	}

	return output, nil
}

const allSpending = "ALL_SPENDING"

var currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

var budgetCategories = []domain.SpendingCategory{
	domain.SpendingCategoryBankFees,
	domain.SpendingCategoryEntertainment,
	domain.SpendingCategoryFoodAndDrink,
	domain.SpendingCategoryGeneralMerchandise,
	domain.SpendingCategoryGeneralServices,
	domain.SpendingCategoryGovernmentAndNonProfit,
	domain.SpendingCategoryHomeImprovement,
	domain.SpendingCategoryMedical,
	domain.SpendingCategoryPersonalCare,
	domain.SpendingCategoryRentAndUtilities,
	domain.SpendingCategoryTransportation,
	domain.SpendingCategoryTravel,
	domain.SpendingCategoryOther,
}

func budgetCategoryNames() []string {
	names := []string{allSpending}

	for _, category := range budgetCategories {
		names = append(names, string(category))
	}

	return names
}

type BudgetWriter interface {
	Create(ctx context.Context, userID uuid.UUID, input domain.BudgetInput) (domain.BudgetStatus, error)
	Update(ctx context.Context, userID, id uuid.UUID, input domain.BudgetInput) (domain.BudgetStatus, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
}

type CreateBudgetInput struct {
	Category string `json:"category,omitempty" jsonschema:"Plaid primary category to limit, or ALL_SPENDING (the default) for all spending."`
	Period   string `json:"period" jsonschema:"weekly (Monday to Sunday) or monthly (calendar month)."`
	Amount   string `json:"amount" jsonschema:"Spending limit per period, as a positive decimal such as 400 or 49.99."`
	Currency string `json:"currency" jsonschema:"ISO 4217 code such as USD. Only transactions in this currency count."`
}

type UpdateBudgetInput struct {
	BudgetID string `json:"budget_id" jsonschema:"A budget ID from list_budgets."`
	Category string `json:"category,omitempty" jsonschema:"New category, or ALL_SPENDING. Omit to keep it."`
	Period   string `json:"period,omitempty" jsonschema:"New period. Omit to keep it."`
	Amount   string `json:"amount,omitempty" jsonschema:"New limit per period. Omit to keep it."`
	Currency string `json:"currency,omitempty" jsonschema:"New currency. Omit to keep it."`
}

type DeleteBudgetInput struct {
	BudgetID string `json:"budget_id" jsonschema:"A budget ID from list_budgets."`
}

type DeleteBudgetOutput struct {
	Deleted string `json:"deleted" jsonschema:"ID of the deleted budget"`
}

func newBudgetOutput(budget domain.BudgetStatus) BudgetOutput {
	var category *string

	if budget.Category != nil {
		value := string(*budget.Category)
		category = &value
	}

	return BudgetOutput{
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
	}
}

func (t *toolset) createBudget(ctx context.Context, input CreateBudgetInput) (BudgetOutput, error) {
	category := input.Category
	if category == "" {
		category = allSpending
	}

	budget, err := newBudgetInput(category, input.Period, input.Amount, input.Currency)
	if err != nil {
		return BudgetOutput{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	status, err := t.deps.BudgetWriter.Create(ctx, t.userID(), budget)
	if err != nil {
		return BudgetOutput{}, budgetError(err)
	}

	return newBudgetOutput(status), nil
}

func (t *toolset) updateBudget(ctx context.Context, input UpdateBudgetInput) (BudgetOutput, error) {
	id, err := parseOptionalID("budget_id", input.BudgetID)
	if err != nil || id == nil {
		return BudgetOutput{}, invalidParams("budget_id must be an ID from list_budgets")
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	budgets, err := t.deps.Budgets.ListWithSpending(ctx, t.userID())
	if err != nil {
		return BudgetOutput{}, err
	}

	index := slices.IndexFunc(budgets, func(budget domain.BudgetStatus) bool {
		return budget.ID == *id
	})
	if index < 0 {
		return BudgetOutput{}, domain.ErrNotFound
	}

	current := budgets[index]
	category := allSpending

	if current.Category != nil {
		category = string(*current.Category)
	}

	budget, err := newBudgetInput(
		cmp.Or(input.Category, category),
		cmp.Or(input.Period, string(current.Period)),
		cmp.Or(input.Amount, current.Amount),
		cmp.Or(input.Currency, current.Currency),
	)
	if err != nil {
		return BudgetOutput{}, err
	}

	status, err := t.deps.BudgetWriter.Update(ctx, t.userID(), *id, budget)
	if err != nil {
		return BudgetOutput{}, budgetError(err)
	}

	return newBudgetOutput(status), nil
}

func (t *toolset) deleteBudget(ctx context.Context, input DeleteBudgetInput) (DeleteBudgetOutput, error) {
	id, err := parseOptionalID("budget_id", input.BudgetID)
	if err != nil || id == nil {
		return DeleteBudgetOutput{}, invalidParams("budget_id must be an ID from list_budgets")
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	if err := t.deps.BudgetWriter.Delete(ctx, t.userID(), *id); err != nil {
		return DeleteBudgetOutput{}, err
	}

	return DeleteBudgetOutput{Deleted: id.String()}, nil
}

func newBudgetInput(category, period, amount, currency string) (domain.BudgetInput, error) {
	input := domain.BudgetInput{
		Period:   domain.BudgetPeriod(period),
		Amount:   amount,
		Currency: currency,
	}

	if category != allSpending {
		spending := domain.SpendingCategory(category)
		if !spending.Valid() {
			return domain.BudgetInput{}, invalidParams("category must be ALL_SPENDING or one of %s", strings.Join(budgetCategoryNames()[1:], ", "))
		}

		input.Category = &spending
	}

	if !input.Period.Valid() {
		return domain.BudgetInput{}, invalidParams("period must be weekly or monthly")
	}

	if !decimalPattern.MatchString(amount) || !strings.ContainsAny(amount, "123456789") {
		return domain.BudgetInput{}, invalidParams("amount must be a positive decimal such as 400 or 49.99")
	}

	if !currencyPattern.MatchString(currency) {
		return domain.BudgetInput{}, invalidParams("currency must be a three-letter code such as USD")
	}

	return input, nil
}

func budgetError(err error) error {
	if errors.Is(err, domain.ErrInvalidBudget) || errors.Is(err, domain.ErrConflict) {
		return invalidParams("%s", err.Error())
	}

	return err
}
