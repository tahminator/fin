package postgres_test

import (
	"context"
	"os"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/encryption"
	"github.com/tahminator/fin/internal/repository/postgres"
)

const testDatabaseURLEnv = "FIN_TEST_DATABASE_URL"

var (
	credentialKey      = []byte("0123456789abcdefghijklmnopqrstuv")
	otherCredentialKey = []byte("vutsrqponmlkjihgfedcba9876543210")
)

type credentialFixture struct {
	pool   *pgxpool.Pool
	cipher *encryption.Cipher
	repo   *postgres.CredentialRepository
	userID uuid.UUID
}

func newCredentialFixture(t *testing.T) credentialFixture {
	t.Helper()

	databaseURL := os.Getenv(testDatabaseURLEnv)
	if databaseURL == "" {
		t.Skipf("%s is not set", testDatabaseURLEnv)
	}

	ctx := context.Background()

	admin, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(admin.Close)

	setup := []string{
		"DROP SCHEMA IF EXISTS credential_test CASCADE",
		"CREATE SCHEMA credential_test",
		"CREATE TABLE credential_test.users (id uuid PRIMARY KEY)",
		"CREATE TABLE credential_test.connections (id uuid PRIMARY KEY, access_token_ciphertext text NOT NULL)",
		`CREATE TABLE credential_test.user_provider_credentials (
    user_id     uuid        NOT NULL REFERENCES credential_test.users (id) ON DELETE CASCADE,
    provider    text        NOT NULL,
    environment text        NOT NULL,
    client_id   text        NOT NULL,
    secret      text        NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, provider)
)`,
		"ALTER TABLE credential_test.user_provider_credentials ADD COLUMN client_id_ciphertext text, ADD COLUMN secret_ciphertext text",
	}

	for _, statement := range setup {
		if _, err := admin.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}

	t.Cleanup(func() {
		if _, err := admin.Exec(context.Background(), "DROP SCHEMA credential_test CASCADE"); err != nil {
			t.Error(err)
		}
	})

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatal(err)
	}

	config.ConnConfig.RuntimeParams["search_path"] = "credential_test"

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(pool.Close)

	cipher, err := encryption.New(credentialKey)
	if err != nil {
		t.Fatal(err)
	}

	userID := uuid.New()

	if _, err := pool.Exec(ctx, "INSERT INTO users (id) VALUES ($1)", userID); err != nil {
		t.Fatal(err)
	}

	return credentialFixture{pool: pool, cipher: cipher, repo: postgres.NewCredentialRepository(pool, cipher), userID: userID}
}

func (f credentialFixture) insertPlaintext(t *testing.T, clientID string, secret string) {
	t.Helper()

	_, err := f.pool.Exec(
		context.Background(),
		`INSERT INTO user_provider_credentials (user_id, provider, environment, client_id, secret)
VALUES ($1, 'plaid', 'sandbox', $2, $3)
ON CONFLICT (user_id, provider) DO UPDATE SET client_id = EXCLUDED.client_id, secret = EXCLUDED.secret`,
		f.userID,
		clientID,
		secret,
	)
	if err != nil {
		t.Fatal(err)
	}
}

func (f credentialFixture) storedSecret(t *testing.T) (string, string) {
	t.Helper()

	var plaintext, ciphertext string

	err := f.pool.QueryRow(
		context.Background(),
		"SELECT secret, secret_ciphertext FROM user_provider_credentials WHERE user_id = $1 AND provider = 'plaid'",
		f.userID,
	).Scan(&plaintext, &ciphertext)
	if err != nil {
		t.Fatal(err)
	}

	opened, err := f.cipher.DecryptBound(ciphertext, "user_provider_credentials/"+f.userID.String()+"/plaid/secret")
	if err != nil {
		t.Fatal(err)
	}

	return plaintext, opened
}

func TestCredentialUpsertWritesPlaintextAndCiphertext(t *testing.T) {
	fixture := newCredentialFixture(t)
	ctx := context.Background()

	err := fixture.repo.Upsert(ctx, domain.Credential{UserID: fixture.userID, Provider: domain.ProviderPlaid, Environment: domain.ProviderEnvironmentSandbox, ClientID: "client", Secret: "secret-v1"})
	if err != nil {
		t.Fatal(err)
	}

	plaintext, opened := fixture.storedSecret(t)
	if plaintext != "secret-v1" || opened != "secret-v1" {
		t.Fatalf("got plaintext %q and ciphertext %q, want both secret-v1", plaintext, opened)
	}

	credential, err := fixture.repo.Find(ctx, fixture.userID, domain.ProviderPlaid)
	if err != nil {
		t.Fatal(err)
	}

	if credential.ClientID != "client" || credential.Secret != "secret-v1" {
		t.Fatalf("got %q/%q, want client/secret-v1", credential.ClientID, credential.Secret)
	}
}

