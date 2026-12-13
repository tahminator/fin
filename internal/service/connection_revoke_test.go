package service

import (
	"context"
	"errors"
	"slices"
	"testing"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
)

func TestRevokeAll(t *testing.T) {
	tests := []struct {
		name          string
		credentialErr error
		removeErr     error
		wantErr       bool
		wantRemoves   int
		wantUnrevoked []string
	}{
		{name: "every bank is removed at Plaid", wantRemoves: 2, wantUnrevoked: []string{}},
		{name: "Plaid failures are reported by bank name", removeErr: errProviderDown, wantRemoves: 2, wantUnrevoked: []string{"Chase", unnamedInstitution}},
		{name: "missing Plaid keys report every bank", credentialErr: domain.ErrNotFound, wantUnrevoked: []string{"Chase", unnamedInstitution}},
		{name: "credential lookup failure stops deletion", credentialErr: errProviderDown, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newConnectionFixture(t)

			named := f.connection
			named.InstitutionName = new("Chase")

			unnamed := f.connection
			unnamed.ID = uuid.New()
			unnamed.InstitutionName = nil

			f.connections.listByUser = func(_ context.Context, userID uuid.UUID, _, _ int) ([]domain.Connection, int, error) {
				if userID != f.userID {
					return []domain.Connection{}, 0, nil
				}

				return []domain.Connection{named, unnamed}, 2, nil
			}

			if tt.credentialErr != nil {
				f.credentials.find = func(context.Context, uuid.UUID, domain.Provider) (domain.Credential, error) {
					return domain.Credential{}, tt.credentialErr
				}
			}

			var tokens []string

			f.provider.remove = func(_ context.Context, _ domain.Credential, accessToken string) error {
				tokens = append(tokens, accessToken)

				return tt.removeErr
			}

			unrevoked, err := f.service.RevokeAll(t.Context(), f.userID)

			if tt.wantErr {
				if err == nil || errors.Is(err, domain.ErrNotFound) {
					t.Fatalf("err = %v, want a lookup failure", err)
				}

				return
			}

			if err != nil {
				t.Fatalf("RevokeAll: %v", err)
			}

			if len(tokens) != tt.wantRemoves {
				t.Fatalf("removed %d items, want %d", len(tokens), tt.wantRemoves)
			}

			for _, token := range tokens {
				if token != testProviderToken {
					t.Fatalf("removed with token %q, want the decrypted access token", token)
				}
			}

			if !slices.Equal(unrevoked, tt.wantUnrevoked) {
				t.Fatalf("unrevoked = %v, want %v", unrevoked, tt.wantUnrevoked)
			}
		})
	}
}

func TestRevokeAllWithoutConnectionsSkipsPlaid(t *testing.T) {
	f := newConnectionFixture(t)

	f.connections.listByUser = func(context.Context, uuid.UUID, int, int) ([]domain.Connection, int, error) {
		return []domain.Connection{}, 0, nil
	}

	unrevoked, err := f.service.RevokeAll(t.Context(), f.userID)
	if err != nil {
		t.Fatalf("RevokeAll: %v", err)
	}

	if len(unrevoked) != 0 || f.called("credentials.find") {
		t.Fatalf("unrevoked = %v, calls = %v; want no Plaid work", unrevoked, f.calls)
	}
}
