package postgres

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/encryption"
)

type encryptedCredential struct {
	UserID             uuid.UUID                  `db:"user_id"`
	Provider           domain.Provider            `db:"provider"`
	Environment        domain.ProviderEnvironment `db:"environment"`
	ClientIDCiphertext string                     `db:"client_id_ciphertext"`
	SecretCiphertext   string                     `db:"secret_ciphertext"`
	CreatedAt          time.Time                  `db:"created_at"`
}

type CredentialRepository struct {
	pool   *pgxpool.Pool
	cipher *encryption.Cipher
}

func NewCredentialRepository(pool *pgxpool.Pool, cipher *encryption.Cipher) *CredentialRepository {
	return &CredentialRepository{pool: pool, cipher: cipher}
}

const findCredential = `
SELECT
    c.user_id,
    c.provider,
    c.environment,
    c.client_id_ciphertext,
    c.secret_ciphertext,
    c.created_at
FROM user_provider_credentials AS c
WHERE c.user_id = $1
  AND c.provider = $2;
`

func (r *CredentialRepository) Find(ctx context.Context, userID uuid.UUID, provider domain.Provider) (domain.Credential, error) {
	rows, err := r.pool.Query(ctx, findCredential, userID, provider)
	if err != nil {
		return domain.Credential{}, fmt.Errorf("query credential: %w", err)
	}

	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[encryptedCredential])
	if err != nil {
		return domain.Credential{}, notFound(err)
	}

	return r.open(row)
}

const listCredentialsByUser = `
SELECT
    c.user_id,
    c.provider,
    c.environment,
    c.client_id_ciphertext,
    c.secret_ciphertext,
    c.created_at
FROM user_provider_credentials AS c
WHERE c.user_id = $1
ORDER BY c.provider;
`

func (r *CredentialRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Credential, error) {
	rows, err := r.pool.Query(ctx, listCredentialsByUser, userID)
	if err != nil {
		return nil, fmt.Errorf("query credentials: %w", err)
	}

	stored, err := pgx.CollectRows(rows, pgx.RowToStructByName[encryptedCredential])
	if err != nil {
		return nil, fmt.Errorf("collect credentials: %w", err)
	}

	credentials := make([]domain.Credential, 0, len(stored))

	for _, row := range stored {
		credential, err := r.open(row)
		if err != nil {
			return nil, err
		}

		credentials = append(credentials, credential)
	}

	return credentials, nil
}

const upsertCredential = `
INSERT INTO user_provider_credentials (
    user_id,
    provider,
    environment,
    client_id_ciphertext,
    secret_ciphertext
)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, provider) DO UPDATE
SET environment          = EXCLUDED.environment,
    client_id_ciphertext = EXCLUDED.client_id_ciphertext,
    secret_ciphertext    = EXCLUDED.secret_ciphertext;
`

func (r *CredentialRepository) Upsert(ctx context.Context, credential domain.Credential) error {
	_, err := r.pool.Exec(
		ctx,
		upsertCredential,
		credential.UserID,
		credential.Provider,
		credential.Environment,
		r.seal(credential.UserID, credential.Provider, credentialClientID, credential.ClientID),
		r.seal(credential.UserID, credential.Provider, credentialSecret, credential.Secret),
	)
	if err != nil {
		return fmt.Errorf("upsert credential: %w", err)
	}

	return nil
}

const (
	credentialClientID = "client_id"
	credentialSecret   = "secret"
)

func (r *CredentialRepository) seal(userID uuid.UUID, provider domain.Provider, column string, value string) string {
	return r.cipher.EncryptBound(value, credentialContext(userID, provider, column))
}

func (r *CredentialRepository) open(row encryptedCredential) (domain.Credential, error) {
	clientID, err := r.cipher.DecryptBound(row.ClientIDCiphertext, credentialContext(row.UserID, row.Provider, credentialClientID))
	if err != nil {
		return domain.Credential{}, fmt.Errorf("decrypt %s client id: %w", row.Provider, err)
	}

	secret, err := r.cipher.DecryptBound(row.SecretCiphertext, credentialContext(row.UserID, row.Provider, credentialSecret))
	if err != nil {
		return domain.Credential{}, fmt.Errorf("decrypt %s secret: %w", row.Provider, err)
	}

	return domain.Credential{
		UserID:      row.UserID,
		Provider:    row.Provider,
		Environment: row.Environment,
		ClientID:    clientID,
		Secret:      secret,
		CreatedAt:   row.CreatedAt,
	}, nil
}

func credentialContext(userID uuid.UUID, provider domain.Provider, column string) string {
	return "user_provider_credentials/" + userID.String() + "/" + string(provider) + "/" + column
}
