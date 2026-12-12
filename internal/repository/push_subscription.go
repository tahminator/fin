package repository

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
)

type PushSubscriptionRepository interface {
	Upsert(ctx context.Context, userID uuid.UUID, subscription domain.PushSubscription) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.PushSubscription, error)
	Delete(ctx context.Context, userID uuid.UUID, endpoint string) error
	DeleteByEndpoint(ctx context.Context, endpoint string) error
	MarkSuccess(ctx context.Context, id uuid.UUID, at time.Time) error
}
