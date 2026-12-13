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

type CredentialRepository struct {
	pool   *pgxpool.Pool
	cipher *encryption.Cipher
}

func NewCredentialRepository(pool *pgxpool.Pool, cipher *encryption.Cipher) *CredentialRepository {
	return &CredentialRepository{pool: pool, cipher: cipher}
}

type credentialRow struct {
	UserID             uuid.UUID                  `db:"user_id"`
	Provider           domain.Provider            `db:"provider"`
	Environment        domain.ProviderEnvironment `db:"environment"`
	ClientID           *string                    `db:"client_id"`
	Secret             *string                    `db:"secret"`
	ClientIDCiphertext *string                    `db:"client_id_ciphertext"`
	SecretCiphertext   *string                    `db:"secret_ciphertext"`
	CreatedAt          time.Time                  `db:"created_at"`
}

const findCredential = `
SELECT
    c.user_id,
    c.provider,
    c.environment,
    c.client_id,
    c.secret,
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

	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[credentialRow])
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
    c.client_id,
    c.secret,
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

	stored, err := pgx.CollectRows(rows, pgx.RowToStructByName[credentialRow])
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
    client_id            = NULL,
    secret               = NULL,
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
		r.cipher.EncryptBound(credential.ClientID, credentialContext(credential.UserID, credential.Provider, "client_id")),
		r.cipher.EncryptBound(credential.Secret, credentialContext(credential.UserID, credential.Provider, "secret")),
	)
	if err != nil {
		return fmt.Errorf("upsert credential: %w", err)
	}

	return nil
}

const listPlaintextCredentials = `
SELECT
    c.user_id,
    c.provider,
    c.environment,
    c.client_id,
    c.secret,
    c.client_id_ciphertext,
    c.secret_ciphertext,
    c.created_at
FROM user_provider_credentials AS c
WHERE c.secret_ciphertext IS NULL
ORDER BY c.user_id, c.provider;
`

const encryptPlaintextCredential = `
UPDATE user_provider_credentials
SET client_id            = NULL,
    secret               = NULL,
    client_id_ciphertext = $3,
    secret_ciphertext    = $4
WHERE user_id = $1
  AND provider = $2
  AND secret_ciphertext IS NULL;
`

func (r *CredentialRepository) EncryptPlaintext(ctx context.Context) (int, error) {
	rows, err := r.pool.Query(ctx, listPlaintextCredentials)
	if err != nil {
		return 0, fmt.Errorf("query plaintext credentials: %w", err)
	}

	pending, err := pgx.CollectRows(rows, pgx.RowToStructByName[credentialRow])
	if err != nil {
		return 0, fmt.Errorf("collect plaintext credentials: %w", err)
	}

	encrypted := 0

	for _, row := range pending {
		if row.ClientID == nil || row.Secret == nil {
			continue
		}

		tag, err := r.pool.Exec(
			ctx,
			encryptPlaintextCredential,
			row.UserID,
			row.Provider,
			r.cipher.EncryptBound(*row.ClientID, credentialContext(row.UserID, row.Provider, "client_id")),
			r.cipher.EncryptBound(*row.Secret, credentialContext(row.UserID, row.Provider, "secret")),
		)
		if err != nil {
			return encrypted, fmt.Errorf("encrypt credential: %w", err)
		}

		encrypted += int(tag.RowsAffected())
	}

	return encrypted, nil
}

func (r *CredentialRepository) open(row credentialRow) (domain.Credential, error) {
	clientID, err := r.reveal(row, "client_id", row.ClientIDCiphertext, row.ClientID)
	if err != nil {
		return domain.Credential{}, err
	}

	secret, err := r.reveal(row, "secret", row.SecretCiphertext, row.Secret)
	if err != nil {
		return domain.Credential{}, err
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

func (r *CredentialRepository) reveal(row credentialRow, column string, ciphertext *string, plaintext *string) (string, error) {
	if ciphertext != nil {
		value, err := r.cipher.DecryptBound(*ciphertext, credentialContext(row.UserID, row.Provider, column))
		if err != nil {
			return "", fmt.Errorf("decrypt credential %s: %w", column, err)
		}

		return value, nil
	}

	if plaintext != nil {
		return *plaintext, nil
	}

	return "", fmt.Errorf("credential %s for %s is missing", column, row.Provider)
}

func credentialContext(userID uuid.UUID, provider domain.Provider, column string) string {
	return "user_provider_credentials/" + userID.String() + "/" + string(provider) + "/" + column
}
