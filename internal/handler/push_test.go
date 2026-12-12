package handler_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/handler"
	"github.com/tahminator/fin/internal/metrics"
	"github.com/tahminator/fin/internal/repository"
	"github.com/tahminator/fin/internal/service"
)

type fakePushSubscriptions struct {
	repository.PushSubscriptionRepository
	subscriptions []domain.PushSubscription
	upserted      map[uuid.UUID]domain.PushSubscription
}

func (f *fakePushSubscriptions) Upsert(_ context.Context, userID uuid.UUID, subscription domain.PushSubscription) error {
	f.upserted[userID] = subscription

	return nil
}

func (f *fakePushSubscriptions) ListByUser(context.Context, uuid.UUID) ([]domain.PushSubscription, error) {
	return f.subscriptions, nil
}

type silentSender struct{}

func (silentSender) Send(context.Context, domain.PushSubscription, []byte) error {
	return nil
}

type spentRateLimits struct {
	repository.RateLimitRepository
}

func (spentRateLimits) Hit(context.Context, domain.RateLimitScope, string, time.Duration) (domain.RateLimitHit, error) {
	return domain.RateLimitHit{Hits: 2, RetryAfter: 42 * time.Second}, nil
}

func (spentRateLimits) DeleteExpired(context.Context) error {
	return nil
}

func newPushHandler(enabled bool, subscriptions *fakePushSubscriptions) *handler.PushHandler {
	config := service.PushConfig{Enabled: enabled}

	if enabled {
		config.PublicKey = "BPublicKey"
	}

	pushService := service.NewPushService(subscriptions, silentSender{}, config, service.NewRateLimiter(spentRateLimits{}), metrics.Noop{})

	return handler.NewPushHandler(pushService)
}

const subscriptionBody = `{"endpoint":"https://push.example.com/abc","keys":{"p256dh":"BKey","auth":"secret"}}`

func TestPushConfig(t *testing.T) {
	tests := []struct {
		name    string
		enabled bool
		wantKey any
	}{
		{name: "enabled exposes the public key", enabled: true, wantKey: "BPublicKey"},
		{name: "disabled has a null key", enabled: false, wantKey: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := newAPI(t, newUser(), newPushHandler(tt.enabled, &fakePushSubscriptions{}))

			rec := api.Get("/api/push/config")
			body := decode[map[string]any](t, rec)

			key, hasKey := body["publicKey"]
			if rec.Code != http.StatusOK || body["enabled"] != tt.enabled || !hasKey || key != tt.wantKey {
				t.Errorf("status %d body %s, want 200 with enabled %v and publicKey %v", rec.Code, rec.Body.String(), tt.enabled, tt.wantKey)
			}
		})
	}
}

func TestPushSubscribeStoresForSignedInUser(t *testing.T) {
	user := newUser()
	subscriptions := &fakePushSubscriptions{upserted: map[uuid.UUID]domain.PushSubscription{}}
	api := newAPI(t, user, newPushHandler(true, subscriptions))

	rec := api.Put("/api/push/subscriptions", strings.NewReader(subscriptionBody))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, http.StatusNoContent, rec.Body.String())
	}

	want := domain.PushSubscription{Endpoint: "https://push.example.com/abc", P256DH: "BKey", Auth: "secret"}

	if got, ok := subscriptions.upserted[user.ID]; !ok || len(subscriptions.upserted) != 1 || got != want {
		t.Errorf("upserted = %+v, want %+v for %s", subscriptions.upserted, want, user.ID)
	}
}

func TestPushSubscribeRejectsNonHTTPSEndpoint(t *testing.T) {
	subscriptions := &fakePushSubscriptions{upserted: map[uuid.UUID]domain.PushSubscription{}}
	api := newAPI(t, newUser(), newPushHandler(true, subscriptions))

	rec := api.Put("/api/push/subscriptions", strings.NewReader(`{"endpoint":"http://10.0.0.1/abc","keys":{"p256dh":"BKey","auth":"secret"}}`))

	if rec.Code != http.StatusUnprocessableEntity || len(subscriptions.upserted) != 0 {
		t.Errorf("status = %d, upserted %d; want %d and nothing stored", rec.Code, len(subscriptions.upserted), http.StatusUnprocessableEntity)
	}
}

func TestPushConflicts(t *testing.T) {
	subscribed := []domain.PushSubscription{{Endpoint: "https://push.example.com/abc"}}

	tests := []struct {
		name          string
		enabled       bool
		subscriptions []domain.PushSubscription
		method        string
		path          string
		body          string
	}{
		{name: "subscribe while disabled", method: http.MethodPut, path: "/api/push/subscriptions", body: subscriptionBody, subscriptions: subscribed},
		{name: "test while disabled", method: http.MethodPost, path: "/api/push/test", subscriptions: subscribed},
		{name: "test without subscriptions", enabled: true, method: http.MethodPost, path: "/api/push/test"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			subscriptions := &fakePushSubscriptions{subscriptions: tt.subscriptions, upserted: map[uuid.UUID]domain.PushSubscription{}}
			api := newAPI(t, newUser(), newPushHandler(tt.enabled, subscriptions))

			args := []any{}

			if tt.body != "" {
				args = append(args, strings.NewReader(tt.body))
			}

			rec := api.Do(tt.method, tt.path, args...)

			if rec.Code != http.StatusConflict || len(subscriptions.upserted) != 0 {
				t.Errorf("status = %d, upserted %d; want %d and nothing stored; body %s", rec.Code, len(subscriptions.upserted), http.StatusConflict, rec.Body.String())
			}
		})
	}
}

func TestPushTestInsideCooldownIsTooManyRequests(t *testing.T) {
	subscriptions := &fakePushSubscriptions{subscriptions: []domain.PushSubscription{{Endpoint: "https://push.example.com/abc"}}}
	api := newAPI(t, newUser(), newPushHandler(true, subscriptions))

	rec := api.Post("/api/push/test")

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, http.StatusTooManyRequests, rec.Body.String())
	}

	if got := rec.Header().Get("Retry-After"); got != "42" {
		t.Errorf("Retry-After = %q, want %q", got, "42")
	}

	if !strings.Contains(rec.Body.String(), "A test notification was sent recently. Try again in 42 seconds.") {
		t.Errorf("body %s does not explain the cooldown", rec.Body.String())
	}
}