func TestCredentialSyncEncryptsPlaintextOnce(t *testing.T) {
	fixture := newCredentialFixture(t)
	ctx := context.Background()

	fixture.insertPlaintext(t, "client", "secret-v1")

	first, err := fixture.repo.SyncCiphertext(ctx)
	if err != nil {
		t.Fatal(err)
	}

	second, err := fixture.repo.SyncCiphertext(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if first.Encrypted != 1 || second.Encrypted != 0 {
		t.Fatalf("got %d then %d encrypted, want 1 then 0", first.Encrypted, second.Encrypted)
	}

	if _, opened := fixture.storedSecret(t); opened != "secret-v1" {
		t.Fatalf("ciphertext holds %q, want secret-v1", opened)
	}
}

func TestCredentialSyncReplacesStaleCiphertext(t *testing.T) {
	fixture := newCredentialFixture(t)
	ctx := context.Background()

	err := fixture.repo.Upsert(ctx, domain.Credential{UserID: fixture.userID, Provider: domain.ProviderPlaid, Environment: domain.ProviderEnvironmentSandbox, ClientID: "client", Secret: "secret-v1"})
	if err != nil {
		t.Fatal(err)
	}

	fixture.insertPlaintext(t, "client", "secret-v2")

	result, err := fixture.repo.SyncCiphertext(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if result.Encrypted != 1 {
		t.Fatalf("got %d encrypted, want 1", result.Encrypted)
	}

	if plaintext, opened := fixture.storedSecret(t); plaintext != "secret-v2" || opened != "secret-v2" {
		t.Fatalf("got plaintext %q and ciphertext %q, want both secret-v2", plaintext, opened)
	}
}

func TestCredentialSyncSkipsWithWrongKey(t *testing.T) {
	fixture := newCredentialFixture(t)
	ctx := context.Background()

	other, err := encryption.New(otherCredentialKey)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := fixture.pool.Exec(ctx, "INSERT INTO connections (id, access_token_ciphertext) VALUES ($1, $2)", uuid.New(), other.Encrypt("access-token")); err != nil {
		t.Fatal(err)
	}

	fixture.insertPlaintext(t, "client", "secret-v1")

	if _, err := fixture.repo.SyncCiphertext(ctx); err == nil {
		t.Fatal("expected an error when SECRET_KEY does not match stored access tokens")
	}

	var ciphertext *string

	err = fixture.pool.QueryRow(ctx, "SELECT secret_ciphertext FROM user_provider_credentials WHERE user_id = $1", fixture.userID).Scan(&ciphertext)
	if err != nil {
		t.Fatal(err)
	}

	if ciphertext != nil {
		t.Fatal("expected no ciphertext to be written with the wrong key")
	}
}

func TestCredentialFindReadsCiphertext(t *testing.T) {
	fixture := newCredentialFixture(t)
	ctx := context.Background()

	err := fixture.repo.Upsert(ctx, domain.Credential{UserID: fixture.userID, Provider: domain.ProviderPlaid, Environment: domain.ProviderEnvironmentSandbox, ClientID: "client", Secret: "secret-v1"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := fixture.pool.Exec(ctx, "UPDATE user_provider_credentials SET client_id = 'plain-client', secret = 'plain-secret' WHERE user_id = $1", fixture.userID); err != nil {
		t.Fatal(err)
	}

	credential, err := fixture.repo.Find(ctx, fixture.userID, domain.ProviderPlaid)
	if err != nil {
		t.Fatal(err)
	}

	if credential.ClientID != "client" || credential.Secret != "secret-v1" {
		t.Fatalf("got %q/%q, want the encrypted client/secret-v1", credential.ClientID, credential.Secret)
	}

	credentials, err := fixture.repo.ListByUser(ctx, fixture.userID)
	if err != nil {
		t.Fatal(err)
	}

	if len(credentials) != 1 || credentials[0].Secret != "secret-v1" {
		t.Fatalf("got %+v, want one credential with secret-v1", credentials)
	}
}

func TestCredentialFindRejectsCiphertextFromAnotherUser(t *testing.T) {
	fixture := newCredentialFixture(t)
	ctx := context.Background()
	otherUserID := uuid.New()

	if _, err := fixture.pool.Exec(ctx, "INSERT INTO users (id) VALUES ($1)", otherUserID); err != nil {
		t.Fatal(err)
	}

	for _, userID := range []uuid.UUID{fixture.userID, otherUserID} {
		err := fixture.repo.Upsert(ctx, domain.Credential{UserID: userID, Provider: domain.ProviderPlaid, Environment: domain.ProviderEnvironmentSandbox, ClientID: "client", Secret: "secret-" + userID.String()})
		if err != nil {
			t.Fatal(err)
		}
	}

	_, err := fixture.pool.Exec(
		ctx,
		"UPDATE user_provider_credentials SET secret_ciphertext = (SELECT secret_ciphertext FROM user_provider_credentials WHERE user_id = $1) WHERE user_id = $2",
		otherUserID,
		fixture.userID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := fixture.repo.Find(ctx, fixture.userID, domain.ProviderPlaid); err == nil {
		t.Fatal("expected another user's ciphertext to fail to decrypt")
	}
}

func TestCredentialSyncSkipsRowsWithoutPlaintext(t *testing.T) {
	fixture := newCredentialFixture(t)
	ctx := context.Background()

	if _, err := fixture.pool.Exec(ctx, "ALTER TABLE user_provider_credentials ALTER COLUMN client_id DROP NOT NULL, ALTER COLUMN secret DROP NOT NULL"); err != nil {
		t.Fatal(err)
	}

	err := fixture.repo.Upsert(ctx, domain.Credential{UserID: fixture.userID, Provider: domain.ProviderPlaid, Environment: domain.ProviderEnvironmentSandbox, ClientID: "client", Secret: "secret-v1"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := fixture.pool.Exec(ctx, "UPDATE user_provider_credentials SET client_id = NULL, secret = NULL WHERE user_id = $1", fixture.userID); err != nil {
		t.Fatal(err)
	}

	result, err := fixture.repo.SyncCiphertext(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if result.Encrypted != 0 {
		t.Fatalf("got %d encrypted, want 0", result.Encrypted)
	}

	credential, err := fixture.repo.Find(ctx, fixture.userID, domain.ProviderPlaid)
	if err != nil {
		t.Fatal(err)
	}

	if credential.Secret != "secret-v1" {
		t.Fatalf("got %q, want secret-v1", credential.Secret)
	}
}
