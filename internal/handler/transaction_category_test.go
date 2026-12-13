package handler_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/handler"
	"github.com/tahminator/fin/internal/repository"
	"github.com/tahminator/fin/internal/service"
)

type categoryTransactions struct {
	repository.TransactionRepository
	owner       uuid.UUID
	transaction domain.Transaction
	provider    *string
}

func (f *categoryTransactions) SetCategory(_ context.Context, userID, id uuid.UUID, category *string) error {
	if userID != f.owner || id != f.transaction.ID {
		return domain.ErrNotFound
	}

	f.transaction.CategoryEdited = category != nil
	f.transaction.Category = f.provider

	if category != nil {
		f.transaction.Category = category
	}

	return nil
}

func (f *categoryTransactions) Get(_ context.Context, userID, id uuid.UUID) (domain.Transaction, error) {
	if userID != f.owner || id != f.transaction.ID {
		return domain.Transaction{}, domain.ErrNotFound
	}

	return f.transaction, nil
}

type countingChecker struct {
	calls int
	err   error
}

func (c *countingChecker) Check(context.Context, uuid.UUID) error {
	c.calls++

	return c.err
}

func TestSetTransactionCategory(t *testing.T) {
	owner := newUser()
	food := "FOOD_AND_DRINK"

	newFixture := func(checkErr error) (*categoryTransactions, *countingChecker, *handler.TransactionHandler) {
		transactions := &categoryTransactions{
			owner:    owner.ID,
			provider: &food,
			transaction: domain.Transaction{
				ID:       uuid.New(),
				Amount:   "-60.0000",
				Name:     "Zelle payment to HEALTHY CHOICE GF LLC",
				Category: &food,
			},
		}
		checker := &countingChecker{err: checkErr}

		return transactions, checker, handler.NewTransactionHandler(transactions, service.NewTransactionService(transactions, checker), service.NewSubscriptionService(newSubscriptionStreams(owner.ID), transactions))
	}

	t.Run("change and reset", func(t *testing.T) {
		transactions, checker, h := newFixture(nil)
		api := newAPI(t, owner, h)
		path := "/api/transactions/" + transactions.transaction.ID.String() + "/category"

		rec := api.Put(path, map[string]any{"category": "TRANSFER_OUT"})
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d; body %s", rec.Code, rec.Body.String())
		}

		got := decode[handler.TransactionDetail](t, rec)
		if got.Category == nil || *got.Category != "TRANSFER_OUT" || !got.CategoryEdited {
			t.Errorf("after change = %+v, want an edited TRANSFER_OUT", got.Transaction)
		}

		rec = api.Put(path, map[string]any{"category": nil})
		got = decode[handler.TransactionDetail](t, rec)

		if got.Category == nil || *got.Category != food || got.CategoryEdited {
			t.Errorf("after reset = %+v, want the bank's FOOD_AND_DRINK", got.Transaction)
		}

		if checker.calls != 2 {
			t.Errorf("budget checks = %d, want 2", checker.calls)
		}
	})

	t.Run("budget check failure does not fail the change", func(t *testing.T) {
		transactions, _, h := newFixture(errors.New("database down"))
		rec := newAPI(t, owner, h).Put("/api/transactions/"+transactions.transaction.ID.String()+"/category", map[string]any{"category": "TRANSFER_OUT"})

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want 200; body %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("another user", func(t *testing.T) {
		transactions, checker, h := newFixture(nil)
		rec := newAPI(t, newUser(), h).Put("/api/transactions/"+transactions.transaction.ID.String()+"/category", map[string]any{"category": "TRANSFER_OUT"})

		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", rec.Code)
		}

		if checker.calls != 0 || transactions.transaction.CategoryEdited {
			t.Errorf("another user's request changed something: checks %d, edited %v", checker.calls, transactions.transaction.CategoryEdited)
		}
	})

	t.Run("unknown category", func(t *testing.T) {
		transactions, _, h := newFixture(nil)
		rec := newAPI(t, owner, h).Put("/api/transactions/"+transactions.transaction.ID.String()+"/category", map[string]any{"category": "PIZZA"})

		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("status = %d, want 422", rec.Code)
		}
	})
}
