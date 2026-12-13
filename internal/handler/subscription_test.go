package handler_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/handler"
	"github.com/tahminator/fin/internal/repository"
	"github.com/tahminator/fin/internal/service"
)

type subscriptionStreams struct {
	repository.RecurringStreamRepository
	owner         uuid.UUID
	subscriptions []domain.RecurringStream
	totals        []domain.CurrencyMonthlyTotal
	charges       map[uuid.UUID][]domain.TransactionStream
	filter        repository.SubscriptionFilter
}

func newSubscriptionStreams(owner uuid.UUID) *subscriptionStreams {
	return &subscriptionStreams{owner: owner, charges: map[uuid.UUID][]domain.TransactionStream{}}
}

func (s *subscriptionStreams) ListSubscriptions(_ context.Context, userID uuid.UUID, filter repository.SubscriptionFilter) ([]domain.RecurringStream, error) {
	s.filter = filter

	if userID != s.owner {
		return nil, nil
	}

	return s.subscriptions, nil
}

func (s *subscriptionStreams) SubscriptionTotals(_ context.Context, userID uuid.UUID, _ repository.SubscriptionFilter) ([]domain.CurrencyMonthlyTotal, error) {
	if userID != s.owner {
		return nil, nil
	}

	return s.totals, nil
}

func (s *subscriptionStreams) GetSubscription(_ context.Context, userID, id uuid.UUID) (domain.RecurringStream, error) {
	for _, subscription := range s.subscriptions {
		if userID == s.owner && subscription.ID == id {
			return subscription, nil
		}
	}

	return domain.RecurringStream{}, domain.ErrNotFound
}

func (s *subscriptionStreams) Dismiss(_ context.Context, userID, id uuid.UUID) error {
	if userID != s.owner {
		return domain.ErrNotFound
	}

	found := false

	for transactionID, streams := range s.charges {
		s.charges[transactionID] = slices.DeleteFunc(streams, func(stream domain.TransactionStream) bool {
			found = found || stream.ID == id

			return stream.ID == id
		})
	}

	if !found {
		return domain.ErrNotFound
	}

	return nil
}

func (s *subscriptionStreams) ListForTransaction(_ context.Context, userID, transactionID uuid.UUID) ([]domain.TransactionStream, error) {
	if userID != s.owner {
		return nil, nil
	}

	return s.charges[transactionID], nil
}

func (s *subscriptionStreams) MerchantChargeDates(context.Context, uuid.UUID, uuid.UUID) ([]time.Time, error) {
	return nil, nil
}

func (s *subscriptionStreams) CreateFromTransaction(_ context.Context, userID, transactionID uuid.UUID, _ domain.RecurringFrequency) error {
	if userID == s.owner {
		s.charges[transactionID] = append(s.charges[transactionID], domain.TransactionStream{ID: uuid.New(), Origin: domain.RecurringOriginUser, Subscription: true})
	}

	return nil
}

func subscription(name, currency, monthly string, active bool) domain.RecurringStream {
	return domain.RecurringStream{
		ID:            uuid.New(),
		AccountID:     uuid.New(),
		Origin:        domain.RecurringOriginProvider,
		Direction:     domain.RecurringDirectionOutflow,
		Name:          name,
		Frequency:     domain.RecurringFrequencyMonthly,
		LastAmount:    "-" + monthly,
		AverageAmount: "-" + monthly,
		MonthlyAmount: monthly,
		Currency:      currency,
		FirstOn:       time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC),
		LastOn:        time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC),
		NextOn:        new(time.Date(2027, 1, 3, 0, 0, 0, 0, time.UTC)),
		Active:        active,
		Subscription:  true,
	}
}

func names(subscriptions []handler.Subscription) []string {
	listed := make([]string, 0, len(subscriptions))

	for _, subscription := range subscriptions {
		listed = append(listed, subscription.Name)
	}

	return listed
}

func TestListSubscriptions(t *testing.T) {
	owner := newUser()
	streams := newSubscriptionStreams(owner.ID)
	streams.subscriptions = []domain.RecurringStream{
		subscription("Netflix", "EUR", "15.49", true),
		subscription("Spotify", "USD", "12.00", true),
		subscription("OpenAI", "USD", "8.00", true),
		subscription("Hulu", "USD", "7.99", false),
	}
	streams.totals = []domain.CurrencyMonthlyTotal{{Currency: "EUR", MonthlyTotal: "15.49"}, {Currency: "USD", MonthlyTotal: "20.00"}}
	hidden := uuid.New()
	api := newAPI(t, owner, handler.NewSubscriptionHandler(streams, nil))

	rec := api.Get("/api/subscriptions?excludeAccountId=" + hidden.String() + "&excludeAccountType=investment")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body %s", rec.Code, rec.Body.String())
	}

	got := decode[handler.Subscriptions](t, rec).Currencies

	if len(got) != 2 || got[0].Currency != "EUR" || got[1].Currency != "USD" {
		t.Fatalf("currencies = %+v, want EUR then USD", got)
	}

	if got[1].MonthlyTotal != "20.00" || !slices.Equal(names(got[1].Active), []string{"Spotify", "OpenAI"}) || !slices.Equal(names(got[1].Stopped), []string{"Hulu"}) {
		t.Errorf("USD = %+v, want total 20.00, Spotify and OpenAI active, Hulu stopped", got[1])
	}

	if got[0].Stopped == nil || len(got[0].Stopped) != 0 {
		t.Errorf("EUR stopped = %v, want an empty list", got[0].Stopped)
	}

	first := got[1].Active[0]
	if first.Amount != "-12.00" || first.MonthlyAmount != "12.00" || first.NextOn == nil || *first.NextOn != "2027-01-03" || first.LastOn != "2026-12-03" {
		t.Errorf("Spotify = %+v, want signed amount, positive monthly amount and dates", first)
	}

	if !slices.Equal(streams.filter.ExcludeAccountIDs, []uuid.UUID{hidden}) || !slices.Equal(streams.filter.ExcludeAccountTypes, []domain.AccountType{domain.AccountTypeInvestment}) {
		t.Errorf("filter = %+v, want the hidden account and investment accounts excluded", streams.filter)
	}
}

