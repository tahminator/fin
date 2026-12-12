package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
	"github.com/tahminator/fin/internal/service"
)

type RecurringSeries struct {
	Merchant      string                    `json:"merchant"`
	Direction     domain.RecurringDirection `json:"direction" enum:"inflow,outflow" doc:"inflow for income such as a paycheck, outflow for a subscription or bill"`
	Currency      string                    `json:"currency"`
	TypicalAmount string                    `json:"typicalAmount" doc:"Decimal string; median payment, negative for outflows"`
	Cadence       domain.RecurringCadence   `json:"cadence" enum:"weekly,biweekly,monthly,quarterly,yearly"`
	Occurrences   int                       `json:"occurrences" doc:"Payments seen in the last 13 months"`
	FirstSeen     string                    `json:"firstSeen" format:"date"`
	LastSeen      string                    `json:"lastSeen" format:"date"`
	NextExpected  string                    `json:"nextExpected" format:"date"`
}

func newRecurringSeries(series domain.RecurringSeries) RecurringSeries {
	return RecurringSeries{
		Merchant:      series.Merchant,
		Direction:     series.Direction,
		Currency:      series.Currency,
		TypicalAmount: series.TypicalAmount,
		Cadence:       series.Cadence,
		Occurrences:   series.Occurrences,
		FirstSeen:     series.FirstSeen.Format(dateLayout),
		LastSeen:      series.LastSeen.Format(dateLayout),
		NextExpected:  series.NextExpected.Format(dateLayout),
	}
}

type Recurring struct {
	Items []RecurringSeries `json:"items" nullable:"false" doc:"Soonest next payment first"`
}

type RecurringOutput struct {
	Body Recurring
}

type RecurringHandler struct {
	transactions repository.TransactionQueryRepository
	now          func() time.Time
}

func NewRecurringHandler(transactions repository.TransactionQueryRepository, now func() time.Time) *RecurringHandler {
	return &RecurringHandler{transactions: transactions, now: now}
}

func (h *RecurringHandler) Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "list-recurring",
		Method:      http.MethodGet,
		Path:        "/recurring",
		Summary:     "Subscriptions, bills and paychecks detected from the last 13 months of transactions",
		Tags:        []string{"recurring"},
		Security:    cookieAuth,
	}, h.list)
}

func (h *RecurringHandler) list(ctx context.Context, _ *struct{}) (*RecurringOutput, error) {
	to := h.now()
	from := to.Add(-service.RecurringLookback)

	candidates, err := h.transactions.RecurringCandidates(ctx, UserFrom(ctx).ID, from, to, service.MaxRecurringCandidates)
	if err != nil {
		return nil, problem(ctx, err)
	}

	detected := service.DetectRecurring(candidates, service.DefaultRecurringOccurrences)

	return &RecurringOutput{Body: Recurring{Items: mapItems(detected, newRecurringSeries)}}, nil
}
