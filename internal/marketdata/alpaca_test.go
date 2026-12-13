package marketdata_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/marketdata"
)

var testCreds = domain.Credential{Provider: domain.ProviderAlpaca, ClientID: "key-id", Secret: "secret-key"}

func newAlpaca(t *testing.T, handler http.HandlerFunc) *marketdata.Alpaca {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	baseURL, err := url.Parse(server.URL)
	if err != nil {
		t.Fatalf("parse server URL: %v", err)
	}

	return marketdata.NewAlpacaAt(server.Client(), baseURL)
}

func TestBarsFollowsPagesAndSendsCredentials(t *testing.T) {
	var queries []url.Values

	alpaca := newAlpaca(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/stocks/bars" {
			t.Errorf("path = %s, want /v2/stocks/bars", r.URL.Path)
		}

		if r.Header.Get("APCA-API-KEY-ID") != "key-id" || r.Header.Get("APCA-API-SECRET-KEY") != "secret-key" {
			t.Errorf("missing Alpaca credentials in headers %v", r.Header)
		}

		if r.URL.Query().Get("feed") != "sip" {
			_, _ = w.Write([]byte(`{"bars":{},"next_page_token":null}`))

			return
		}

		queries = append(queries, r.URL.Query())

		if r.URL.Query().Get("page_token") == "" {
			_, _ = w.Write([]byte(`{"bars":{"AAPL":[{"t":"2026-11-20T15:00:00Z","c":190.12}]},"next_page_token":"next"}`))

			return
		}

		_, _ = w.Write([]byte(`{"bars":{"AAPL":[{"t":"2026-11-20T15:01:00Z","c":190.5}],"MSFT":[{"t":"2026-11-20T15:01:00Z","c":410}]},"next_page_token":null}`))
	})

	start := time.Date(2026, 11, 20, 14, 0, 0, 0, time.UTC)
	end := start.Add(2 * time.Hour)

	bars, err := alpaca.Bars(t.Context(), testCreds, []string{"AAPL", "MSFT"}, marketdata.TimeframeMinute, start, end)
	if err != nil {
		t.Fatalf("Bars: %v", err)
	}

	if len(queries) != 2 || queries[1].Get("page_token") != "next" {
		t.Fatalf("queries = %v, want a second page request with page_token=next", queries)
	}

	first := queries[0]
	if first.Get("symbols") != "AAPL,MSFT" || first.Get("timeframe") != "1Min" || first.Get("feed") != "sip" || first.Get("start") != "2026-11-20T14:00:00Z" || first.Get("end") != "2026-11-20T16:00:00Z" {
		t.Errorf("first query = %v", first)
	}

	if got := bars["AAPL"]; len(got) != 2 || got[0].Close != "190.12" || got[1].Close != "190.5" {
		t.Errorf("AAPL bars = %+v", got)
	}

	if got := bars["MSFT"]; len(got) != 1 || got[0].Close != "410" {
		t.Errorf("MSFT bars = %+v", got)
	}
}

func TestBarsMergesOvernightBars(t *testing.T) {
	alpaca := newAlpaca(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("feed") {
		case "sip":
			_, _ = w.Write([]byte(`{"bars":{"AAPL":[{"t":"2026-11-20T00:00:00Z","c":190},{"t":"2026-11-20T09:00:00Z","c":191}]},"next_page_token":null}`))
		case "boats":
			_, _ = w.Write([]byte(`{"bars":{"AAPL":[{"t":"2026-11-20T02:00:00Z","c":190.4},{"t":"2026-11-20T09:00:00Z","c":999}],"MSFT":[{"t":"2026-11-20T03:00:00Z","c":410}]},"next_page_token":null}`))
		default:
			t.Errorf("unexpected feed %q", r.URL.Query().Get("feed"))
		}
	})

	start := time.Date(2026, 11, 19, 20, 0, 0, 0, time.UTC)

	bars, err := alpaca.Bars(t.Context(), testCreds, []string{"AAPL", "MSFT"}, marketdata.TimeframeHour, start, start.Add(16*time.Hour))
	if err != nil {
		t.Fatalf("Bars: %v", err)
	}

	aapl := bars["AAPL"]
	if len(aapl) != 3 || aapl[0].Close != "190" || aapl[1].Close != "190.4" || aapl[2].Close != "191" {
		t.Errorf("AAPL bars = %+v, want SIP and overnight bars in time order with SIP winning ties", aapl)
	}

	if got := bars["MSFT"]; len(got) != 1 || got[0].Close != "410" {
		t.Errorf("MSFT bars = %+v", got)
	}
}

