package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/handler"
	"github.com/tahminator/fin/internal/repository"
)

type fakeRecurringCandidates struct {
	repository.TransactionQueryRepository
	candidates []repository.RecurringCandidate
	userID     uuid.UUID
	from       time.Time
	to         time.Time
}

func (f *fakeRecurringCandidates) RecurringCandidates(_ context.Context, userID uuid.UUID, from, to time.Time, _ int) ([]repository.RecurringCandidate, error) {
	f.userID = userID
	f.from = from
	f.to = to

	return f.candidates, nil
}

func TestListRecurringDetectsSeriesForUser(t *testing.T) {
	user := newUser()
	now := time.Date(2026, 12, 12, 16, 0, 0, 0, time.UTC)
	transactions := &fakeRecurringCandidates{}

	for month := range 4 {
		transactions.candidates = append(transactions.candidates, repository.RecurringCandidate{
			Merchant: "Netflix",
			Amount:   "-15.4900",
			Currency: "USD",
			PostedOn: time.Date(2026, time.Month(8+month), 3, 0, 0, 0, 0, time.UTC),
		})
	}

	transactions.candidates = append(transactions.candidates, repository.RecurringCandidate{Merchant: "Bodega", Amount: "-4.5000", Currency: "USD", PostedOn: day("2026-11-20")})

	api := newAPI(t, user, handler.NewRecurringHandler(transactions, func() time.Time { return now }))

	rec := api.Get("/api/recurring")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	if transactions.userID != user.ID {
		t.Errorf("userID = %s, want %s", transactions.userID, user.ID)
	}

	if !transactions.to.Equal(now) || !transactions.from.Before(now.AddDate(-1, 0, 0)) {
		t.Errorf("range = %s to %s, want 13 months ending %s", transactions.from, transactions.to, now)
	}

	got := decode[handler.Recurring](t, rec)
	want := handler.Recurring{Items: []handler.RecurringSeries{{
		Merchant:      "Netflix",
		Direction:     "outflow",
		Currency:      "USD",
		TypicalAmount: "-15.4900",
		Cadence:       "monthly",
		Occurrences:   4,
		FirstSeen:     "2026-08-03",
		LastSeen:      "2026-11-03",
		NextExpected:  "2026-12-03",
	}}}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("recurring = %+v, want %+v", got, want)
	}
}

func TestListRecurringWithoutSeriesIsEmptyList(t *testing.T) {
	transactions := &fakeRecurringCandidates{}
	api := newAPI(t, newUser(), handler.NewRecurringHandler(transactions, time.Now))

	rec := api.Get("/api/recurring")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	got := decode[struct {
		Items json.RawMessage `json:"items"`
	}](t, rec)

	if string(got.Items) != "[]" {
		t.Errorf("items = %s, want []", got.Items)
	}
}
