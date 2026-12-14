package domain

import (
	"errors"
	"time"
	"uuid"
)

var ErrInvalidBudget = errors.New("invalid budget")

type BudgetPeriod string

const (
	BudgetPeriodMonthly BudgetPeriod = "monthly"
	BudgetPeriodWeekly  BudgetPeriod = "weekly"
)

func (p BudgetPeriod) Valid() bool {
	return p == BudgetPeriodMonthly || p == BudgetPeriodWeekly
}

type SpendingCategory string

const (
	SpendingCategoryBankFees               SpendingCategory = "BANK_FEES"
	SpendingCategoryEntertainment          SpendingCategory = "ENTERTAINMENT"
	SpendingCategoryFoodAndDrink           SpendingCategory = "FOOD_AND_DRINK"
	SpendingCategoryGeneralMerchandise     SpendingCategory = "GENERAL_MERCHANDISE"
	SpendingCategoryGeneralServices        SpendingCategory = "GENERAL_SERVICES"
	SpendingCategoryGovernmentAndNonProfit SpendingCategory = "GOVERNMENT_AND_NON_PROFIT"
	SpendingCategoryHomeImprovement        SpendingCategory = "HOME_IMPROVEMENT"
	SpendingCategoryMedical                SpendingCategory = "MEDICAL"
	SpendingCategoryPersonalCare           SpendingCategory = "PERSONAL_CARE"
	SpendingCategoryRentAndUtilities       SpendingCategory = "RENT_AND_UTILITIES"
	SpendingCategoryTransportation         SpendingCategory = "TRANSPORTATION"
	SpendingCategoryTravel                 SpendingCategory = "TRAVEL"
	SpendingCategoryOther                  SpendingCategory = "OTHER"
)

func (c SpendingCategory) Valid() bool {
	switch c {
	case SpendingCategoryBankFees,
		SpendingCategoryEntertainment,
		SpendingCategoryFoodAndDrink,
		SpendingCategoryGeneralMerchandise,
		SpendingCategoryGeneralServices,
		SpendingCategoryGovernmentAndNonProfit,
		SpendingCategoryHomeImprovement,
		SpendingCategoryMedical,
		SpendingCategoryPersonalCare,
		SpendingCategoryRentAndUtilities,
		SpendingCategoryTransportation,
		SpendingCategoryTravel,
		SpendingCategoryOther:
		return true
	}

	return false
}

type BudgetInput struct {
	Category         *SpendingCategory
	CustomCategoryID *uuid.UUID
	Period           BudgetPeriod
	Amount           string
	Currency         string
}

type Budget struct {
	ID                 uuid.UUID         `db:"id"`
	UserID             uuid.UUID         `db:"user_id"`
	Category           *SpendingCategory `db:"category"`
	CustomCategoryID   *uuid.UUID        `db:"custom_category_id"`
	CustomCategoryName *string           `db:"custom_category_name"`
	Period             BudgetPeriod      `db:"period"`
	Amount             string            `db:"amount"`
	Currency           string            `db:"currency"`
	CreatedAt          time.Time         `db:"created_at"`
	UpdatedAt          time.Time         `db:"updated_at"`
}

type BudgetStatus struct {
	Budget

	PeriodStart time.Time `db:"period_start"`
	PeriodEnd   time.Time `db:"period_end"`
	Spent       string    `db:"spent"`
	Remaining   string    `db:"remaining"`
	Over        bool      `db:"over_budget"`
}

type BudgetPeriodSpending struct {
	PeriodStart time.Time `db:"period_start"`
	PeriodEnd   time.Time `db:"period_end"`
	Spent       string    `db:"spent"`
	Remaining   string    `db:"remaining"`
	Over        bool      `db:"over_budget"`
}

type BudgetAlert struct {
	BudgetID    uuid.UUID `db:"budget_id"`
	PeriodStart time.Time `db:"period_start"`
	CreatedAt   time.Time `db:"created_at"`
}
