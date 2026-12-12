package push

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/SherClockHolmes/webpush-go"

	"github.com/tahminator/fin/internal/domain"
)

const (
	ttl      = 24 * time.Hour
	maxDrain = 64 << 10
)

type WebPush struct {
	client     *http.Client
	publicKey  string
	privateKey string
	subscriber string
}

func NewWebPush(client *http.Client, publicKey, privateKey, subject string) *WebPush {
	return &WebPush{
		client:     client,
		publicKey:  publicKey,
		privateKey: privateKey,
		subscriber: strings.TrimPrefix(subject, "mailto:"),
	}
}

func (w *WebPush) Send(ctx context.Context, subscription domain.PushSubscription, payload []byte) error {
	response, err := webpush.SendNotificationWithContext(ctx, payload, &webpush.Subscription{
		Endpoint: subscription.Endpoint,
		Keys: webpush.Keys{
			P256dh: subscription.P256DH,
			Auth:   subscription.Auth,
		},
	}, &webpush.Options{
		HTTPClient:      w.client,
		Subscriber:      w.subscriber,
		TTL:             int(ttl.Seconds()),
		Urgency:         webpush.UrgencyNormal,
		VAPIDPublicKey:  w.publicKey,
		VAPIDPrivateKey: w.privateKey,
	})
	if err != nil {
		return fmt.Errorf("send push: %w", err)
	}

	defer func() { _ = response.Body.Close() }()

	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, maxDrain))

	switch {
	case response.StatusCode == http.StatusNotFound || response.StatusCode == http.StatusGone:
		return fmt.Errorf("%w: push service returned %d", domain.ErrPushGone, response.StatusCode)
	case response.StatusCode < 200 || response.StatusCode > 299:
		return fmt.Errorf("push service returned %d", response.StatusCode)
	}

	return nil
}
