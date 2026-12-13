package service

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
)

type memoryStream struct {
	domain.TransactionStream
	eligible bool
}

type memoryStreams struct {
	repository.RecurringStreamRepository
	streams []memoryStream
	dates   []time.Time
	created []domain.RecurringFrequency
	writes  []string
}

func (m *memoryStreams) ListForTransaction(context.Context, uuid.UUID, uuid.UUID) ([]domain.TransactionStream, error) {
	listed := make([]domain.TransactionStream, 0, len(m.streams))

	for _, stream := range m.streams {
		listed = append(listed, domain.TransactionStream{
			ID:           stream.ID,
			Origin:       stream.Origin,
			Dismissed:    stream.Dismissed,
			Subscription: !stream.Dismissed && (stream.Origin == domain.RecurringOriginUser || stream.eligible),
		})
	}

	slices.SortStableFunc(listed, func(a, b domain.TransactionStream) int {
		switch {
		case a.Subscription == b.Subscription:
			return 0
		case a.Subscription:
			return -1
		default:
			return 1
		}
	})

	return listed, nil
}

func (m *memoryStreams) Restore(_ context.Context, _, id uuid.UUID) error {
	m.writes = append(m.writes, "restore")

	for i := range m.streams {
		if m.streams[i].ID == id {
			m.streams[i].Dismissed = false
		}
	}

	return nil
}

func (m *memoryStreams) Dismiss(_ context.Context, _, id uuid.UUID) error {
	m.writes = append(m.writes, "dismiss")

	m.streams = slices.DeleteFunc(m.streams, func(stream memoryStream) bool {
		return stream.ID == id && stream.Origin == domain.RecurringOriginUser
	})

	for i := range m.streams {
		if m.streams[i].ID == id {
			m.streams[i].Dismissed = true
		}
	}

	return nil
}

func (m *memoryStreams) MerchantChargeDates(context.Context, uuid.UUID, uuid.UUID) ([]time.Time, error) {
	return m.dates, nil
}

func (m *memoryStreams) CreateFromTransaction(_ context.Context, _, _ uuid.UUID, frequency domain.RecurringFrequency) error {
	m.writes = append(m.writes, "create")
	m.created = append(m.created, frequency)
	m.streams = append(m.streams, memoryStream{TransactionStream: domain.TransactionStream{ID: uuid.New(), Origin: domain.RecurringOriginUser}})

	return nil
}

type singleTransaction struct {
	repository.TransactionRepository
	transaction domain.Transaction
}

func (s singleTransaction) Get(_ context.Context, _, id uuid.UUID) (domain.Transaction, error) {
	if id != s.transaction.ID {
		return domain.Transaction{}, domain.ErrNotFound
	}

	return s.transaction, nil
}

func days(offsets ...int) []time.Time {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	dates := make([]time.Time, 0, len(offsets))

	for _, offset := range offsets {
		dates = append(dates, start.AddDate(0, 0, offset))
	}

	return dates
}

func providerStream(dismissed, eligible bool) memoryStream {
	return memoryStream{
		TransactionStream: domain.TransactionStream{ID: uuid.New(), Origin: domain.RecurringOriginProvider, Dismissed: dismissed},
		eligible:          eligible,
	}
}

