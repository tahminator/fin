package handler

import (
	"uuid"

	"github.com/tahminator/fin/internal/domain"
)

type Subscription struct {
	ID            uuid.UUID                 `json:"id"`
	Name          string                    `json:"name"`
	AccountID     uuid.UUID                 `json:"accountId"`
	Frequency     domain.RecurringFrequency `json:"frequency" enum:"WEEKLY,BIWEEKLY,SEMI_MONTHLY,MONTHLY,ANNUALLY,UNKNOWN"`
	Amount        string                    `json:"amount" doc:"Decimal string; the last charge, negative"`
	MonthlyAmount string                    `json:"monthlyAmount" doc:"Decimal string; the last charge per month, positive"`
	Currency      string                    `json:"currency"`
	FirstOn       string                    `json:"firstOn" format:"date"`
	LastOn        string                    `json:"lastOn" format:"date"`
	NextOn        *string                   `json:"nextOn" format:"date" doc:"Predicted next charge, when known"`
	Active        bool                      `json:"active" doc:"False once the charges have stopped"`
	Origin        domain.RecurringOrigin    `json:"origin" enum:"provider,user" doc:"provider when the bank found it, user when added in fin"`
	Category      *string                   `json:"category" doc:"Plaid primary category"`
}

func newSubscription(stream domain.RecurringStream) Subscription {
	mapped := Subscription{
		ID:            stream.ID,
		Name:          stream.Name,
		AccountID:     stream.AccountID,
		Frequency:     stream.Frequency,
		Amount:        stream.LastAmount,
		MonthlyAmount: stream.MonthlyAmount,
		Currency:      stream.Currency,
		FirstOn:       stream.FirstOn.Format(dateLayout),
		LastOn:        stream.LastOn.Format(dateLayout),
		Active:        stream.Active,
		Origin:        stream.Origin,
		Category:      stream.Category,
	}

	if stream.NextOn != nil {
		nextOn := stream.NextOn.Format(dateLayout)
		mapped.NextOn = &nextOn
	}

	return mapped
}

type CurrencySubscriptions struct {
	Currency     string         `json:"currency"`
	MonthlyTotal string         `json:"monthlyTotal" doc:"Decimal string; the monthly amounts of active subscriptions added up"`
	Active       []Subscription `json:"active" nullable:"false" doc:"Largest monthly amount first"`
	Stopped      []Subscription `json:"stopped" nullable:"false" doc:"Most recent last charge first"`
}

type Subscriptions struct {
	Currencies []CurrencySubscriptions `json:"currencies" nullable:"false"`
}

func newSubscriptions(streams []domain.RecurringStream, totals []domain.CurrencyMonthlyTotal) Subscriptions {
	currencies := []CurrencySubscriptions{}

	for _, stream := range streams {
		if len(currencies) == 0 || currencies[len(currencies)-1].Currency != stream.Currency {
			currencies = append(currencies, CurrencySubscriptions{Currency: stream.Currency, MonthlyTotal: "0", Active: []Subscription{}, Stopped: []Subscription{}})
		}

		current := &currencies[len(currencies)-1]

		if stream.Active {
			current.Active = append(current.Active, newSubscription(stream))
		} else {
			current.Stopped = append(current.Stopped, newSubscription(stream))
		}
	}

	for _, total := range totals {
		for i := range currencies {
			if currencies[i].Currency == total.Currency {
				currencies[i].MonthlyTotal = total.MonthlyTotal
			}
		}
	}

	return Subscriptions{Currencies: currencies}
}

type ListSubscriptionsInput struct {
	ExcludeAccountID   []string             `query:"excludeAccountId,explode" format:"uuid" doc:"Account IDs to exclude"`
	ExcludeAccountType []domain.AccountType `query:"excludeAccountType,explode" enum:"depository,credit,loan,investment,other" doc:"Account types to exclude"`
}

type SubscriptionsOutput struct {
	Body Subscriptions
}

type SubscriptionPathInput struct {
	SubscriptionID string `path:"subscriptionId" format:"uuid"`
}

type SubscriptionOutput struct {
	Body Subscription
}

type TransactionSubscriptionBody struct {
	Subscribed bool `json:"subscribed" doc:"True to count this charge's merchant as a subscription, false to remove it"`
}

type SetTransactionSubscriptionInput struct {
	GetTransactionInput
	Body TransactionSubscriptionBody
}
