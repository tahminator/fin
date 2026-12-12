package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/metrics"
	"github.com/tahminator/fin/internal/repository"
)

const (
	pushTestDelay   = 10 * time.Second
	pushTestTimeout = 30 * time.Second
)

var (
	pushTestLimit = domain.RateLimit{Scope: domain.RateLimitScopePushTest, Max: 1, Window: time.Minute}

	pushTestMessage = domain.PushMessage{Title: "fin", Body: "Test notification", Tag: "test", URL: "/budgets"}
)

type PushSender interface {
	Send(ctx context.Context, subscription domain.PushSubscription, payload []byte) error
}

type PushConfig struct {
	Enabled   bool
	PublicKey string
}

type PushService struct {
	subscriptions repository.PushSubscriptionRepository
	sender        PushSender
	config        PushConfig
	limiter       *RateLimiter
	recorder      metrics.Recorder
	now           func() time.Time
	after         func(time.Duration) <-chan time.Time
}

func NewPushService(
	subscriptions repository.PushSubscriptionRepository,
	sender PushSender,
	config PushConfig,
	limiter *RateLimiter,
	recorder metrics.Recorder,
) *PushService {
	return &PushService{
		subscriptions: subscriptions,
		sender:        sender,
		config:        config,
		limiter:       limiter,
		recorder:      recorder,
		now:           time.Now,
		after:         time.After,
	}
}

type pushPayload struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Tag   string `json:"tag"`
	URL   string `json:"url"`
}

func (s *PushService) Enabled() bool {
	return s.config.Enabled
}

func (s *PushService) PublicKey() string {
	return s.config.PublicKey
}

func (s *PushService) Subscribe(ctx context.Context, userID uuid.UUID, subscription domain.PushSubscription) error {
	if !s.config.Enabled {
		return fmt.Errorf("%w: push notifications are not configured", domain.ErrConflict)
	}

	if err := s.subscriptions.Upsert(ctx, userID, subscription); err != nil {
		return fmt.Errorf("save push subscription: %w", err)
	}

	return nil
}

func (s *PushService) Unsubscribe(ctx context.Context, userID uuid.UUID, endpoint string) error {
	if err := s.subscriptions.Delete(ctx, userID, endpoint); err != nil {
		return fmt.Errorf("delete push subscription: %w", err)
	}

	return nil
}

func (s *PushService) SendToUser(ctx context.Context, userID uuid.UUID, message domain.PushMessage) error {
	if !s.config.Enabled {
		return nil
	}

	subscriptions, err := s.subscriptions.ListByUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("list push subscriptions: %w", err)
	}

	payload, err := json.Marshal(pushPayload{Title: message.Title, Body: message.Body, Tag: message.Tag, URL: message.URL})
	if err != nil {
		return fmt.Errorf("encode push payload: %w", err)
	}

	for _, subscription := range subscriptions {
		s.recorder.PushSent(s.deliver(ctx, subscription, payload))
	}

	return nil
}

func (s *PushService) deliver(ctx context.Context, subscription domain.PushSubscription, payload []byte) metrics.PushOutcome {
	err := s.sender.Send(ctx, subscription, payload)

	switch {
	case errors.Is(err, domain.ErrPushGone):
		if deleteErr := s.subscriptions.DeleteByEndpoint(ctx, subscription.Endpoint); deleteErr != nil {
			slog.WarnContext(ctx, "delete gone push subscription", "subscription_id", subscription.ID, "err", deleteErr)
		}

		return metrics.PushOutcomeGone
	case err != nil:
		slog.WarnContext(ctx, "send push", "subscription_id", subscription.ID, "err", err)

		return metrics.PushOutcomeError
	}

	if markErr := s.subscriptions.MarkSuccess(ctx, subscription.ID, s.now()); markErr != nil {
		slog.WarnContext(ctx, "mark push subscription success", "subscription_id", subscription.ID, "err", markErr)
	}

	return metrics.PushOutcomeSuccess
}

func (s *PushService) ScheduleTest(ctx context.Context, userID uuid.UUID) (time.Time, error) {
	if !s.config.Enabled {
		return time.Time{}, fmt.Errorf("%w: push notifications are not configured", domain.ErrConflict)
	}

	subscriptions, err := s.subscriptions.ListByUser(ctx, userID)
	if err != nil {
		return time.Time{}, fmt.Errorf("list push subscriptions: %w", err)
	}

	if len(subscriptions) == 0 {
		return time.Time{}, fmt.Errorf("%w: no device has alerts turned on", domain.ErrConflict)
	}

	decision, err := s.limiter.Allow(ctx, pushTestLimit, userID.String())
	if err != nil {
		return time.Time{}, fmt.Errorf("check push test cooldown: %w", err)
	}

	if !decision.Allowed {
		return time.Time{}, &domain.ThrottledError{RetryAfter: decision.RetryAfter}
	}

	sendAt := s.now().Add(pushTestDelay)

	go s.sendTest(context.WithoutCancel(ctx), userID)

	return sendAt, nil
}

func (s *PushService) sendTest(ctx context.Context, userID uuid.UUID) {
	<-s.after(pushTestDelay)

	ctx, cancel := context.WithTimeout(ctx, pushTestTimeout)
	defer cancel()

	if err := s.SendToUser(ctx, userID, pushTestMessage); err != nil {
		slog.WarnContext(ctx, "send test push", "err", err)
	}
}
