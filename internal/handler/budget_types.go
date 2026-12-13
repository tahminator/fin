package handler

import (
	"uuid"

	"github.com/tahminator/fin/internal/domain"
)

type Budget struct {
	ID          uuid.UUID                `json:"id"`
	Category    *domain.SpendingCategory `json:"category" enum:"BANK_FEES,ENTERTAINMENT,FOOD_AND_DRINK,GENERAL_MERCHANDISE,GENERAL_SERVICES,GOVERNMENT_AND_NON_PROFIT,HOME_IMPROVEMENT,MEDICAL,PERSONAL_CARE,RENT_AND_UTILITIES,TRANSPORTATION,TRAVEL,OTHER" doc:"Plaid primary category, or null for all spending"`
	Period      domain.BudgetPeriod      `json:"period" enum:"monthly,weekly"`
	Amount      string                   `json:"amount" doc:"Decimal amount per period"`
	Currency    string                   `json:"currency"`
	PeriodStart string                   `json:"periodStart" format:"date" doc:"First day of the current period"`
	PeriodEnd   string                   `json:"periodEnd" format:"date" doc:"First day after the current period"`
	Spent       string                   `json:"spent" doc:"Net spending in the current period, never negative"`
	Remaining   string                   `json:"remaining" doc:"Amount minus spent; negative when over budget"`
	Over        bool                     `json:"over"`
}

func newBudget(status domain.BudgetStatus) Budget {
	return Budget{
		ID:          status.ID,
		Category:    status.Category,
		Period:      status.Period,
		Amount:      status.Amount,
		Currency:    status.Currency,
		PeriodStart: status.PeriodStart.Format(dateLayout),
		PeriodEnd:   status.PeriodEnd.Format(dateLayout),
		Spent:       status.Spent,
		Remaining:   status.Remaining,
		Over:        status.Over,
	}
}

type BudgetBody struct {
	Category *domain.SpendingCategory `json:"category" enum:"BANK_FEES,ENTERTAINMENT,FOOD_AND_DRINK,GENERAL_MERCHANDISE,GENERAL_SERVICES,GOVERNMENT_AND_NON_PROFIT,HOME_IMPROVEMENT,MEDICAL,PERSONAL_CARE,RENT_AND_UTILITIES,TRANSPORTATION,TRAVEL,OTHER" doc:"Plaid primary category, or null for all spending"`
	Period   domain.BudgetPeriod      `json:"period" enum:"monthly,weekly"`
	Amount   string                   `json:"amount" pattern:"^\\d{1,15}(\\.\\d{1,4})?$" doc:"Positive decimal amount per period"`
	Currency string                   `json:"currency" pattern:"^[A-Z]{3}$" doc:"ISO 4217 currency code"`
}

func (b BudgetBody) input() domain.BudgetInput {
	return domain.BudgetInput{
		Category: b.Category,
		Period:   b.Period,
		Amount:   b.Amount,
		Currency: b.Currency,
	}
}

type ListBudgetsInput struct {
	PageParams
}

type BudgetPathInput struct {
	BudgetID string `path:"budgetId" format:"uuid"`
}

type ListBudgetTransactionsInput struct {
	BudgetPathInput
	PageParams
}

type CreateBudgetInput struct {
	Body BudgetBody
}

type UpdateBudgetInput struct {
	BudgetPathInput
	Body BudgetBody
}

type BudgetOutput struct {
	Body Budget
}
