package push_test

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/SherClockHolmes/webpush-go"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/push"
)

type received struct {
	ttl           string
	urgency       string
	authorization string
	encoding      string
}

func newSubscription(t *testing.T, endpoint string) domain.PushSubscription {
	t.Helper()

	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate subscription key: %v", err)
	}

	return domain.PushSubscription{
		Endpoint: endpoint,
		P256DH:   base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()),
		Auth:     base64.RawURLEncoding.EncodeToString([]byte(rand.Text())[:16]),
	}
}

func newSender(t *testing.T, client *http.Client, subject string) *push.WebPush {
	t.Helper()

	privateKey, publicKey, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatalf("generate VAPID keys: %v", err)
	}

	return push.NewWebPush(client, publicKey, privateKey, subject)
}

func pushService(t *testing.T, status int) (*httptest.Server, chan received) {
	t.Helper()

	requests := make(chan received, 1)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- received{
			ttl:           r.Header.Get("TTL"),
			urgency:       r.Header.Get("Urgency"),
			authorization: r.Header.Get("Authorization"),
			encoding:      r.Header.Get("Content-Encoding"),
		}

		w.WriteHeader(status)
	}))
	t.Cleanup(server.Close)

	return server, requests
}

func TestWebPushMapsStatus(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		wantErr  bool
		wantGone bool
	}{
		{name: "created", status: http.StatusCreated},
		{name: "ok", status: http.StatusOK},
		{name: "not found is gone", status: http.StatusNotFound, wantErr: true, wantGone: true},
		{name: "gone", status: http.StatusGone, wantErr: true, wantGone: true},
		{name: "too many requests", status: http.StatusTooManyRequests, wantErr: true},
		{name: "server error", status: http.StatusInternalServerError, wantErr: true},
		{name: "bad request", status: http.StatusBadRequest, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, _ := pushService(t, tt.status)
			sender := newSender(t, server.Client(), "mailto:ops@example.com")

			err := sender.Send(t.Context(), newSubscription(t, server.URL+"/push/abc"), []byte(`{"title":"fin"}`))

			if (err != nil) != tt.wantErr {
				t.Fatalf("Send error = %v, want error %v", err, tt.wantErr)
			}

			if errors.Is(err, domain.ErrPushGone) != tt.wantGone {
				t.Errorf("errors.Is(%v, ErrPushGone) = %v, want %v", err, !tt.wantGone, tt.wantGone)
			}

			if tt.wantErr && !strings.Contains(err.Error(), strconv.Itoa(tt.status)) {
				t.Errorf("error %q does not mention status %d", err, tt.status)
			}
		})
	}
}

func TestWebPushSendsVAPIDHeaders(t *testing.T) {
	tests := []struct {
		subject string
		wantSub string
	}{
		{subject: "mailto:ops@example.com", wantSub: "mailto:ops@example.com"},
		{subject: "https://fin.example.com", wantSub: "https://fin.example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.subject, func(t *testing.T) {
			server, requests := pushService(t, http.StatusCreated)
			sender := newSender(t, server.Client(), tt.subject)

			if err := sender.Send(t.Context(), newSubscription(t, server.URL), []byte("payload")); err != nil {
				t.Fatalf("Send: %v", err)
			}

			got := <-requests

			if got.ttl != "86400" || got.urgency != "normal" || got.encoding != "aes128gcm" {
				t.Errorf("TTL %q, Urgency %q, Content-Encoding %q; want 86400, normal, aes128gcm", got.ttl, got.urgency, got.encoding)
			}

			if sub := jwtSubject(t, got.authorization); sub != tt.wantSub {
				t.Errorf("VAPID sub = %q, want %q", sub, tt.wantSub)
			}
		})
	}
}

func jwtSubject(t *testing.T, authorization string) string {
	t.Helper()

	token, _, ok := strings.Cut(strings.TrimPrefix(authorization, "vapid t="), ",")
	if !ok {
		t.Fatalf("authorization %q is not a VAPID header", authorization)
	}

	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("token %q is not a JWT", token)
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("decode JWT payload: %v", err)
	}

	var claims struct {
		Sub string `json:"sub"`
	}

	if err := json.Unmarshal(payload, &claims); err != nil {
		t.Fatalf("unmarshal JWT claims: %v", err)
	}

	return claims.Sub
}