func TestBarsIgnoresOvernightFailures(t *testing.T) {
	alpaca := newAlpaca(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("feed") == "boats" {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"subscription does not permit querying recent BOATS data"}`))

			return
		}

		_, _ = w.Write([]byte(`{"bars":{"AAPL":[{"t":"2026-11-20T15:00:00Z","c":190}]},"next_page_token":null}`))
	})

	start := time.Date(2026, 11, 20, 14, 0, 0, 0, time.UTC)

	bars, err := alpaca.Bars(t.Context(), testCreds, []string{"AAPL"}, marketdata.TimeframeMinute, start, start.Add(time.Hour))
	if err != nil || len(bars["AAPL"]) != 1 {
		t.Fatalf("Bars = %+v, %v; want the SIP bars", bars, err)
	}
}

func TestDailyBarsSkipOvernight(t *testing.T) {
	alpaca := newAlpaca(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("feed") != "sip" {
			t.Errorf("daily bars requested feed %q", r.URL.Query().Get("feed"))
		}

		_, _ = w.Write([]byte(`{"bars":{},"next_page_token":null}`))
	})

	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)

	if _, err := alpaca.Bars(t.Context(), testCreds, []string{"AAPL"}, marketdata.TimeframeDay, start, start.AddDate(0, 0, 10)); err != nil {
		t.Fatalf("Bars: %v", err)
	}
}

func TestLatestTradesUsesNewestOfIEXAndOvernight(t *testing.T) {
	var feeds []string

	alpaca := newAlpaca(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/stocks/trades/latest" {
			t.Errorf("path = %s", r.URL.Path)
		}

		feeds = append(feeds, r.URL.Query().Get("feed"))

		if r.URL.Query().Get("feed") == "overnight" {
			_, _ = w.Write([]byte(`{"trades":{"AAPL":{"t":"2026-11-21T03:10:00Z","p":192.2},"MSFT":{"t":"2026-11-20T03:00:00Z","p":400}}}`))

			return
		}

		_, _ = w.Write([]byte(`{"trades":{"AAPL":{"t":"2026-11-20T21:59:59Z","p":191.01},"MSFT":{"t":"2026-11-20T21:00:00Z","p":410.5}}}`))
	})

	trades, err := alpaca.LatestTrades(t.Context(), testCreds, []string{"AAPL", "MSFT"})
	if err != nil {
		t.Fatalf("LatestTrades: %v", err)
	}

	if len(feeds) != 2 || feeds[0] != "iex" || feeds[1] != "overnight" {
		t.Errorf("feeds = %v, want iex then overnight", feeds)
	}

	if trades["AAPL"].Price != "192.2" || trades["MSFT"].Price != "410.5" {
		t.Errorf("trades = %+v, want the newest trade per symbol", trades)
	}
}

func TestLatestTradesIgnoresOvernightFailures(t *testing.T) {
	alpaca := newAlpaca(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("feed") == "overnight" {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"insufficient subscription"}`))

			return
		}

		_, _ = w.Write([]byte(`{"trades":{"AAPL":{"t":"2026-11-20T20:59:59Z","p":191.01}}}`))
	})

	trades, err := alpaca.LatestTrades(t.Context(), testCreds, []string{"AAPL"})
	if err != nil || trades["AAPL"].Price != "191.01" {
		t.Fatalf("LatestTrades = %+v, %v; want the IEX trade", trades, err)
	}
}

func TestErrorsAreUnavailable(t *testing.T) {
	alpaca := newAlpaca(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message":"forbidden"}`))
	})

	_, err := alpaca.LatestTrades(t.Context(), testCreds, []string{"AAPL"})
	if !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("error = %v, want ErrUnavailable", err)
	}
}

func TestVerifyKeys(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		wantErr error
	}{
		{name: "accepted keys", status: http.StatusOK},
		{name: "unauthorized keys are invalid", status: http.StatusUnauthorized, wantErr: domain.ErrInvalidKeys},
		{name: "forbidden keys are invalid", status: http.StatusForbidden, wantErr: domain.ErrInvalidKeys},
		{name: "server errors are an outage", status: http.StatusInternalServerError, wantErr: domain.ErrUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			alpaca := newAlpaca(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("APCA-API-KEY-ID") != testCreds.ClientID || r.URL.Query().Get("symbols") == "" || r.URL.Query().Get("feed") != "iex" {
					t.Errorf("request = %s?%s with key %q", r.URL.Path, r.URL.RawQuery, r.Header.Get("APCA-API-KEY-ID"))
				}

				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(`{"message":"nope","trades":{}}`))
			})

			err := alpaca.VerifyKeys(t.Context(), testCreds)

			if !errors.Is(err, tt.wantErr) || (tt.wantErr == nil && err != nil) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if errors.Is(err, domain.ErrInvalidKeys) && errors.Is(err, domain.ErrUnavailable) {
				t.Fatalf("err = %v is both invalid and unavailable", err)
			}
		})
	}
}

func TestNoSymbolsMakesNoRequest(t *testing.T) {
	alpaca := newAlpaca(t, func(http.ResponseWriter, *http.Request) {
		t.Error("request made without symbols")
	})

	bars, err := alpaca.Bars(t.Context(), testCreds, nil, marketdata.TimeframeDay, time.Now(), time.Now())
	if err != nil || len(bars) != 0 {
		t.Fatalf("Bars = %v, %v; want empty", bars, err)
	}
}
