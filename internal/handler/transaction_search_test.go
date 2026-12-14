package handler_test

import (
	"context"
	"net/http"
	"net/url"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/handler"
	"github.com/tahminator/fin/internal/repository"
)

func value[T any](pointer *T) any {
	if pointer == nil {
		return nil
	}

	return *pointer
}

func TestListTransactionsSearch(t *testing.T) {
	march := time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
	april := time.Date(2026, time.April, 30, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name   string
		query  url.Values
		search any
		amount any
		from   any
		to     any
		min    any
		max    any
	}{
		{name: "nothing", query: url.Values{}},
		{name: "text", query: url.Values{"search": {"  whole foods "}}, search: "whole foods"},
		{name: "dollar amount", query: url.Values{"search": {"$1,064.5"}}, search: "$1,064.5", amount: "1064.5"},
		{name: "plain number", query: url.Values{"search": {"64"}}, search: "64", amount: "64"},
		{name: "dates and range", query: url.Values{"from": {"2026-03-01"}, "to": {"2026-04-30"}, "minAmount": {"10"}, "maxAmount": {"99.99"}}, from: march, to: april, min: "10", max: "99.99"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got repository.TransactionFilter

			transactions := &fakeTransactions{
				listByUser: func(_ context.Context, _ uuid.UUID, filter repository.TransactionFilter, _, _ int) ([]domain.Transaction, int, error) {
					got = filter

					return nil, 0, nil
				},
			}

			rec := newAPI(t, newUser(), handler.NewTransactionHandler(transactions, nil, nil)).Get("/api/transactions?" + tt.query.Encode())
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d; body %s", rec.Code, rec.Body.String())
			}

			checks := []struct {
				field string
				got   any
				want  any
			}{
				{"search", value(got.Search), tt.search},
				{"search amount", value(got.SearchAmount), tt.amount},
				{"from", value(got.From), tt.from},
				{"to", value(got.To), tt.to},
				{"min amount", value(got.MinAmount), tt.min},
				{"max amount", value(got.MaxAmount), tt.max},
			}

			for _, check := range checks {
				if check.got != check.want {
					t.Errorf("%s = %v, want %v", check.field, check.got, check.want)
				}
			}
		})
	}
}

func TestListTransactionsSearchRejectsBadInput(t *testing.T) {
	for _, query := range []string{"from=yesterday", "to=2026-13-01", "minAmount=-5", "maxAmount=abc"} {
		t.Run(query, func(t *testing.T) {
			transactions := &fakeTransactions{
				listByUser: func(context.Context, uuid.UUID, repository.TransactionFilter, int, int) ([]domain.Transaction, int, error) {
					t.Fatal("repository called for invalid input")

					return nil, 0, nil
				},
			}

			if rec := newAPI(t, newUser(), handler.NewTransactionHandler(transactions, nil, nil)).Get("/api/transactions?" + query); rec.Code != http.StatusUnprocessableEntity {
				t.Errorf("status = %d, want 422", rec.Code)
			}
		})
	}
}