func TestListSubscriptionsEmpty(t *testing.T) {
	api := newAPI(t, newUser(), handler.NewSubscriptionHandler(newSubscriptionStreams(uuid.New()), nil))

	rec := api.Get("/api/subscriptions")
	if rec.Code != http.StatusOK || rec.Body.String() != "{\"currencies\":[]}\n" {
		t.Errorf("status = %d body %q, want an empty currencies list", rec.Code, rec.Body.String())
	}
}

func TestSubscriptionBelongsToItsOwner(t *testing.T) {
	owner := newUser()
	streams := newSubscriptionStreams(owner.ID)
	netflix := subscription("Netflix", "USD", "15.49", true)
	streams.subscriptions = []domain.RecurringStream{netflix}
	streams.charges[uuid.New()] = []domain.TransactionStream{{ID: netflix.ID, Origin: domain.RecurringOriginProvider, Subscription: true}}
	h := handler.NewSubscriptionHandler(streams, service.NewSubscriptionService(streams, nil))
	path := "/api/subscriptions/" + netflix.ID.String()

	if rec := newAPI(t, newUser(), h).Get(path); rec.Code != http.StatusNotFound {
		t.Errorf("another user's get status = %d, want 404", rec.Code)
	}

	if rec := newAPI(t, newUser(), h).Delete(path); rec.Code != http.StatusNotFound {
		t.Errorf("another user's delete status = %d, want 404", rec.Code)
	}

	rec := newAPI(t, owner, h).Get(path)
	if rec.Code != http.StatusOK || decode[handler.Subscription](t, rec).Name != "Netflix" {
		t.Fatalf("owner's get status = %d body %s, want Netflix", rec.Code, rec.Body.String())
	}

	if rec := newAPI(t, owner, h).Delete(path); rec.Code != http.StatusNoContent {
		t.Errorf("owner's delete status = %d, want 204", rec.Code)
	}
}

func TestTransactionSubscriptionSwitch(t *testing.T) {
	owner := newUser()
	charge := domain.Transaction{ID: uuid.New(), Amount: "-9.99", Name: "STREAMING CO", PostedOn: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)}
	refund := domain.Transaction{ID: uuid.New(), Amount: "9.99", Name: "STREAMING CO REFUND", PostedOn: time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)}
	transactions := &fakeTransactions{
		get: func(_ context.Context, userID, id uuid.UUID) (domain.Transaction, error) {
			for _, transaction := range []domain.Transaction{charge, refund} {
				if userID == owner.ID && transaction.ID == id {
					return transaction, nil
				}
			}

			return domain.Transaction{}, domain.ErrNotFound
		},
	}
	streams := newSubscriptionStreams(owner.ID)
	api := newAPI(t, owner, handler.NewTransactionHandler(transactions, nil, service.NewSubscriptionService(streams, transactions)))
	path := "/api/transactions/" + charge.ID.String()

	if got := decode[handler.TransactionDetail](t, api.Get(path)); got.SubscriptionID != nil {
		t.Fatalf("before = %v, want no subscription", got.SubscriptionID)
	}

	rec := api.Post(path+"/subscription", map[string]any{"subscribed": true})
	if rec.Code != http.StatusOK {
		t.Fatalf("switch on status = %d; body %s", rec.Code, rec.Body.String())
	}

	on := decode[handler.TransactionDetail](t, rec)
	if on.SubscriptionID == nil || on.ID != charge.ID {
		t.Fatalf("after switch on = %+v, want a subscription", on)
	}

	if got := decode[handler.TransactionDetail](t, api.Get(path)); got.SubscriptionID == nil || *got.SubscriptionID != *on.SubscriptionID {
		t.Errorf("get after switch on = %v, want %v", got.SubscriptionID, *on.SubscriptionID)
	}

	if off := decode[handler.TransactionDetail](t, api.Post(path+"/subscription", map[string]any{"subscribed": false})); off.SubscriptionID != nil {
		t.Errorf("after switch off = %v, want no subscription", off.SubscriptionID)
	}

	if rec := api.Post("/api/transactions/"+refund.ID.String()+"/subscription", map[string]any{"subscribed": true}); rec.Code != http.StatusForbidden {
		t.Errorf("money coming in status = %d, want 403", rec.Code)
	}

	if rec := newAPI(t, newUser(), handler.NewTransactionHandler(transactions, nil, service.NewSubscriptionService(streams, transactions))).Post(path+"/subscription", map[string]any{"subscribed": true}); rec.Code != http.StatusNotFound {
		t.Errorf("another user's switch status = %d, want 404", rec.Code)
	}
}
