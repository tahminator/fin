package mcpserver

import (
	"context"
	"strings"
)

type FindRecurringInput struct{}

type RecurringSeries struct {
	Merchant       string  `json:"merchant"`
	Direction      string  `json:"direction" jsonschema:"inflow (such as a paycheck) or outflow (such as a subscription or bill)"`
	Currency       string  `json:"currency"`
	TypicalAmount  string  `json:"typical_amount" jsonschema:"Average amount, signed"`
	LastAmount     string  `json:"last_amount" jsonschema:"Most recent amount, signed"`
	Cadence        string  `json:"cadence" jsonschema:"weekly, biweekly, semi_monthly, monthly, annually or unknown"`
	FirstSeen      string  `json:"first_seen"`
	LastSeen       string  `json:"last_seen"`
	NextExpected   *string `json:"next_expected,omitempty" jsonschema:"Predicted next payment, when the bank can predict it"`
	Active         bool    `json:"active" jsonschema:"False once the payments have stopped"`
	IsSubscription bool    `json:"is_subscription" jsonschema:"True when fin counts it as a subscription"`
}

type FindRecurringOutput struct {
	Series []RecurringSeries `json:"series" jsonschema:"Subscriptions, bills and paychecks, soonest next payment first"`
}

func (t *toolset) findRecurring(ctx context.Context, _ FindRecurringInput) (FindRecurringOutput, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	streams, err := t.deps.Recurring.ListByUser(ctx, t.userID())
	if err != nil {
		return FindRecurringOutput{}, err
	}

	series := make([]RecurringSeries, 0, len(streams))

	for _, stream := range streams {
		mapped := RecurringSeries{
			Merchant:       stream.Name,
			Direction:      string(stream.Direction),
			Currency:       stream.Currency,
			TypicalAmount:  stream.AverageAmount,
			LastAmount:     stream.LastAmount,
			Cadence:        strings.ToLower(string(stream.Frequency)),
			FirstSeen:      stream.FirstOn.Format(dateLayout),
			LastSeen:       stream.LastOn.Format(dateLayout),
			Active:         stream.Active,
			IsSubscription: stream.Subscription,
		}

		if stream.NextOn != nil {
			nextExpected := stream.NextOn.Format(dateLayout)
			mapped.NextExpected = &nextExpected
		}

		series = append(series, mapped)
	}

	return FindRecurringOutput{Series: series}, nil
}
