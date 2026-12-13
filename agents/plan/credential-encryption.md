# fin — Provider credential encryption plan

Status: proposal, not implemented. Plaid's [Developer Policy](https://plaid.com/developer-policy/) says the client ID and secret must be encrypted in storage and during transit. Today `user_provider_credentials.client_id` and `.secret` are plaintext ([onboarding.md](onboarding.md) §1 "Storage"). This plan encrypts both columns at the application level, for Plaid and Alpaca alike, and makes `SECRET_KEY` rotatable.

This plan changes these sections of earlier plans:

- init.md §0 and §5.11 (Token encryption): ciphertext carries a key ID, and `SECRET_KEY` can be rotated with `SECRET_KEY_PREVIOUS`. "`SECRET_KEY` rotation/versioning" leaves the out-of-scope list.
- init.md §4 (Database): migrations `000022_encrypt_provider_credentials` and, one release later, `000023_drop_plaintext_provider_credentials`.
- init.md §5.3 (Repository interfaces): `postgres.NewCredentialRepository` takes the keyring; `CredentialRepository` gains `EncryptPending`.
- onboarding.md §1 (Storage): secrets and client IDs are encrypted at rest.
- STYLEGUIDE.md (Encryption rule): per-user provider keys are encrypted, not plaintext.

## 1. Where things are today

| Piece                 | Where                                                                                                                                                                      |
| --------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Table                 | `db/000003_create_user_provider_credentials.up.sql`: `client_id text NOT NULL`, `secret text NOT NULL`, key `(user_id, provider)`                                          |
| Writes                | `CredentialService.SavePlaid` / `SaveAlpaca` → `CredentialRepository.Upsert`                                                                                               |
| Reads                 | `CredentialService.ensurePlaidSwitchAllowed`, `ConnectionService` (Plaid calls), `PortfolioService` (Alpaca), `ProviderKeysHandler` (shows `clientId`), `cmd/sandbox-reset-login` |
| Reads that skip values | `UserRepository` `EXISTS` checks and `MetricsRepository` counts read only `user_id`/`provider`                                                                             |
| Existing crypto       | `internal/encryption.Cipher`, AES-256-GCM with random nonce, keyed by `SECRET_KEY`; used for `connections.access_token_ciphertext`. No key ID, so the key cannot change   |
| Key storage           | `SECRET_KEY` env var; in production a SOPS-encrypted Kubernetes Secret in `k8s-personal/base/production/fin/secrets.yaml`                                                  |
| Migrations            | SQL only via `just migrate`, run by CD and `/try` before the image deploys. No app code and no `SECRET_KEY` in the migration job                                            |

## 2. Decisions

| Topic                | Decision                                                                                                                                                                                                                                                           | Why                                                                                                                         |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------- |
| What is encrypted    | Both `client_id` and `secret`, for Plaid and Alpaca                                                                                                                                                                                                                | The policy names both; nothing queries by client ID, so there is no cost to encrypting it                                   |
| Algorithm            | The existing AES-256-GCM `Cipher`. Additional data binds each value to its row: `user_provider_credentials/<user_id>/<provider>/<column>`                                                                                                                           | Reuses audited code; the binding stops a database writer from swapping one user's ciphertext into another row               |
| Where it happens     | Inside `postgres.CredentialRepository`: it encrypts on `Upsert` and decrypts on `Find`/`ListByUser`, so `domain.Credential` keeps plaintext fields and no caller changes                                                                                            | Five readers today; one place to get it right. Differs from connections, where the service encrypts                          |
| Key                  | `SECRET_KEY`, unchanged, in the same SOPS Kubernetes Secret. No new secret is needed to roll out                                                                                                                                                                   | A database dump or backup alone no longer reveals keys; an attacker also needs the Kubernetes Secret                         |
| Key ID               | New ciphertext is `<kid>.<base64>`, where `kid` is the first 8 hex characters of `SHA-256(key)`. Values without a `.` are legacy ciphertext under the current key                                                                                                    | Derived ID, so no extra configuration; old access tokens keep working                                                       |
| Rotation             | Optional `SECRET_KEY_PREVIOUS`. The keyring encrypts with `SECRET_KEY` and decrypts with whichever key the `kid` names. On startup, rows under the previous key (and legacy access tokens) are re-encrypted with the current key                                       | Rotation without re-linking banks; once the re-encrypt log line shows zero rows, `SECRET_KEY_PREVIOUS` is removed             |
| External KMS         | Not now. Revisit if fin gets more users or a compliance review asks for it                                                                                                                                                                                         | Envelope encryption with a cloud KMS adds a dependency and a network call per decrypt for a handful of rows                  |
| In transit           | Browser → fin over HTTPS (already), fin → Plaid/Alpaca over HTTPS (SDK defaults), fin → Postgres with `sslmode=verify-full`. `config.NewFromEnv` rejects `sslmode` `disable`, `allow` or `prefer` unless `PUBLIC_URL` is `http://localhost…`                             | pgx defaults to `prefer`, which silently falls back to plaintext. Encrypted columns are already ciphertext on that hop, but the rest of the data is not |

