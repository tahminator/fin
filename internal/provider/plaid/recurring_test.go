package plaid

import (
	"testing"
	"time"

	plaidsdk "github.com/plaid/plaid-go/v50"

	"github.com/tahminator/fin/internal/domain"
)

func streamAmountOf(amount float64, iso, unofficial *string) *plaidsdk.TransactionStreamAmount {
	return &plaidsdk.TransactionStreamAmount{Amount: &amount, IsoCurrencyCode: iso, UnofficialCurrencyCode: unofficial}
}

func TestAppendStreams(t *testing.T) {
	usd := "USD"
	doge := "DOGE"
	netflix := "Netflix"
	empty := ""
	first := time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)
	last := time.Date(2026, 6, 3, 0, 0, 0, 0, time.UTC)
	next := time.Date(2026, 7, 3, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name         string
		stream       plaidsdk.TransactionStream
		direction    domain.RecurringDirection
		wantName     string
		wantLast     string
		wantAverage  string
		wantCurrency *string
	}{
		{
			name: "outflow amounts become negative and merchant name wins",
			stream: plaidsdk.TransactionStream{
				Description:   "NETFLIX.COM 866-579-7172",
				MerchantName:  &netflix,
				LastAmount:    streamAmountOf(15.49, &usd, nil),
				AverageAmount: streamAmountOf(15.49, &usd, nil),
			},
			direction:    domain.RecurringDirectionOutflow,
			wantName:     "Netflix",
			wantLast:     "-15.49",
			wantAverage:  "-15.49",
			wantCurrency: &usd,
		},
		{
			name: "inflow amounts become positive",
			stream: plaidsdk.TransactionStream{
				Description:   "PAYROLL",
				LastAmount:    streamAmountOf(-2500, &usd, nil),
				AverageAmount: streamAmountOf(-2450.5, &usd, nil),
			},
			direction:    domain.RecurringDirectionInflow,
			wantName:     "PAYROLL",
			wantLast:     "2500",
			wantAverage:  "2450.5",
			wantCurrency: &usd,
		},
		{
			name: "empty merchant name falls back to the description",
			stream: plaidsdk.TransactionStream{
				Description:   "GYM MEMBERSHIP",
				MerchantName:  &empty,
				LastAmount:    streamAmountOf(40, &usd, nil),
				AverageAmount: streamAmountOf(40, &usd, nil),
			},
			direction:    domain.RecurringDirectionOutflow,
			wantName:     "GYM MEMBERSHIP",
			wantLast:     "-40",
			wantAverage:  "-40",
			wantCurrency: &usd,
		},
		{
			name: "unofficial currency is used without an ISO code",
			stream: plaidsdk.TransactionStream{
				Description:   "MINER",
				LastAmount:    streamAmountOf(1, nil, &doge),
				AverageAmount: streamAmountOf(1, nil, &doge),
			},
			direction:    domain.RecurringDirectionOutflow,
			wantName:     "MINER",
			wantLast:     "-1",
			wantAverage:  "-1",
			wantCurrency: &doge,
		},
		{
			name:         "missing amounts leave the currency to the account",
			stream:       plaidsdk.TransactionStream{Description: "UNKNOWN"},
			direction:    domain.RecurringDirectionOutflow,
			wantName:     "UNKNOWN",
			wantLast:     "0",
			wantAverage:  "0",
			wantCurrency: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream := tt.stream
			stream.StreamID = "stream-1"
			stream.AccountID = "account-1"
			stream.FirstDate = first
			stream.LastDate = last
			stream.PredictedNextDate = &next
			stream.Frequency = plaidsdk.RecurringTransactionFrequencyMonthly
			stream.Status = plaidsdk.TransactionStreamStatusMature
			stream.IsActive = true
			stream.TransactionIDs = []string{"tx-1", "tx-2"}

			got := appendStreams(nil, []*plaidsdk.TransactionStream{&stream, nil}, tt.direction)
			if len(got) != 1 {
				t.Fatalf("got %d streams, want 1", len(got))
			}

			mapped := got[0]

			if mapped.Direction != tt.direction || mapped.Name != tt.wantName {
				t.Fatalf("got direction %q name %q, want %q %q", mapped.Direction, mapped.Name, tt.direction, tt.wantName)
			}

			if mapped.LastAmount != tt.wantLast || mapped.AverageAmount != tt.wantAverage {
				t.Fatalf("got amounts %q %q, want %q %q", mapped.LastAmount, mapped.AverageAmount, tt.wantLast, tt.wantAverage)
			}

			if !equalPtr(mapped.Currency, tt.wantCurrency) {
				t.Fatalf("got currency %s, want %s", show(mapped.Currency), show(tt.wantCurrency))
			}

			if mapped.ExternalID != "stream-1" || mapped.AccountExternalID != "account-1" || len(mapped.TransactionExternalIDs) != 2 {
				t.Fatalf("got ids %q %q %v", mapped.ExternalID, mapped.AccountExternalID, mapped.TransactionExternalIDs)
			}

			if mapped.Frequency != domain.RecurringFrequencyMonthly || mapped.Status != domain.RecurringStatusMature || !mapped.Active {
				t.Fatalf("got frequency %q status %q active %v", mapped.Frequency, mapped.Status, mapped.Active)
			}

			if !mapped.FirstOn.Equal(first) || !mapped.LastOn.Equal(last) || mapped.NextOn == nil || !mapped.NextOn.Equal(next) {
				t.Fatalf("got dates %v %v %v", mapped.FirstOn, mapped.LastOn, mapped.NextOn)
			}
		})
	}
}
