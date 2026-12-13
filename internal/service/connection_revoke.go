package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
)

const unnamedInstitution = "Unnamed bank"

func (s *ConnectionService) RevokeAll(ctx context.Context, userID uuid.UUID) ([]string, error) {
	connections, _, err := s.connections.ListByUser(ctx, userID, syncAllLimit, 0)
	if err != nil {
		return nil, fmt.Errorf("list connections: %w", err)
	}

	if len(connections) == 0 {
		return []string{}, nil
	}

	credential, credentialErr := s.credentials.Find(ctx, userID, domain.ProviderPlaid)
	if credentialErr != nil && !errors.Is(credentialErr, domain.ErrNotFound) {
		return nil, fmt.Errorf("find credential: %w", credentialErr)
	}

	unrevoked := []string{}

	for _, connection := range connections {
		err := credentialErr
		if err == nil {
			err = s.revoke(ctx, credential, connection)
		}

		if err != nil {
			slog.WarnContext(ctx, "revoke connection", "connection_id", connection.ID, "err", err)

			unrevoked = append(unrevoked, institutionName(connection))
		}
	}

	return unrevoked, nil
}

func (s *ConnectionService) revoke(ctx context.Context, credential domain.Credential, connection domain.Connection) error {
	accessToken, err := s.cipher.Decrypt(connection.AccessTokenCiphertext)
	if err != nil {
		return fmt.Errorf("decrypt access token: %w", err)
	}

	return s.provider.Remove(ctx, credential, accessToken)
}

func institutionName(connection domain.Connection) string {
	if connection.InstitutionName == nil {
		return unnamedInstitution
	}

	return *connection.InstitutionName
}
