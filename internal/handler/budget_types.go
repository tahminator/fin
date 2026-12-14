package handler

import (
	"uuid"

	"github.com/tahminator/fin/internal/domain"
)

type Budget struct {
	ID                 uuid.UUID                `json:"id"`
	Category           *domain.SpendingCategory `json:"category" enum:"BANK_FEES,ENTERTAINMENT,FOOD_AND_DRINK,GENERAL_MERCHANDISE,GENERAL_SERVICES,GOVERNMENT_AND_NON_PROFIT,HOME_IMPROVEMENT,MEDICAL,PERSONAL_CARE,RENT_AND_UTILITIES,TRANSPORTATION,TRAVEL,OTHER" doc:"Plaid primary category, or null for all spending; for a custom category, its parent"`
	CustomCategoryID   *uuid.UUID               `json:"customCategoryId" doc:"The custom category this budget limits, or null"`
	CustomCategoryName *string                  `json:"customCategoryName" doc:"Name of the custom category, or null"`
	Period             domain.BudgetPeriod      `json:"period" enum:"monthly,weekly"`
	Amount             string                   `json:"amount" doc:"Decimal amount per period"`
	Currency           string                   `json:"currency"`
	PeriodStart        string                   `json:"periodStart" format:"date" doc:"First day of the current period"`
	PeriodEnd          string                   `json:"periodEnd" format:"date" doc:"First day after the current period"`
	Spent              string                   `json:"spent" doc:"Net spending in the current period, never negative"`
	Remaining          string                   `json:"remaining" doc:"Amount minus spent; negative when over budget"`
	Over               bool                     `json:"over"`
}

func newBudget(status domain.BudgetStatus) Budget {
	return Budget{
		ID:                 status.ID,
		Category:           status.Category,
		CustomCategoryID:   status.CustomCategoryID,
		CustomCategoryName: status.CustomCategoryName,
		Period:             status.Period,
		Amount:             status.Amount,
		Currency:           status.Currency,
		PeriodStart:        status.PeriodStart.Format(dateLayout),
		PeriodEnd:          status.PeriodEnd.Format(dateLayout),
		Spent:              status.Spent,
		Remaining:          status.Remaining,
		Over:               status.Over,
	}
}

type BudgetBody struct {
	Category         *domain.SpendingCategory `json:"category" enum:"BANK_FEES,ENTERTAINMENT,FOOD_AND_DRINK,GENERAL_MERCHANDISE,GENERAL_SERVICES,GOVERNMENT_AND_NON_PROFIT,HOME_IMPROVEMENT,MEDICAL,PERSONAL_CARE,RENT_AND_UTILITIES,TRANSPORTATION,TRAVEL,OTHER" doc:"Plaid primary category, or null for all spending; ignored when customCategoryId is set"`
	CustomCategoryID *uuid.UUID               `json:"customCategoryId,omitempty" required:"false" nullable:"true" doc:"Limit one of your custom categories instead of a Plaid category"`
	Period           domain.BudgetPeriod      `json:"period" enum:"monthly,weekly"`
	Amount           string                   `json:"amount" pattern:"^\\d{1,15}(\\.\\d{1,4})?$" doc:"Positive decimal amount per period"`
	Currency         string                   `json:"currency" pattern:"^[A-Z]{3}$" doc:"ISO 4217 currency code"`
}

func (b BudgetBody) input() domain.BudgetInput {
	return domain.BudgetInput{
		Category:         b.Category,
		CustomCategoryID: b.CustomCategoryID,
		Period:           b.Period,
		Amount:           b.Amount,
		Currency:         b.Currency,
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
	Period string `query:"period" format:"date" doc:"Any day of the period to list; defaults to the current period"`
}

type BudgetPeriodSpending struct {
	PeriodStart string `json:"periodStart" format:"date"`
	PeriodEnd   string `json:"periodEnd" format:"date" doc:"First day after the period"`
	Spent       string `json:"spent" doc:"Net spending in the period, never negative"`
	Remaining   string `json:"remaining" doc:"The budget's current amount minus spent; negative when over"`
	Over        bool   `json:"over"`
}

func newBudgetPeriodSpending(period domain.BudgetPeriodSpending) BudgetPeriodSpending {
	return BudgetPeriodSpending{
		PeriodStart: period.PeriodStart.Format(dateLayout),
		PeriodEnd:   period.PeriodEnd.Format(dateLayout),
		Spent:       period.Spent,
		Remaining:   period.Remaining,
		Over:        period.Over,
	}
}

type BudgetHistory struct {
	Periods []BudgetPeriodSpending `json:"periods" doc:"Oldest first, ending with the current period; starts no earlier than the user's first transaction"`
}

type BudgetHistoryOutput struct {
	Body BudgetHistory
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