## 3. Data

Two releases, so that a deploy never meets a schema it cannot read.

**`000022_encrypt_provider_credentials`** (additive):

```sql
ALTER TABLE user_provider_credentials
    ADD COLUMN client_id_ciphertext text,
    ADD COLUMN secret_ciphertext    text,
    ALTER COLUMN client_id DROP NOT NULL,
    ALTER COLUMN secret    DROP NOT NULL;
```

Down restores `NOT NULL` and drops the two ciphertext columns. It fails if any row was already encrypted (plaintext `NULL`), which is the right outcome: rolling back would otherwise lose those keys.

The app release that ships with it:

- `Upsert` writes `client_id_ciphertext`, `secret_ciphertext` and sets `client_id`, `secret` to `NULL`.
- Reads select all four columns and prefer ciphertext, falling back to plaintext for rows not yet encrypted.
- `EncryptPending` runs once in `serve` after the pool opens: for each row with `secret_ciphertext IS NULL` it encrypts and runs `UPDATE … SET …_ciphertext = $, client_id = NULL, secret = NULL WHERE user_id = $ AND provider = $ AND secret_ciphertext IS NULL`. The guard makes concurrent replicas harmless. It logs how many rows it encrypted.
- The same startup step re-encrypts credentials and `connections.access_token_ciphertext` that are legacy or under `SECRET_KEY_PREVIOUS`, with a compare-and-swap on the old ciphertext.

**`000023_drop_plaintext_provider_credentials`**, one release later, once production logs show zero pending rows:

```sql
ALTER TABLE user_provider_credentials
    DROP COLUMN client_id,
    DROP COLUMN secret,
    ALTER COLUMN client_id_ciphertext SET NOT NULL,
    ALTER COLUMN secret_ciphertext    SET NOT NULL;
```

Its down re-adds the two columns as nullable; the plaintext is not restored. The fallback read path is removed in the same release.

Leftover plaintext: updated rows leave dead tuples until vacuum, and existing backups and WAL archives still hold the old values. After the first release, run `VACUUM FULL user_provider_credentials;`, let old backups age out, and ask users to rotate their Plaid secret (rotation is already allowed with connections) and Alpaca key pair if the database or its backups may have leaked.

## 4. Rollout risk

`/try` deploys race each other, and an image built before this change reads `client_id`/`secret` into `string` and fails on `NULL`. Between `000022` and every later image containing this change, an older image would break credential reads (sync and Investments errors, onboarding shown again) until a newer image deploys. Mitigation: merge to `main` promptly after the `/try`, so every rebased PR image includes it. No user action or data loss results; the ciphertext columns are intact.

## 5. Verification

- Unit: keyring round trip; decrypt with previous key; legacy unprefixed ciphertext; wrong additional data fails; `kid` stable for a key.
- Repository integration (local Postgres): `Upsert` leaves plaintext `NULL`; mixed plaintext and ciphertext rows read correctly; `EncryptPending` is idempotent and safe when run twice concurrently.
- Config: `sslmode=disable` rejected with an https `PUBLIC_URL`, accepted for localhost.
- `test/migrations` up/down/up passes for `000022` and `000023`.
- Manual: in production, after deploy, `SELECT count(*) FROM user_provider_credentials WHERE secret IS NOT NULL;` is 0, and Plaid sync and Investments still work.

## 6. Documents to update when implemented

- onboarding.md §1 Storage row: "Encrypted at rest (AES-256-GCM under `SECRET_KEY`, see credential-encryption.md); never in a DTO."
- STYLEGUIDE.md encryption rule and init.md §0, §5.11: key IDs and `SECRET_KEY_PREVIOUS` rotation replace "no versioning".
- README.md and `.env.example`: mention `SECRET_KEY_PREVIOUS` and that `DATABASE_URL` needs `sslmode=verify-full` outside localhost.
- AGENTS.md: link this plan.
