package postgres

import (
	"context"
	"errors"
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
    client_id,
    secret,
    client_id_ciphertext,
    secret_ciphertext
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (user_id, provider) DO UPDATE
SET environment          = EXCLUDED.environment,
    client_id            = EXCLUDED.client_id,
    secret               = EXCLUDED.secret,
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
		credential.ClientID,
		credential.Secret,
		r.seal(credential.UserID, credential.Provider, credentialClientID, credential.ClientID),
		r.seal(credential.UserID, credential.Provider, credentialSecret, credential.Secret),
	)
	if err != nil {
		return fmt.Errorf("upsert credential: %w", err)
	}

	return nil
}

type CredentialSyncResult struct {
	Checked   int
	Encrypted int
}

type storedCredential struct {
	UserID             uuid.UUID       `db:"user_id"`
	Provider           domain.Provider `db:"provider"`
	ClientID           *string         `db:"client_id"`
	Secret             *string         `db:"secret"`
	ClientIDCiphertext *string         `db:"client_id_ciphertext"`
	SecretCiphertext   *string         `db:"secret_ciphertext"`
}

const listStoredCredentials = `
SELECT
    c.user_id,
    c.provider,
    c.client_id,
    c.secret,
    c.client_id_ciphertext,
    c.secret_ciphertext
FROM user_provider_credentials AS c
ORDER BY c.user_id, c.provider;
`

const syncCredentialCiphertext = `
UPDATE user_provider_credentials
SET client_id_ciphertext = $5,
    secret_ciphertext    = $6
WHERE user_id = $1
  AND provider = $2
  AND client_id = $3
  AND secret = $4;
`

const findCanaryAccessToken = `
SELECT
    c.access_token_ciphertext
FROM connections AS c
ORDER BY c.id
LIMIT 1;
`

var ErrWrongSecretKey = errors.New("stored access tokens do not decrypt with SECRET_KEY")

func (r *CredentialRepository) SyncCiphertext(ctx context.Context) (CredentialSyncResult, error) {
	if err := r.checkKey(ctx); err != nil {
		return CredentialSyncResult{}, err
	}

	rows, err := r.pool.Query(ctx, listStoredCredentials)
	if err != nil {
		return CredentialSyncResult{}, fmt.Errorf("query stored credentials: %w", err)
	}

	stored, err := pgx.CollectRows(rows, pgx.RowToStructByName[storedCredential])
	if err != nil {
		return CredentialSyncResult{}, fmt.Errorf("collect stored credentials: %w", err)
	}

	result := CredentialSyncResult{Checked: len(stored)}

	for _, row := range stored {
		if row.ClientID == nil || row.Secret == nil {
			continue
		}

		clientID, secret := *row.ClientID, *row.Secret

		if r.matches(row, credentialClientID, row.ClientIDCiphertext, clientID) && r.matches(row, credentialSecret, row.SecretCiphertext, secret) {
			continue
		}

		clientIDCiphertext := r.seal(row.UserID, row.Provider, credentialClientID, clientID)
		secretCiphertext := r.seal(row.UserID, row.Provider, credentialSecret, secret)

		if !r.matches(row, credentialClientID, &clientIDCiphertext, clientID) || !r.matches(row, credentialSecret, &secretCiphertext, secret) {
			return result, fmt.Errorf("verify credential ciphertext for %s", row.Provider)
		}

		tag, err := r.pool.Exec(ctx, syncCredentialCiphertext, row.UserID, row.Provider, clientID, secret, clientIDCiphertext, secretCiphertext)
		if err != nil {
			return result, fmt.Errorf("store credential ciphertext: %w", err)
		}

		result.Encrypted += int(tag.RowsAffected())
	}

	return result, nil
}

func (r *CredentialRepository) checkKey(ctx context.Context) error {
	var ciphertext string

	err := r.pool.QueryRow(ctx, findCanaryAccessToken).Scan(&ciphertext)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("query canary access token: %w", err)
	}

	if _, err := r.cipher.Decrypt(ciphertext); err != nil {
		return ErrWrongSecretKey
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

func (r *CredentialRepository) matches(row storedCredential, column string, ciphertext *string, plaintext string) bool {
	if ciphertext == nil {
		return false
	}

	value, err := r.cipher.DecryptBound(*ciphertext, credentialContext(row.UserID, row.Provider, column))

	return err == nil && value == plaintext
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
