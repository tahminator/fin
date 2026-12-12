package handler_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/handler"
	"github.com/tahminator/fin/internal/provider"
	"github.com/tahminator/fin/internal/repository"
	"github.com/tahminator/fin/internal/service"
)

const testPlaidRedirectURI = "https://fin.example.com/connections/oauth"

type storedKeys struct {
	repository.CredentialRepository
	rows []domain.Credential
}

func (s *storedKeys) Find(_ context.Context, userID uuid.UUID, p domain.Provider) (domain.Credential, error) {
	for _, row := range s.rows {
		if row.UserID == userID && row.Provider == p {
			return row, nil
		}
	}

	return domain.Credential{}, domain.ErrNotFound
}

func (s *storedKeys) ListByUser(_ context.Context, userID uuid.UUID) ([]domain.Credential, error) {
	var rows []domain.Credential

	for _, row := range s.rows {
		if row.UserID == userID {
			rows = append(rows, row)
		}
	}

	return rows, nil
}

func (s *storedKeys) Upsert(_ context.Context, credential domain.Credential) error {
	s.rows = append(s.rows, credential)

	return nil
}

type plaidKeyChecker struct {
	provider.Provider
	err error
}

func (p plaidKeyChecker) VerifyKeys(context.Context, domain.Credential, string, string) error {
	return p.err
}

func TestProviderKeysStatusNeverExposesSecrets(t *testing.T) {
	user := newUser()
	keys := &storedKeys{rows: []domain.Credential{
		{UserID: user.ID, Provider: domain.ProviderPlaid, Environment: domain.ProviderEnvironmentSandbox, ClientID: "plaid-client", Secret: "plaid-secret"},
		{UserID: user.ID, Provider: domain.ProviderAlpaca, Environment: domain.ProviderEnvironmentProduction, ClientID: "alpaca-key-id", Secret: "alpaca-secret"},
		{UserID: uuid.New(), Provider: domain.ProviderPlaid, Environment: domain.ProviderEnvironmentProduction, ClientID: "someone-else", Secret: "other-secret"},
	}}
	svc := service.NewCredentialService(keys, nil, plaidKeyChecker{}, nil, testPlaidRedirectURI)
	api := newAPI(t, user, handler.NewProviderKeysHandler(keys, svc))

	rec := api.Get("/api/provider-keys")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body %s", rec.Code, rec.Body.String())
	}

	for _, secret := range []string{"plaid-secret", "alpaca-secret", "alpaca-key-id", "someone-else", "other-secret"} {
		if strings.Contains(rec.Body.String(), secret) {
			t.Errorf("body leaks %q: %s", secret, rec.Body.String())
		}
	}

	got := decode[handler.ProviderKeys](t, rec)

	if !got.Plaid.Configured || got.Plaid.ClientID == nil || *got.Plaid.ClientID != "plaid-client" ||
		got.Plaid.Environment == nil || *got.Plaid.Environment != domain.ProviderEnvironmentSandbox ||
		!got.Alpaca.Configured || got.PlaidRedirectURI != testPlaidRedirectURI {
		t.Errorf("status = %+v", got)
	}
}

func TestSavePlaidKeysReportsWhyPlaidRejectedThem(t *testing.T) {
	user := newUser()
	keys := &storedKeys{}
	rejected := fmt.Errorf("%w: Plaid rejected these keys: OAuth redirect URI must be configured in the developer dashboard", domain.ErrInvalidKeys)
	svc := service.NewCredentialService(keys, nil, plaidKeyChecker{err: rejected}, nil, testPlaidRedirectURI)
	api := newAPI(t, user, handler.NewProviderKeysHandler(keys, svc))

	rec := api.Put("/api/provider-keys/plaid", map[string]any{"environment": "production", "clientId": "client", "secret": "secret"})

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, http.StatusUnprocessableEntity, rec.Body.String())
	}

	if !strings.Contains(rec.Body.String(), "OAuth redirect URI must be configured") {
		t.Errorf("body = %s, want Plaid's reason", rec.Body.String())
	}

	if len(keys.rows) != 0 {
		t.Errorf("stored %+v after rejection", keys.rows)
	}
}

func TestSavePlaidKeysReturnsTheNewStatus(t *testing.T) {
	user := newUser()
	keys := &storedKeys{}
	svc := service.NewCredentialService(keys, nil, plaidKeyChecker{}, nil, testPlaidRedirectURI)
	api := newAPI(t, user, handler.NewProviderKeysHandler(keys, svc))

	rec := api.Put("/api/provider-keys/plaid", map[string]any{"environment": "sandbox", "clientId": "client", "secret": "secret"})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body %s", rec.Code, rec.Body.String())
	}

	got := decode[handler.ProviderKeys](t, rec)

	if !got.Plaid.Configured || got.Alpaca.Configured || strings.Contains(rec.Body.String(), `"secret"`) {
		t.Errorf("status = %s", rec.Body.String())
	}
}
