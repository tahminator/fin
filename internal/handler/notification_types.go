package handler

import (
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
)

type Notification struct {
	Kind   domain.NotificationKind `json:"kind" enum:"reauth_required,budget_exceeded"`
	Since  time.Time               `json:"since"`
	Reauth *ReauthNotification     `json:"reauth,omitempty" doc:"Set when kind is reauth_required"`
	Budget *BudgetNotification     `json:"budget,omitempty" doc:"Set when kind is budget_exceeded"`
}

type ReauthNotification struct {
	ConnectionID    uuid.UUID `json:"connectionId"`
	InstitutionName string    `json:"institutionName"`
}

type BudgetNotification struct {
	BudgetID           uuid.UUID                `json:"budgetId"`
	Category           *domain.SpendingCategory `json:"category" enum:"BANK_FEES,ENTERTAINMENT,FOOD_AND_DRINK,GENERAL_MERCHANDISE,GENERAL_SERVICES,GOVERNMENT_AND_NON_PROFIT,HOME_IMPROVEMENT,MEDICAL,PERSONAL_CARE,RENT_AND_UTILITIES,TRANSPORTATION,TRAVEL,OTHER" doc:"Plaid primary category, or null for all spending"`
	CustomCategoryName *string                  `json:"customCategoryName" doc:"Name of the custom category this budget limits, or null"`
	Period             domain.BudgetPeriod      `json:"period" enum:"monthly,weekly"`
	Amount             string                   `json:"amount"`
	Spent              string                   `json:"spent"`
	Currency           string                   `json:"currency"`
}

func newNotification(notification domain.Notification) Notification {
	mapped := Notification{Kind: notification.Kind, Since: notification.Since}

	switch notification.Kind {
	case domain.NotificationKindReauthRequired:
		mapped.Reauth = newReauthNotification(notification.Reauth)
	case domain.NotificationKindBudgetExceeded:
		mapped.Budget = newBudgetNotification(notification.Budget)
	}

	return mapped
}

func newReauthNotification(reauth *domain.ReauthNotification) *ReauthNotification {
	if reauth == nil {
		return nil
	}

	return &ReauthNotification{
		ConnectionID:    reauth.ConnectionID,
		InstitutionName: reauth.InstitutionName,
	}
}

func newBudgetNotification(status *domain.BudgetStatus) *BudgetNotification {
	if status == nil {
		return nil
	}

	return &BudgetNotification{
		BudgetID:           status.ID,
		Category:           status.Category,
		CustomCategoryName: status.CustomCategoryName,
		Period:             status.Period,
		Amount:             status.Amount,
		Spent:              status.Spent,
		Currency:           status.Currency,
	}
}

type ListNotificationsInput struct {
	PageParams
}
