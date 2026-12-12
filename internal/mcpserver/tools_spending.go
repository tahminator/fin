package mcpserver

import (
	"context"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
)

const defaultSpendingDays = 30

type CategorySpendingReader interface {
	SpendingByCategory(ctx context.Context, userID uuid.UUID, days int, excludeAccountIDs []uuid.UUID, excludeAccountTypes []domain.AccountType) ([]domain.CategorySpending, error)
}

type SpendingByCategoryInput struct {
	Days              int      `json:"days,omitempty" jsonschema:"Number of days ending today, 1 to 365. Default 30, as on the fin app's Home screen."`
	ExcludeAccountIDs []string `json:"exclude_account_ids,omitempty" jsonschema:"Leave these accounts out."`
}

type CategorySpendingOutput struct {
	Category string `json:"category" jsonschema:"Plaid primary category, or UNCATEGORIZED. Pass it to search_transactions' categories filter to list the transactions."`
	Spent    string `json:"spent" jsonschema:"Decimal string; net spending, as a positive amount"`
}

type CurrencySpendingOutput struct {
	Currency   string                   `json:"currency"`
	Categories []CategorySpendingOutput `json:"categories" jsonschema:"Largest spending first"`
}

type SpendingByCategoryOutput struct {
	From       string                   `json:"from"`
	To         string                   `json:"to"`
	Currencies []CurrencySpendingOutput `json:"currencies" jsonschema:"One entry per currency; never add them together."`
}

func (t *toolset) spendingByCategory(ctx context.Context, input SpendingByCategoryInput) (SpendingByCategoryOutput, error) {
	days := input.Days
	if days == 0 {
		days = defaultSpendingDays
	}

	if days < 1 || days > 365 {
		return SpendingByCategoryOutput{}, invalidParams("days must be between 1 and 365")
	}

	exclude, err := parseIDs("exclude_account_ids", input.ExcludeAccountIDs)
	if err != nil {
		return SpendingByCategoryOutput{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	rows, err := t.deps.Spending.SpendingByCategory(ctx, t.userID(), days, exclude, []domain.AccountType{domain.AccountTypeInvestment})
	if err != nil {
		return SpendingByCategoryOutput{}, err
	}

	today := t.deps.Now()
	output := SpendingByCategoryOutput{
		From:       formatDate(today.AddDate(0, 0, 1-days)),
		To:         formatDate(today),
		Currencies: []CurrencySpendingOutput{},
	}

	for _, row := range rows {
		if len(output.Currencies) == 0 || output.Currencies[len(output.Currencies)-1].Currency != row.Currency {
			output.Currencies = append(output.Currencies, CurrencySpendingOutput{Currency: row.Currency, Categories: []CategorySpendingOutput{}})
		}

		current := &output.Currencies[len(output.Currencies)-1]
		category := domain.UncategorizedSpending

		if row.Category != nil {
			category = *row.Category
		}

		current.Categories = append(current.Categories, CategorySpendingOutput{Category: category, Spent: row.Spent})
	}

	return output, nil
}
