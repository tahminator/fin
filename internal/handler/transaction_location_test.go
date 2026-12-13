package handler_test

import (
	"context"
	"net/http"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/handler"
	"github.com/tahminator/fin/internal/repository"
)

func locatedTransaction(name string) domain.LocatedTransaction {
	return domain.LocatedTransaction{
		Transaction: domain.Transaction{
			ID:          uuid.New(),
			AccountID:   uuid.New(),
			AccountName: "Checking",
			Amount:      "-4.50",
			Currency:    new("USD"),
			PostedOn:    time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC),
			Name:        name,
		},
		TransactionLocation: domain.TransactionLocation{
			Latitude:  40.7128,
			Longitude: -74.006,
			City:      new("New York"),
			Region:    new("NY"),
		},
	}
}

func TestTransactionLocationsMapsFields(t *testing.T) {
	located := locatedTransaction("Coffee")
	transactions := &fakeTransactions{
		listLocated: func(context.Context, uuid.UUID, repository.LocatedTransactionFilter, int) ([]domain.LocatedTransaction, error) {
			return []domain.LocatedTransaction{located}, nil
		},
	}
	api := newAPI(t, newUser(), handler.NewTransactionHandler(transactions, nil, nil))

	rec := api.Get("/api/transactions/locations")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	body := decode[struct {
		Items     []map[string]any `json:"items"`
		Truncated bool             `json:"truncated"`
	}](t, rec)

	if len(body.Items) != 1 || body.Truncated {
		t.Fatalf("body = %+v, want one untruncated item", body)
	}

	want := map[string]any{
		"id":        located.ID.String(),
		"name":      "Coffee",
		"amount":    "-4.50",
		"latitude":  40.7128,
		"longitude": -74.006,
		"city":      "New York",
		"region":    "NY",
		"address":   nil,
		"country":   nil,
	}

	for key, value := range want {
		if got := body.Items[0][key]; got != value {
			t.Errorf("%s = %#v, want %#v", key, got, value)
		}
	}
}

func TestTransactionLocationsWindow(t *testing.T) {
	tests := []struct {
		name  string
		query string
		days  *int
	}{
		{name: "defaults to 30 days", query: "", days: new(30)},
		{name: "uses days", query: "?days=7", days: new(7)},
		{name: "all ignores days", query: "?all=true&days=7", days: nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got repository.LocatedTransactionFilter

			transactions := &fakeTransactions{
				listLocated: func(_ context.Context, _ uuid.UUID, filter repository.LocatedTransactionFilter, _ int) ([]domain.LocatedTransaction, error) {
					got = filter

					return nil, nil
				},
			}
			api := newAPI(t, newUser(), handler.NewTransactionHandler(transactions, nil, nil))

			rec := api.Get("/api/transactions/locations" + tc.query)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d; body %s", rec.Code, rec.Body.String())
			}

			if !equalDays(got.Days, tc.days) {
				t.Errorf("days = %s, want %s", formatDays(got.Days), formatDays(tc.days))
			}
		})
	}
}

func TestTransactionLocationsTruncates(t *testing.T) {
	var gotLimit int

	transactions := &fakeTransactions{
		listLocated: func(_ context.Context, _ uuid.UUID, _ repository.LocatedTransactionFilter, limit int) ([]domain.LocatedTransaction, error) {
			gotLimit = limit
			items := make([]domain.LocatedTransaction, limit)

			for i := range items {
				items[i] = locatedTransaction("Coffee")
			}

			return items, nil
		},
	}
	api := newAPI(t, newUser(), handler.NewTransactionHandler(transactions, nil, nil))

	rec := api.Get("/api/transactions/locations?all=true")

	body := decode[struct {
		Items     []map[string]any `json:"items"`
		Truncated bool             `json:"truncated"`
	}](t, rec)

	if !body.Truncated || len(body.Items) != gotLimit-1 {
		t.Errorf("items = %d truncated = %v, want %d and true", len(body.Items), body.Truncated, gotLimit-1)
	}
}