func TestSetTransactionSubscription(t *testing.T) {
	userID := uuid.New()
	charge := domain.Transaction{ID: uuid.New(), Amount: "-15.49"}

	tests := []struct {
		name          string
		on            bool
		streams       []memoryStream
		dates         []time.Time
		wantWrites    []string
		wantCreated   []domain.RecurringFrequency
		wantFirst     bool
		wantSubscribe bool
	}{
		{
			name:          "on in a dismissed provider stream clears the dismissal",
			on:            true,
			streams:       []memoryStream{providerStream(true, true)},
			wantWrites:    []string{"restore"},
			wantFirst:     true,
			wantSubscribe: true,
		},
		{
			name:          "on with an unknown merchant creates a user stream with the inferred frequency",
			on:            true,
			dates:         days(0, 7, 14, 21),
			wantWrites:    []string{"create"},
			wantCreated:   []domain.RecurringFrequency{domain.RecurringFrequencyWeekly},
			wantSubscribe: true,
		},
		{
			name:          "on with one charge creates a monthly user stream",
			on:            true,
			dates:         days(0),
			wantWrites:    []string{"create"},
			wantCreated:   []domain.RecurringFrequency{domain.RecurringFrequencyMonthly},
			wantSubscribe: true,
		},
		{
			name:          "on in a provider stream that is not a subscription adds a user stream",
			on:            true,
			streams:       []memoryStream{providerStream(false, false)},
			dates:         days(0, 365),
			wantWrites:    []string{"create"},
			wantCreated:   []domain.RecurringFrequency{domain.RecurringFrequencyAnnually},
			wantSubscribe: true,
		},
		{
			name:          "on when already a subscription changes nothing",
			on:            true,
			streams:       []memoryStream{providerStream(false, true)},
			wantFirst:     true,
			wantSubscribe: true,
		},
		{
			name:       "off dismisses the subscription",
			on:         false,
			streams:    []memoryStream{providerStream(false, true)},
			wantWrites: []string{"dismiss"},
		},
		{
			name:       "off dismisses a provider stream that is not a subscription yet",
			on:         false,
			streams:    []memoryStream{providerStream(false, false)},
			wantWrites: []string{"dismiss"},
		},
		{
			name:    "off when already dismissed changes nothing",
			on:      false,
			streams: []memoryStream{providerStream(true, true)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			streams := &memoryStreams{streams: slices.Clone(tt.streams), dates: tt.dates}
			service := NewSubscriptionService(streams, singleTransaction{transaction: charge})

			transaction, subscriptionID, err := service.SetTransactionSubscription(t.Context(), userID, charge.ID, tt.on)
			if err != nil {
				t.Fatalf("SetTransactionSubscription: %v", err)
			}

			if transaction.ID != charge.ID {
				t.Errorf("transaction = %v, want %v", transaction.ID, charge.ID)
			}

			if !slices.Equal(streams.writes, tt.wantWrites) {
				t.Errorf("writes = %v, want %v", streams.writes, tt.wantWrites)
			}

			if !slices.Equal(streams.created, tt.wantCreated) {
				t.Errorf("created frequencies = %v, want %v", streams.created, tt.wantCreated)
			}

			if (subscriptionID != nil) != tt.wantSubscribe {
				t.Fatalf("subscription = %v, want subscribed %t", subscriptionID, tt.wantSubscribe)
			}

			if tt.wantFirst && *subscriptionID != tt.streams[0].ID {
				t.Errorf("subscription = %v, want the provider stream %v", *subscriptionID, tt.streams[0].ID)
			}
		})
	}
}

func TestSetTransactionSubscriptionRejectsMoneyComingIn(t *testing.T) {
	refund := domain.Transaction{ID: uuid.New(), Amount: "15.49"}
	streams := &memoryStreams{}
	service := NewSubscriptionService(streams, singleTransaction{transaction: refund})

	_, _, err := service.SetTransactionSubscription(t.Context(), uuid.New(), refund.ID, true)
	if !errors.Is(err, domain.ErrNotAllowed) {
		t.Fatalf("err = %v, want ErrNotAllowed", err)
	}

	if len(streams.writes) != 0 {
		t.Errorf("writes = %v, want none", streams.writes)
	}
}

func TestInferFrequency(t *testing.T) {
	tests := []struct {
		name  string
		dates []time.Time
		want  domain.RecurringFrequency
	}{
		{name: "no charges", dates: nil, want: domain.RecurringFrequencyMonthly},
		{name: "one charge", dates: days(0), want: domain.RecurringFrequencyMonthly},
		{name: "weekly", dates: days(0, 7, 14), want: domain.RecurringFrequencyWeekly},
		{name: "biweekly with jitter", dates: days(0, 13, 28, 41), want: domain.RecurringFrequencyBiweekly},
		{name: "monthly", dates: days(0, 31, 59, 90), want: domain.RecurringFrequencyMonthly},
		{name: "yearly", dates: days(0, 365, 730), want: domain.RecurringFrequencyAnnually},
		{name: "unsorted", dates: days(59, 0, 31), want: domain.RecurringFrequencyMonthly},
		{name: "median ignores an outlier gap", dates: days(0, 30, 60, 90, 300), want: domain.RecurringFrequencyMonthly},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := inferFrequency(tt.dates); got != tt.want {
				t.Fatalf("inferFrequency = %q, want %q", got, tt.want)
			}
		})
	}
}
