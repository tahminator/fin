package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/provider"
	"github.com/tahminator/fin/internal/repository"
)

type keyStore struct {
	repository.CredentialRepository
	current *domain.Credential
	saved   []domain.Credential
}

func (s *keyStore) Find(_ context.Context, _ uuid.UUID, _ domain.Provider) (domain.Credential, error) {
	if s.current == nil {
		return domain.Credential{}, domain.ErrNotFound
	}

	return *s.current, nil
}

func (s *keyStore) Upsert(_ context.Context, credential domain.Credential) error {
	s.saved = append(s.saved, credential)

	return nil
}

type linkedBanks struct {
	repository.ConnectionRepository
	total int
}

func (l linkedBanks) ListByUser(context.Context, uuid.UUID, int, int) ([]domain.Connection, int, error) {
	return nil, l.total, nil
}

type keyVerifier struct {
	provider.Provider
	err      error
	verified []domain.Credential
}

func (v *keyVerifier) VerifyKeys(_ context.Context, creds domain.Credential, _, redirectURI string) error {
	if redirectURI != testRedirectURI {
		return fmt.Errorf("redirect URI %q", redirectURI)
	}

	v.verified = append(v.verified, creds)

	return v.err
}

func sandboxPlaidKeys(userID uuid.UUID, clientID string) *domain.Credential {
	return &domain.Credential{
		UserID:      userID,
		Provider:    domain.ProviderPlaid,
		Environment: domain.ProviderEnvironmentSandbox,
		ClientID:    clientID,
		Secret:      "old-secret",
	}
}

func TestSavePlaidKeys(t *testing.T) {
	userID := uuid.New()
	rejected := fmt.Errorf("%w: Plaid rejected these keys: invalid client_id or secret provided", domain.ErrInvalidKeys)

	tests := []struct {
		name         string
		current      *domain.Credential
		linkedBanks  int
		keys         PlaidKeys
		verifyErr    error
		wantErr      error
		wantVerified bool
	}{
		{
			name:         "first keys are verified then stored trimmed",
			keys:         PlaidKeys{Environment: domain.ProviderEnvironmentSandbox, ClientID: " client-1 ", Secret: " secret\n"},
			wantVerified: true,
		},
		{
			name:         "rotating the secret is allowed while banks are linked",
			current:      sandboxPlaidKeys(userID, "client-1"),
			linkedBanks:  2,
			keys:         PlaidKeys{Environment: domain.ProviderEnvironmentSandbox, ClientID: "client-1", Secret: "secret"},
			wantVerified: true,
		},
		{
			name:        "switching client while banks are linked is a conflict",
			current:     sandboxPlaidKeys(userID, "client-1"),
			linkedBanks: 1,
			keys:        PlaidKeys{Environment: domain.ProviderEnvironmentSandbox, ClientID: "client-2", Secret: "secret"},
			wantErr:     domain.ErrConflict,
		},
		{
			name:        "switching environment while banks are linked is a conflict",
			current:     sandboxPlaidKeys(userID, "client-1"),
			linkedBanks: 1,
			keys:        PlaidKeys{Environment: domain.ProviderEnvironmentProduction, ClientID: "client-1", Secret: "secret"},
			wantErr:     domain.ErrConflict,
		},
		{
			name:         "switching client without linked banks is allowed",
			current:      sandboxPlaidKeys(userID, "client-0"),
			keys:         PlaidKeys{Environment: domain.ProviderEnvironmentProduction, ClientID: "client-1", Secret: "secret"},
			wantVerified: true,
		},
		{
			name:         "keys plaid rejects are not stored",
			keys:         PlaidKeys{Environment: domain.ProviderEnvironmentSandbox, ClientID: "client-1", Secret: "wrong"},
			verifyErr:    rejected,
			wantErr:      domain.ErrInvalidKeys,
			wantVerified: true,
		},
		{
			name:    "blank keys are rejected before calling plaid",
			keys:    PlaidKeys{Environment: domain.ProviderEnvironmentSandbox, ClientID: "  ", Secret: "secret"},
			wantErr: domain.ErrInvalidKeys,
		},
		{
			name:    "unknown environment is rejected before calling plaid",
			keys:    PlaidKeys{Environment: "development", ClientID: "client-1", Secret: "secret"},
			wantErr: domain.ErrInvalidKeys,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &keyStore{current: tt.current}
			verifier := &keyVerifier{err: tt.verifyErr}
			svc := NewCredentialService(store, linkedBanks{total: tt.linkedBanks}, verifier, nil, testRedirectURI)

			err := svc.SavePlaid(t.Context(), userID, tt.keys)

			if !errors.Is(err, tt.wantErr) || (tt.wantErr == nil && err != nil) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if got := len(verifier.verified) == 1; got != tt.wantVerified {
				t.Fatalf("verified = %v, want %v", verifier.verified, tt.wantVerified)
			}

			if tt.wantErr != nil {
				if len(store.saved) != 0 {
					t.Fatalf("stored %+v after error", store.saved)
				}

				return
			}

			want := domain.Credential{
				UserID:      userID,
				Provider:    domain.ProviderPlaid,
				Environment: tt.keys.Environment,
				ClientID:    "client-1",
				Secret:      "secret",
			}

			if len(store.saved) != 1 || store.saved[0] != want || verifier.verified[0] != want {
				t.Fatalf("stored %+v verified %+v, want %+v", store.saved, verifier.verified, want)
			}
		})
	}
}

func TestSaveAlpacaKeys(t *testing.T) {
	userID := uuid.New()

	tests := []struct {
		name      string
		verifyErr error
		wantErr   error
	}{
		{name: "verified keys are stored as production alpaca keys"},
		{name: "rejected keys are not stored", verifyErr: fmt.Errorf("%w: Alpaca rejected these keys", domain.ErrInvalidKeys), wantErr: domain.ErrInvalidKeys},
		{name: "outage is not stored", verifyErr: fmt.Errorf("%w: status 500", domain.ErrUnavailable), wantErr: domain.ErrUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &keyStore{}

			var verified []domain.Credential

			market := &fakeMarket{verifyKeys: func(_ context.Context, creds domain.Credential) error {
				verified = append(verified, creds)

				return tt.verifyErr
			}}
			svc := NewCredentialService(store, linkedBanks{}, nil, market, testRedirectURI)

			err := svc.SaveAlpaca(t.Context(), userID, AlpacaKeys{KeyID: " PK123 ", SecretKey: "s3cret "})

			if !errors.Is(err, tt.wantErr) || (tt.wantErr == nil && err != nil) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			want := domain.Credential{
				UserID:      userID,
				Provider:    domain.ProviderAlpaca,
				Environment: domain.ProviderEnvironmentProduction,
				ClientID:    "PK123",
				Secret:      "s3cret",
			}

			if len(verified) != 1 || verified[0] != want {
				t.Fatalf("verified %+v, want %+v", verified, want)
			}

			wantStored := 1
			if tt.wantErr != nil {
				wantStored = 0
			}

			if len(store.saved) != wantStored {
				t.Fatalf("stored %+v, want %d rows", store.saved, wantStored)
			}
		})
	}
}
