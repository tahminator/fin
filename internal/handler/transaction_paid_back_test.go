package handler_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/handler"
	"github.com/tahminator/fin/internal/service"
)

func (f *categoryTransactions) SetExcluded(_ context.Context, userID, id uuid.UUID, excluded bool) error {
	if userID != f.owner || id != f.transaction.ID {
		return domain.ErrNotFound
	}

	f.transaction.Excluded = excluded

	return nil
}

func (f *categoryTransactions) SetNote(_ context.Context, userID, id uuid.UUID, note *string) error {
	if userID != f.owner || id != f.transaction.ID {
		return domain.ErrNotFound
	}

	f.transaction.Note = note

	return nil
}

func TestPaidBackTransaction(t *testing.T) {
	owner := newUser()
	food := "FOOD_AND_DRINK"

	newFixture := func() (*categoryTransactions, *countingChecker, *handler.TransactionHandler) {
		transactions := &categoryTransactions{
			owner: owner.ID,
			transaction: domain.Transaction{
				ID:       uuid.New(),
				Amount:   "-13.1200",
				Name:     "McDonald's",
				Category: &food,
			},
		}
		checker := &countingChecker{}

		return transactions, checker, handler.NewTransactionHandler(transactions, service.NewTransactionService(transactions, checker), service.NewSubscriptionService(newSubscriptionStreams(owner.ID), transactions))
	}

	t.Run("exclude and count again", func(t *testing.T) {
		transactions, checker, h := newFixture()
		api := newAPI(t, owner, h)
		path := "/api/transactions/" + transactions.transaction.ID.String() + "/excluded"

		got := decode[handler.TransactionDetail](t, api.Put(path, map[string]any{"excluded": true}))
		if !got.Excluded {
			t.Errorf("after excluding = %+v, want excluded", got.Transaction)
		}

		got = decode[handler.TransactionDetail](t, api.Put(path, map[string]any{"excluded": false}))
		if got.Excluded {
			t.Errorf("after counting again = %+v, want counted", got.Transaction)
		}

		if checker.calls != 2 {
			t.Errorf("budget checks = %d, want 2", checker.calls)
		}
	})

	t.Run("note is trimmed and blank removes it", func(t *testing.T) {
		transactions, _, h := newFixture()
		api := newAPI(t, owner, h)
		path := "/api/transactions/" + transactions.transaction.ID.String() + "/note"

		got := decode[handler.TransactionDetail](t, api.Put(path, map[string]any{"note": "  Sam paid me back  "}))
		if got.Note == nil || *got.Note != "Sam paid me back" {
			t.Errorf("note = %v, want the trimmed note", got.Note)
		}

		got = decode[handler.TransactionDetail](t, api.Put(path, map[string]any{"note": "   "}))
		if got.Note != nil {
			t.Errorf("note = %q, want none", *got.Note)
		}
	})

	t.Run("note too long", func(t *testing.T) {
		transactions, _, h := newFixture()
		rec := newAPI(t, owner, h).Put("/api/transactions/"+transactions.transaction.ID.String()+"/note", map[string]any{"note": strings.Repeat("a", 501)})

		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("status = %d, want 422", rec.Code)
		}
	})

	t.Run("another user", func(t *testing.T) {
		transactions, checker, h := newFixture()
		api := newAPI(t, newUser(), h)
		id := transactions.transaction.ID.String()

		for path, body := range map[string]map[string]any{
			"/api/transactions/" + id + "/excluded": {"excluded": true},
			"/api/transactions/" + id + "/note":     {"note": "mine"},
		} {
			if rec := api.Put(path, body); rec.Code != http.StatusNotFound {
				t.Errorf("%s status = %d, want 404", path, rec.Code)
			}
		}

		if checker.calls != 0 || transactions.transaction.Excluded || transactions.transaction.Note != nil {
			t.Errorf("another user's request changed something: %+v", transactions.transaction)
		}
	})
}
