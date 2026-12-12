package mcpserver

import (
	"context"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/service"
)

type RecurringSeries struct {
	Merchant      string `json:"merchant"`
	Direction     string `json:"direction" jsonschema:"inflow (such as a paycheck) or outflow (such as a subscription or bill)"`
	Currency      string `json:"currency"`
	TypicalAmount string `json:"typical_amount" jsonschema:"Median amount, signed"`
	Cadence       string `json:"cadence"`
	Occurrences   int    `json:"occurrences"`
	FirstSeen     string `json:"first_seen"`
	LastSeen      string `json:"last_seen"`
	NextExpected  string `json:"next_expected"`
}

func newRecurringSeries(series domain.RecurringSeries) RecurringSeries {
	return RecurringSeries{
		Merchant:      series.Merchant,
		Direction:     string(series.Direction),
		Currency:      series.Currency,
		TypicalAmount: series.TypicalAmount,
		Cadence:       string(series.Cadence),
		Occurrences:   series.Occurrences,
		FirstSeen:     formatDate(series.FirstSeen),
		LastSeen:      formatDate(series.LastSeen),
		NextExpected:  formatDate(series.NextExpected),
	}
}

type FindRecurringInput struct {
	From           string `json:"from,omitempty" jsonschema:"Start date (YYYY-MM-DD). Defaults to 13 months before to."`
	To             string `json:"to,omitempty" jsonschema:"End date (YYYY-MM-DD). Defaults to today."`
	MinOccurrences int    `json:"min_occurrences,omitempty" jsonschema:"Minimum payments needed to call something recurring. Default 3."`
}

type FindRecurringOutput struct {
	Series []RecurringSeries `json:"series" jsonschema:"Likely subscriptions, bills and paychecks, soonest next payment first"`
}

func (t *toolset) findRecurring(ctx context.Context, input FindRecurringInput) (FindRecurringOutput, error) {
	from, to, err := dateRange(input.From, input.To, t.deps.Now(), service.RecurringLookback)
	if err != nil {
		return FindRecurringOutput{}, err
	}

	minOccurrences := input.MinOccurrences
	if minOccurrences == 0 {
		minOccurrences = service.DefaultRecurringOccurrences
	}

	if minOccurrences < 2 || minOccurrences > 52 {
		return FindRecurringOutput{}, invalidParams("min_occurrences must be between 2 and 52")
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	candidates, err := t.deps.Transactions.RecurringCandidates(ctx, t.userID(), from, to, service.MaxRecurringCandidates)
	if err != nil {
		return FindRecurringOutput{}, err
	}

	detected := service.DetectRecurring(candidates, minOccurrences)
	series := make([]RecurringSeries, 0, len(detected))

	for _, found := range detected {
		series = append(series, newRecurringSeries(found))
	}

	return FindRecurringOutput{Series: series}, nil
}
