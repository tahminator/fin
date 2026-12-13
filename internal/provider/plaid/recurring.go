package plaid

import (
	"context"
	"time"

	plaidsdk "github.com/plaid/plaid-go/v50"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/metrics"
	"github.com/tahminator/fin/internal/provider"
)

func (p *Provider) RecurringStreams(ctx context.Context, creds domain.Credential, accessToken string) ([]provider.RecurringStream, error) {
	started := time.Now()

	streams, err := p.recurringStreams(ctx, creds, accessToken)

	p.observe(metrics.OperationRecurringTransactions, started, err)

	return streams, err
}

func (p *Provider) recurringStreams(ctx context.Context, creds domain.Credential, accessToken string) ([]provider.RecurringStream, error) {
	c, err := p.client(creds)
	if err != nil {
		return nil, err
	}

	response, err := c.Transactions.GetRecurring(ctx, &plaidsdk.TransactionsRecurringGetRequest{AccessToken: accessToken})
	if err != nil {
		return nil, mapError(err)
	}

	streams := make([]provider.RecurringStream, 0, len(response.OutflowStreams)+len(response.InflowStreams))
	streams = appendStreams(streams, response.OutflowStreams, domain.RecurringDirectionOutflow)

	return appendStreams(streams, response.InflowStreams, domain.RecurringDirectionInflow), nil
}

func appendStreams(mapped []provider.RecurringStream, streams []*plaidsdk.TransactionStream, direction domain.RecurringDirection) []provider.RecurringStream {
	for _, stream := range streams {
		if stream != nil {
			mapped = append(mapped, mapRecurringStream(stream, direction))
		}
	}

	return mapped
}

func mapRecurringStream(stream *plaidsdk.TransactionStream, direction domain.RecurringDirection) provider.RecurringStream {
	mapped := provider.RecurringStream{
		ExternalID:             stream.StreamID,
		AccountExternalID:      stream.AccountID,
		Direction:              direction,
		Name:                   stream.Description,
		Frequency:              mapFrequency(stream.Frequency),
		FirstOn:                stream.FirstDate,
		LastOn:                 stream.LastDate,
		NextOn:                 stream.PredictedNextDate,
		Status:                 mapStreamStatus(stream.Status),
		Active:                 stream.IsActive,
		TransactionExternalIDs: stream.TransactionIDs,
	}

	if name := stream.MerchantName; name != nil && *name != "" {
		mapped.Name = *name
	}

	mapped.LastAmount, mapped.Currency = streamAmount(stream.LastAmount)
	mapped.AverageAmount, _ = streamAmount(stream.AverageAmount)

	if category := stream.PersonalFinanceCategory; category != nil {
		if category.Primary != "" {
			mapped.Category = &category.Primary
		}

		if category.Detailed != "" {
			mapped.CategoryDetailed = &category.Detailed
		}
	}

	return mapped
}

func streamAmount(amount *plaidsdk.TransactionStreamAmount) (string, *string) {
	if amount == nil || amount.Amount == nil {
		return "0", nil
	}

	return formatAmount(*amount.Amount), currencyOf(amount.IsoCurrencyCode, amount.UnofficialCurrencyCode)
}

func mapFrequency(frequency plaidsdk.RecurringTransactionFrequency) domain.RecurringFrequency {
	switch frequency {
	case plaidsdk.RecurringTransactionFrequencyWeekly:
		return domain.RecurringFrequencyWeekly
	case plaidsdk.RecurringTransactionFrequencyBiweekly:
		return domain.RecurringFrequencyBiweekly
	case plaidsdk.RecurringTransactionFrequencySemiMonthly:
		return domain.RecurringFrequencySemiMonthly
	case plaidsdk.RecurringTransactionFrequencyMonthly:
		return domain.RecurringFrequencyMonthly
	case plaidsdk.RecurringTransactionFrequencyAnnually:
		return domain.RecurringFrequencyAnnually
	case plaidsdk.RecurringTransactionFrequencyUnknown:
		return domain.RecurringFrequencyUnknown
	}

	return domain.RecurringFrequencyUnknown
}

func mapStreamStatus(status plaidsdk.TransactionStreamStatus) domain.RecurringStatus {
	switch status {
	case plaidsdk.TransactionStreamStatusMature:
		return domain.RecurringStatusMature
	case plaidsdk.TransactionStreamStatusEarlyDetection:
		return domain.RecurringStatusEarlyDetection
	case plaidsdk.TransactionStreamStatusTombstoned:
		return domain.RecurringStatusTombstoned
	case plaidsdk.TransactionStreamStatusUnknown:
		return domain.RecurringStatusUnknown
	}

	return domain.RecurringStatusUnknown
}
