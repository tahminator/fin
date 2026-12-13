package service

import (
	"context"
	"errors"
	"slices"
	"testing"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/metrics"
	"github.com/tahminator/fin/internal/provider"
)

var errBudgetCheck = errors.New("budget check failed")

type budgetCheckRun struct {
	name string
	run  func(f *connectionFixture, ctx context.Context) error
}

func budgetCheckRuns() []budgetCheckRun {
	return []budgetCheckRun{
		{
			name: "link",
			run: func(f *connectionFixture, ctx context.Context) error {
				f.provider.exchange = func(context.Context, domain.Credential, string) (provider.LinkedItem, error) {
					return provider.LinkedItem{ExternalID: "item-1", AccessToken: testProviderToken}, nil
				}
				f.connections.create = func(_ context.Context, connection domain.Connection) (domain.Connection, error) {
					f.connection.AccessTokenCiphertext = connection.AccessTokenCiphertext

					return f.connection, nil
				}

				_, err := f.service.Link(ctx, f.userID, "public-token")

				return err
			},
		},
		{
			name: "sync one",
			run: func(f *connectionFixture, ctx context.Context) error {
				_, err := f.service.SyncOne(ctx, f.userID, f.connection.ID)

				return err
			},
		},
		{
			name: "scheduled sync",
			run: func(f *connectionFixture, ctx context.Context) error {
				return f.service.Sync(ctx, f.userID, f.connection.ID, metrics.SyncTriggerScheduled)
			},
		},
		{
			name: "mcp sync",
			run: func(f *connectionFixture, ctx context.Context) error {
				return f.service.Sync(ctx, f.userID, f.connection.ID, metrics.SyncTriggerMCP)
			},
		},
		{
			name: "complete reauth",
			run: func(f *connectionFixture, ctx context.Context) error {
				f.connection.Status = domain.ConnectionStatusNeedsReauth

				_, err := f.service.CompleteReauth(ctx, f.userID, f.connection.ID)

				return err
			},
		},
		{
			name: "complete account selection",
			run: func(f *connectionFixture, ctx context.Context) error {
				_, err := f.service.CompleteAccountSelection(ctx, f.userID, f.connection.ID)

				return err
			},
		},
		{
			name: "sync all",
			run: func(f *connectionFixture, ctx context.Context) error {
				f.connections.listByUserAndStatus = func(context.Context, uuid.UUID, domain.ConnectionStatus, int, int) ([]domain.Connection, int, error) {
					return []domain.Connection{f.connection}, 1, nil
				}

				summary, err := f.service.SyncAll(ctx, f.userID, metrics.SyncTriggerManual)
				if err == nil && summary.Synced != 1 {
					return errors.New("connection not counted as synced")
				}

				return err
			},
		},
	}
}

func TestBudgetsAreCheckedAfterEverySuccessfulSync(t *testing.T) {
	for _, tt := range budgetCheckRuns() {
		t.Run(tt.name, func(t *testing.T) {
			f := newConnectionFixture(t)

			if err := tt.run(f, t.Context()); err != nil {
				t.Fatalf("run: %v", err)
			}

			if !slices.Equal(f.budgetChecks, []uuid.UUID{f.userID}) {
				t.Errorf("budget checks = %v, want one for %v", f.budgetChecks, f.userID)
			}

			if f.placeWakes != 1 {
				t.Errorf("place wakes = %d, want one so new places are geocoded right away", f.placeWakes)
			}
		})
	}
}

func TestBudgetsAreNotCheckedAfterFailedSync(t *testing.T) {
	failures := []struct {
		name  string
		setup func(f *connectionFixture)
	}{
		{
			name: "provider error",
			setup: func(f *connectionFixture) {
				f.provider.accounts = func(context.Context, domain.Credential, string) ([]provider.Account, error) {
					return nil, errProviderDown
				}
			},
		},
		{
			name: "reauth required",
			setup: func(f *connectionFixture) {
				f.provider.accounts = func(context.Context, domain.Credential, string) ([]provider.Account, error) {
					return nil, domain.ErrReauthRequired
				}
			},
		},
	}

	for _, failure := range failures {
		for _, tt := range budgetCheckRuns() {
			t.Run(failure.name+" "+tt.name, func(t *testing.T) {
				f := newConnectionFixture(t)

				failure.setup(f)
				_ = tt.run(f, t.Context())

				if len(f.budgetChecks) != 0 {
					t.Errorf("budget checks = %v, want none", f.budgetChecks)
				}

				if f.placeWakes != 0 {
					t.Errorf("place wakes = %d, want none", f.placeWakes)
				}
			})
		}
	}
}

func TestBudgetsAreNotCheckedWhenSyncDoesNotRun(t *testing.T) {
	tests := []struct {
		name string
		run  func(f *connectionFixture, ctx context.Context)
	}{
		{
			name: "missing connection",
			run: func(f *connectionFixture, ctx context.Context) {
				_ = f.service.Sync(ctx, f.userID, uuid.New(), metrics.SyncTriggerManual)
			},
		},
		{
			name: "throttled manual sync",
			run: func(f *connectionFixture, ctx context.Context) {
				withCooldown(f).refuse = true

				_, _ = f.service.SyncOne(ctx, f.userID, f.connection.ID)
			},
		},
		{
			name: "throttled mcp sync",
			run: func(f *connectionFixture, ctx context.Context) {
				withCooldown(f).refuse = true

				_ = f.service.Sync(ctx, f.userID, f.connection.ID, metrics.SyncTriggerMCP)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newConnectionFixture(t)

			tt.run(f, t.Context())

			if len(f.budgetChecks) != 0 {
				t.Errorf("budget checks = %v, want none", f.budgetChecks)
			}
		})
	}
}

func TestBudgetCheckFailureDoesNotChangeSyncOutcome(t *testing.T) {
	for _, tt := range budgetCheckRuns() {
		t.Run(tt.name, func(t *testing.T) {
			f := newConnectionFixture(t)
			f.budgetCheckErr = errBudgetCheck

			if err := tt.run(f, t.Context()); err != nil {
				t.Fatalf("run error = %v, want nil", err)
			}

			if len(f.recorder.calls) != 1 || f.recorder.calls[0].outcome != metrics.SyncOutcomeSuccess {
				t.Errorf("ConnectionSynced calls = %+v, want one success", f.recorder.calls)
			}

			if len(f.budgetChecks) != 1 {
				t.Errorf("budget checks = %v, want one", f.budgetChecks)
			}
		})
	}
}
