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
		`CREATE TABLE credential_test.user_provider_credentials (
    user_id     uuid        NOT NULL REFERENCES credential_test.users (id) ON DELETE CASCADE,
    provider    text        NOT NULL,
    environment text        NOT NULL,
    client_id_ciphertext text        NOT NULL,
    secret_ciphertext    text        NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, provider)
)`,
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

func TestCredentialUpsertStoresOnlyCiphertext(t *testing.T) {
	fixture := newCredentialFixture(t)
	ctx := context.Background()

	err := fixture.repo.Upsert(ctx, domain.Credential{UserID: fixture.userID, Provider: domain.ProviderPlaid, Environment: domain.ProviderEnvironmentSandbox, ClientID: "client", Secret: "secret-v1"})
	if err != nil {
		t.Fatal(err)
	}

	var ciphertext string

	err = fixture.pool.QueryRow(ctx, "SELECT secret_ciphertext FROM user_provider_credentials WHERE user_id = $1", fixture.userID).Scan(&ciphertext)
	if err != nil {
		t.Fatal(err)
	}

	if ciphertext == "secret-v1" {
		t.Fatal("secret stored as plaintext")
	}

	err = fixture.repo.Upsert(ctx, domain.Credential{UserID: fixture.userID, Provider: domain.ProviderPlaid, Environment: domain.ProviderEnvironmentSandbox, ClientID: "client", Secret: "secret-v2"})
	if err != nil {
		t.Fatal(err)
	}

	credential, err := fixture.repo.Find(ctx, fixture.userID, domain.ProviderPlaid)
	if err != nil {
		t.Fatal(err)
	}

	if credential.ClientID != "client" || credential.Secret != "secret-v2" {
		t.Fatalf("got %q/%q, want client/secret-v2", credential.ClientID, credential.Secret)
	}
}

func TestCredentialFindReadsCiphertext(t *testing.T) {
	fixture := newCredentialFixture(t)
	ctx := context.Background()

	err := fixture.repo.Upsert(ctx, domain.Credential{UserID: fixture.userID, Provider: domain.ProviderPlaid, Environment: domain.ProviderEnvironmentSandbox, ClientID: "client", Secret: "secret-v1"})
	if err != nil {
		t.Fatal(err)
	}

	credential, err := fixture.repo.Find(ctx, fixture.userID, domain.ProviderPlaid)
	if err != nil {
		t.Fatal(err)
	}

	if credential.ClientID != "client" || credential.Secret != "secret-v1" {
		t.Fatalf("got %q/%q, want client/secret-v1", credential.ClientID, credential.Secret)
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

func TestCredentialFindRejectsWrongKey(t *testing.T) {
	fixture := newCredentialFixture(t)
	ctx := context.Background()

	err := fixture.repo.Upsert(ctx, domain.Credential{UserID: fixture.userID, Provider: domain.ProviderPlaid, Environment: domain.ProviderEnvironmentSandbox, ClientID: "client", Secret: "secret-v1"})
	if err != nil {
		t.Fatal(err)
	}

	other, err := encryption.New(otherCredentialKey)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := postgres.NewCredentialRepository(fixture.pool, other).Find(ctx, fixture.userID, domain.ProviderPlaid); err == nil {
		t.Fatal("expected decrypting with a different key to fail")
	}
}
