package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/marketdata"
	"github.com/tahminator/fin/internal/provider"
	"github.com/tahminator/fin/internal/repository"
)

type PlaidKeys struct {
	Environment domain.ProviderEnvironment
	ClientID    string
	Secret      string
}

type AlpacaKeys struct {
	KeyID     string
	SecretKey string
}

type CredentialService struct {
	credentials repository.CredentialRepository
	connections repository.ConnectionRepository
	plaid       provider.Provider
	market      marketdata.Provider
	redirectURI string
}

func NewCredentialService(
	credentials repository.CredentialRepository,
	connections repository.ConnectionRepository,
	plaid provider.Provider,
	market marketdata.Provider,
	redirectURI string,
) *CredentialService {
	return &CredentialService{
		credentials: credentials,
		connections: connections,
		plaid:       plaid,
		market:      market,
		redirectURI: redirectURI,
	}
}

func (s *CredentialService) PlaidRedirectURI() string {
	return s.redirectURI
}

func (s *CredentialService) SavePlaid(ctx context.Context, userID uuid.UUID, keys PlaidKeys) error {
	credential := domain.Credential{
		UserID:      userID,
		Provider:    domain.ProviderPlaid,
		Environment: keys.Environment,
		ClientID:    strings.TrimSpace(keys.ClientID),
		Secret:      strings.TrimSpace(keys.Secret),
	}

	if !credential.Environment.Valid() {
		return fmt.Errorf("%w: choose the sandbox or production environment", domain.ErrInvalidKeys)
	}

	if credential.ClientID == "" || credential.Secret == "" {
		return fmt.Errorf("%w: enter both the Plaid client ID and secret", domain.ErrInvalidKeys)
	}

	if err := s.ensurePlaidSwitchAllowed(ctx, credential); err != nil {
		return err
	}

	if err := s.plaid.VerifyKeys(ctx, credential, userID.String(), s.redirectURI); err != nil {
		return err
	}

	return s.credentials.Upsert(ctx, credential)
}

func (s *CredentialService) SaveAlpaca(ctx context.Context, userID uuid.UUID, keys AlpacaKeys) error {
	credential := domain.Credential{
		UserID:      userID,
		Provider:    domain.ProviderAlpaca,
		Environment: domain.ProviderEnvironmentProduction,
		ClientID:    strings.TrimSpace(keys.KeyID),
		Secret:      strings.TrimSpace(keys.SecretKey),
	}

	if credential.ClientID == "" || credential.Secret == "" {
		return fmt.Errorf("%w: enter both the Alpaca key ID and secret key", domain.ErrInvalidKeys)
	}

	if err := s.market.VerifyKeys(ctx, credential); err != nil {
		return err
	}

	return s.credentials.Upsert(ctx, credential)
}

func (s *CredentialService) ensurePlaidSwitchAllowed(ctx context.Context, next domain.Credential) error {
	current, err := s.credentials.Find(ctx, next.UserID, domain.ProviderPlaid)
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("find credential: %w", err)
	}

	if current.ClientID == next.ClientID && current.Environment == next.Environment {
		return nil
	}

	_, total, err := s.connections.ListByUser(ctx, next.UserID, 1, 0)
	if err != nil {
		return fmt.Errorf("count connections: %w", err)
	}

	if total > 0 {
		return fmt.Errorf("%w: remove your banks before switching to a different Plaid client ID or environment, because they only work with the keys they were linked with", domain.ErrConflict)
	}

	return nil
}
