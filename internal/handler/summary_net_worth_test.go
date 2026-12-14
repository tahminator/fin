package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"testing"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/handler"
)

func TestNetWorthGroupsDaysByCurrency(t *testing.T) {
	user := newUser()
	excludeID := uuid.New()

	summary := &fakeSummary{
		netWorth: func(_ context.Context, userID uuid.UUID, days *int, excludeAccountIDs []uuid.UUID, excludeAccountTypes []domain.AccountType) ([]domain.DailyNetWorth, error) {
			if userID != user.ID {
				t.Errorf("userID = %s, want %s", userID, user.ID)
			}

			if !equalDays(days, new(7)) {
				t.Errorf("days = %s, want 7", formatDays(days))
			}

			if !slices.Equal(excludeAccountIDs, []uuid.UUID{excludeID}) {
				t.Errorf("excludeAccountIDs = %v, want [%s]", excludeAccountIDs, excludeID)
			}

			if !slices.Equal(excludeAccountTypes, []domain.AccountType{domain.AccountTypeInvestment}) {
				t.Errorf("excludeAccountTypes = %v, want [investment]", excludeAccountTypes)
			}

			return []domain.DailyNetWorth{
				{Currency: "CAD", Day: day("2026-12-13"), Net: "40.0000"},
				{Currency: "USD", Day: day("2026-12-13"), Net: "1200.0000"},
				{Currency: "USD", Day: day("2026-12-14"), Net: "-50.5000"},
			}, nil
		},
	}
	api := newAPI(t, user, handler.NewSummaryHandler(summary))

	rec := api.Get("/api/summary/net-worth?days=7&excludeAccountType=investment&excludeAccountId=" + excludeID.String())

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	got := decode[handler.NetWorthHistory](t, rec)
	want := handler.NetWorthHistory{Currencies: []handler.CurrencyNetWorth{
		{Currency: "CAD", Days: []handler.NetWorthDay{{Date: "2026-12-13", Net: "40.0000"}}},
		{Currency: "USD", Days: []handler.NetWorthDay{
			{Date: "2026-12-13", Net: "1200.0000"},
			{Date: "2026-12-14", Net: "-50.5000"},
		}},
	}}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("net worth = %+v, want %+v", got, want)
	}
}

func TestNetWorthAllTimeWithoutSnapshotsIsEmptyList(t *testing.T) {
	summary := &fakeSummary{
		netWorth: func(_ context.Context, _ uuid.UUID, days *int, _ []uuid.UUID, _ []domain.AccountType) ([]domain.DailyNetWorth, error) {
			if days != nil {
				t.Errorf("days = %d, want all time", *days)
			}

			return nil, nil
		},
	}
	api := newAPI(t, newUser(), handler.NewSummaryHandler(summary))

	rec := api.Get("/api/summary/net-worth?all=true")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	got := decode[struct {
		Currencies json.RawMessage `json:"currencies"`
	}](t, rec)

	if string(got.Currencies) != "[]" {
		t.Errorf("currencies = %s, want []", got.Currencies)
	}
}
