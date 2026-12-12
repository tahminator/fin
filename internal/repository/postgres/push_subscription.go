package postgres

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/fin/internal/domain"
)

type PushSubscriptionRepository struct {
	pool *pgxpool.Pool
}

func NewPushSubscriptionRepository(pool *pgxpool.Pool) *PushSubscriptionRepository {
	return &PushSubscriptionRepository{pool: pool}
}

const upsertPushSubscription = `
INSERT INTO push_subscriptions (
    user_id,
    endpoint,
    p256dh,
    auth
)
VALUES ($1, $2, $3, $4)
ON CONFLICT (endpoint) DO UPDATE
SET user_id = EXCLUDED.user_id,
    p256dh  = EXCLUDED.p256dh,
    auth    = EXCLUDED.auth;
`

func (r *PushSubscriptionRepository) Upsert(ctx context.Context, userID uuid.UUID, subscription domain.PushSubscription) error {
	_, err := r.pool.Exec(ctx, upsertPushSubscription, userID, subscription.Endpoint, subscription.P256DH, subscription.Auth)
	if err != nil {
		return fmt.Errorf("upsert push subscription: %w", err)
	}

	return nil
}

const listPushSubscriptionsByUser = `
SELECT
    p.id,
    p.user_id,
    p.endpoint,
    p.p256dh,
    p.auth,
    p.created_at,
    p.last_success_at
FROM push_subscriptions AS p
WHERE p.user_id = $1
ORDER BY p.created_at, p.id;
`

func (r *PushSubscriptionRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.PushSubscription, error) {
	rows, err := r.pool.Query(ctx, listPushSubscriptionsByUser, userID)
	if err != nil {
		return nil, fmt.Errorf("query push subscriptions: %w", err)
	}

	subscriptions, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.PushSubscription])
	if err != nil {
		return nil, fmt.Errorf("collect push subscriptions: %w", err)
	}

	return subscriptions, nil
}

const deletePushSubscription = `
DELETE FROM push_subscriptions
WHERE user_id = $1
  AND endpoint = $2;
`

func (r *PushSubscriptionRepository) Delete(ctx context.Context, userID uuid.UUID, endpoint string) error {
	_, err := r.pool.Exec(ctx, deletePushSubscription, userID, endpoint)
	if err != nil {
		return fmt.Errorf("delete push subscription: %w", err)
	}

	return nil
}

const deletePushSubscriptionByEndpoint = `
DELETE FROM push_subscriptions
WHERE endpoint = $1;
`

func (r *PushSubscriptionRepository) DeleteByEndpoint(ctx context.Context, endpoint string) error {
	_, err := r.pool.Exec(ctx, deletePushSubscriptionByEndpoint, endpoint)
	if err != nil {
		return fmt.Errorf("delete push subscription by endpoint: %w", err)
	}

	return nil
}

const markPushSubscriptionSuccess = `
UPDATE push_subscriptions
SET last_success_at = $2
WHERE id = $1;
`

func (r *PushSubscriptionRepository) MarkSuccess(ctx context.Context, id uuid.UUID, at time.Time) error {
	_, err := r.pool.Exec(ctx, markPushSubscriptionSuccess, id, at)
	if err != nil {
		return fmt.Errorf("mark push subscription success: %w", err)
	}

	return nil
}
