package service

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
)

const hoursPerDay = 24

var frequencyDays = []struct {
	days      int
	frequency domain.RecurringFrequency
}{
	{days: 7, frequency: domain.RecurringFrequencyWeekly},
	{days: 14, frequency: domain.RecurringFrequencyBiweekly},
	{days: 30, frequency: domain.RecurringFrequencyMonthly},
	{days: 365, frequency: domain.RecurringFrequencyAnnually},
}

type SubscriptionService struct {
	streams      repository.RecurringStreamRepository
	transactions repository.TransactionRepository
}

func NewSubscriptionService(streams repository.RecurringStreamRepository, transactions repository.TransactionRepository) *SubscriptionService {
	return &SubscriptionService{streams: streams, transactions: transactions}
}

func (s *SubscriptionService) Remove(ctx context.Context, userID, id uuid.UUID) error {
	return s.streams.Dismiss(ctx, userID, id)
}

func (s *SubscriptionService) SubscriptionOf(ctx context.Context, userID, transactionID uuid.UUID) (*uuid.UUID, error) {
	streams, err := s.streams.ListForTransaction(ctx, userID, transactionID)
	if err != nil {
		return nil, err
	}

	return subscriptionOf(streams), nil
}

func (s *SubscriptionService) SetTransactionSubscription(ctx context.Context, userID, transactionID uuid.UUID, on bool) (domain.Transaction, *uuid.UUID, error) {
	transaction, err := s.transactions.Get(ctx, userID, transactionID)
	if err != nil {
		return domain.Transaction{}, nil, err
	}

	if !strings.HasPrefix(transaction.Amount, "-") {
		return domain.Transaction{}, nil, fmt.Errorf("%w: only money going out can be a subscription", domain.ErrNotAllowed)
	}

	streams, err := s.streams.ListForTransaction(ctx, userID, transactionID)
	if err != nil {
		return domain.Transaction{}, nil, err
	}

	if on {
		streams, err = s.add(ctx, userID, transactionID, streams)
	} else {
		streams, err = s.remove(ctx, userID, transactionID, streams)
	}

	if err != nil {
		return domain.Transaction{}, nil, err
	}

	return transaction, subscriptionOf(streams), nil
}

func (s *SubscriptionService) add(ctx context.Context, userID, transactionID uuid.UUID, streams []domain.TransactionStream) ([]domain.TransactionStream, error) {
	if subscriptionOf(streams) != nil {
		return streams, nil
	}

	dismissed := slices.IndexFunc(streams, func(stream domain.TransactionStream) bool {
		return stream.Origin == domain.RecurringOriginProvider && stream.Dismissed
	})

	if dismissed >= 0 {
		if err := s.streams.Restore(ctx, userID, streams[dismissed].ID); err != nil {
			return nil, err
		}

		restored, err := s.streams.ListForTransaction(ctx, userID, transactionID)
		if err != nil || subscriptionOf(restored) != nil {
			return restored, err
		}
	}

	dates, err := s.streams.MerchantChargeDates(ctx, userID, transactionID)
	if err != nil {
		return nil, err
	}

	if err := s.streams.CreateFromTransaction(ctx, userID, transactionID, inferFrequency(dates)); err != nil {
		return nil, err
	}

	return s.streams.ListForTransaction(ctx, userID, transactionID)
}

func (s *SubscriptionService) remove(ctx context.Context, userID, transactionID uuid.UUID, streams []domain.TransactionStream) ([]domain.TransactionStream, error) {
	for _, stream := range streams {
		if !stream.Subscription {
			continue
		}

		if err := s.streams.Dismiss(ctx, userID, stream.ID); err != nil {
			return nil, err
		}
	}

	return s.streams.ListForTransaction(ctx, userID, transactionID)
}

func subscriptionOf(streams []domain.TransactionStream) *uuid.UUID {
	for _, stream := range streams {
		if stream.Subscription {
			return &stream.ID
		}
	}

	return nil
}

func inferFrequency(dates []time.Time) domain.RecurringFrequency {
	if len(dates) < 2 {
		return domain.RecurringFrequencyMonthly
	}

	sorted := slices.SortedFunc(slices.Values(dates), func(a, b time.Time) int { return a.Compare(b) })
	gaps := make([]int, 0, len(sorted)-1)

	for i := 1; i < len(sorted); i++ {
		gaps = append(gaps, int(sorted[i].Sub(sorted[i-1]).Hours()/hoursPerDay))
	}

	slices.Sort(gaps)
	median := gaps[len(gaps)/2]

	if len(gaps)%2 == 0 {
		median = (gaps[len(gaps)/2-1] + median) / 2
	}

	nearest := frequencyDays[0]

	for _, candidate := range frequencyDays[1:] {
		if abs(candidate.days-median) < abs(nearest.days-median) {
			nearest = candidate
		}
	}

	return nearest.frequency
}
