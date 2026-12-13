# fin — Provider credential encryption plan

Plaid's [Developer Policy](https://plaid.com/developer-policy/) says the client ID and secret must be encrypted in storage and during transit. `user_provider_credentials.client_id` and `.secret` were plaintext ([onboarding.md](onboarding.md) §1 "Storage"). This plan encrypts both at the application level, for Plaid and Alpaca alike.

This plan changes these sections of earlier plans:

- init.md §4 (Database): migration `000022_encrypt_provider_credentials` and, one release later, `000023_drop_plaintext_provider_credentials`.
- init.md §5.11 (Token encryption): `encryption.Cipher` gains `EncryptBound`/`DecryptBound` with additional data; `postgres.CredentialRepository` encrypts and decrypts credentials.
- onboarding.md §1 (Storage): client IDs and secrets are encrypted at rest.
- STYLEGUIDE.md (Encryption rule): per-user provider keys are encrypted, not plaintext.

## 1. Decisions

| Topic             | Decision                                                                                                                                                                                                                        | Why                                                                                                           |
| ----------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| What is encrypted | Both `client_id` and `secret`, for Plaid and Alpaca                                                                                                                                                                             | The policy names both; nothing queries by client ID                                                           |
| Algorithm         | The existing AES-256-GCM `Cipher` keyed by `SECRET_KEY`. Additional data binds each value to its row: `user_provider_credentials/<user_id>/<provider>/<column>`                                                                    | Reuses audited code; a ciphertext copied into another user's row fails to decrypt                             |
| Where it happens  | Inside `postgres.CredentialRepository`: it encrypts on `Upsert` and decrypts on `Find`/`ListByUser`, so `domain.Credential` keeps plaintext fields and no caller changes                                                          | Five readers; one place to get it right. Differs from connections, where the service encrypts                 |
| Key               | `SECRET_KEY`, unchanged, in the SOPS-encrypted Kubernetes Secret. No new secret                                                                                                                                                 | A database dump or backup alone no longer reveals keys                                                        |
| Rotation          | Not in this change. `SECRET_KEY` still has no versioning (init.md §5.11); a later change can prefix ciphertext with a key ID and accept `SECRET_KEY_PREVIOUS`, re-encrypting credentials and access tokens at startup            | Keeps this change small                                                                                       |
| External KMS      | Not now                                                                                                                                                                                                                         | A cloud KMS adds a dependency and a network call per decrypt for a handful of rows                            |
| In transit        | Browser → fin and fin → Plaid/Alpaca use HTTPS. fin → Postgres stays inside the cluster, and the database is reachable only from the cluster or Tailscale, so no `sslmode` enforcement is added. The encrypted columns are ciphertext on that hop anyway | Decided by Tahmid                                                                                             |

## 2. Data

Two releases, so that a deploy never meets a schema it cannot read.

**`000022_encrypt_provider_credentials`** adds nullable `client_id_ciphertext` and `secret_ciphertext` and drops `NOT NULL` from `client_id` and `secret`.

- `Upsert` writes the two ciphertext columns and sets `client_id` and `secret` to `NULL`.
- Reads select all four columns and prefer ciphertext, falling back to plaintext for rows not yet encrypted.
- `CredentialRepository.EncryptPlaintext` runs once in `serve` after the pool opens. For each row with `secret_ciphertext IS NULL` it encrypts and updates with the same guard, so concurrent replicas are harmless. It logs how many rows it encrypted; a failure is logged and the server still starts, since reads fall back to plaintext.
- Down deletes rows that are already encrypted (no plaintext left), restores `NOT NULL` and drops the ciphertext columns. The key is not available to SQL, so those users see onboarding again and re-enter their keys; their connections keep working because the same client ID is allowed back in. This keeps `/revert` from leaving the database dirty.

**`000023_drop_plaintext_provider_credentials`**, one release later, once production logs show the startup step encrypting 0 rows: drops `client_id` and `secret`, sets the ciphertext columns `NOT NULL`, and removes the plaintext fallback. Its down re-adds the columns as nullable; plaintext is not restored.

Leftover plaintext: updated rows leave dead tuples until vacuum, and existing backups hold the old values. After the first release, run `VACUUM FULL user_provider_credentials;` and let old backups age out. Users may rotate their Plaid secret and Alpaca key pair if the database or its backups may have leaked.

## 3. Rollout risk

`/try` deploys run one at a time. An image built before this change reads `client_id`/`secret` into `string` and fails on `NULL`, so if an older image is deployed after `000022`, credential reads break (sync and Investments errors, onboarding shown again) until a newer image deploys. Merge to `main` soon after the `/try`, so every rebased PR image includes the change. The ciphertext columns stay intact either way.

## 4. Verification

- Unit: bound encryption round trip; a different or missing context fails; unbound access-token ciphertext still decrypts.
- Manual against local Postgres (done for `000022`): plaintext rows read before the backfill; the backfill encrypts every row once and is a no-op the second time; `Upsert` leaves plaintext `NULL`; a secret copied into another user's row fails to decrypt.
- `test/migrations` up/down/up passes.
- Production after deploy: `SELECT count(*) FROM user_provider_credentials WHERE secret IS NOT NULL;` is 0, and Plaid sync and Investments still work.
