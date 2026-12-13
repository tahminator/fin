# fin — Provider credential encryption plan

Plaid's [Developer Policy](https://plaid.com/developer-policy/) says the client ID and secret must be encrypted in storage and during transit. `user_provider_credentials.client_id` and `.secret` were plaintext ([onboarding.md](onboarding.md) §1 "Storage"). This plan encrypts both at the application level, for Plaid and Alpaca alike.

This plan changes these sections of earlier plans:

- init.md §4 (Database): migrations `000023_encrypt_provider_credentials`, `000024_require_provider_credential_ciphertext` and `000025_drop_plaintext_provider_credentials`.
- init.md §5.11 (Token encryption): `encryption.Cipher` gains `EncryptBound`/`DecryptBound` with additional data; `postgres.CredentialRepository` encrypts and decrypts credentials.
- onboarding.md §1 (Storage): client IDs and secrets are encrypted at rest.
- STYLEGUIDE.md (Encryption rule): per-user provider keys are encrypted, not plaintext.

## 1. Decisions

| Topic             | Decision                                                                                                                                                                                                                        | Why                                                                                                           |
| ----------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| What is encrypted | Both `client_id` and `secret`, for Plaid and Alpaca                                                                                                                                                                             | The policy names both; nothing queries by client ID                                                           |
| Algorithm         | The existing AES-256-GCM `Cipher` keyed by `SECRET_KEY`. Additional data binds each value to its row: `user_provider_credentials/<user_id>/<provider>/<column>`                                                                    | Reuses audited code; a ciphertext copied into another user's row fails to decrypt                             |
| Where it happens  | Inside `postgres.CredentialRepository`, so `domain.Credential` keeps plaintext fields and no caller changes                                                                                                                      | Five readers; one place to get it right. Differs from connections, where the service encrypts                 |
| Key               | `SECRET_KEY`, unchanged, in the SOPS-encrypted Kubernetes Secret. No new secret                                                                                                                                                 | A database dump or backup alone no longer reveals keys                                                        |
| Rotation          | Not in this change. `SECRET_KEY` still has no versioning (init.md §5.11); a later change can prefix ciphertext with a key ID and accept `SECRET_KEY_PREVIOUS`, re-encrypting credentials and access tokens at startup            | Keeps this change small                                                                                       |
| External KMS      | Not now                                                                                                                                                                                                                         | A cloud KMS adds a dependency and a network call per decrypt for a handful of rows                            |
| In transit        | Browser → fin and fin → Plaid/Alpaca use HTTPS. fin → Postgres stays inside the cluster, and the database is reachable only from the cluster or Tailscale, so no `sslmode` enforcement is added. The encrypted columns are ciphertext on that hop anyway | Decided by Tahmid                                                                                             |

## 2. Rollout

Three releases. Every step can be reverted by `/revert` without losing keys, and an older image keeps working at every step, including during a rolling update.

**Release 1, `000023_encrypt_provider_credentials`** (shipped 2026-12-13). Plaintext stays authoritative.

- The migration only adds nullable `client_id_ciphertext` and `secret_ciphertext`. Down drops them; nothing else is touched.
- `Upsert` writes plaintext and ciphertext. Reads use plaintext only.
- `CredentialRepository.SyncCiphertext` runs once in `serve` after the pool opens. It first decrypts one `connections.access_token_ciphertext` as a canary and stops if `SECRET_KEY` cannot read it. Then, for every row whose ciphertext is missing or does not decrypt to the current plaintext (a row an older image wrote), it encrypts, verifies by decrypting, and updates with `WHERE client_id = $old AND secret = $old`, so a concurrent save is never overwritten. It logs rows checked and encrypted; a failure is logged and the server still starts.

**Release 2, `000024_require_provider_credential_ciphertext`** (shipped 2026-12-13). Ciphertext becomes authoritative. Deploy only once Release 1's startup log shows 0 rows encrypted.

- The migration sets both ciphertext columns `NOT NULL`. Down drops that constraint again. If any row still lacks ciphertext the migration fails and leaves the database dirty at 24 (`/try` stops before deploying; fix with `migrate force 23`), so before `/try` check that `SELECT count(*) FROM user_provider_credentials WHERE client_id_ciphertext IS NULL OR secret_ciphertext IS NULL;` is 0.
- Reads switch to ciphertext. `Upsert` still writes both copies, and the startup sync still repairs rows written by an older image, so reverting to Release 1 reads accurate plaintext. The sync skips rows whose plaintext is `NULL`, so it keeps working if Release 3 is reverted and the plaintext columns come back empty.

**Release 3, `000025_drop_plaintext_provider_credentials`** (this change). Plaintext is removed.

- The migration drops `client_id` and `secret`. Down re-adds them as nullable, which Release 2 tolerates because it reads only ciphertext; the plaintext itself is gone for good, which is the point.
- The plaintext code paths and the startup sync are removed.

Leftover plaintext: dead tuples remain until vacuum, and existing backups hold the old values. After Release 3, run `VACUUM FULL user_provider_credentials;` and let old backups age out. Users may rotate their Plaid secret and Alpaca key pair if the database or its backups may have leaked.

## 3. Migration numbering

`/try` runs `migrate up` from the PR branch. If production is already at a version this branch also uses for a different migration, `migrate up` reports no change and the image then queries columns that do not exist. Rebase onto `main` and renumber before each `/try`, and check that the `/try` summary names the expected version.

## 4. Verification

- Unit: bound encryption round trip; a different or missing context fails; unbound access-token ciphertext still decrypts.
- Integration (`internal/repository/postgres/credential_test.go`, runs when `FIN_TEST_DATABASE_URL` is set): `Upsert` writes both copies; the sync encrypts once and is a no-op the second time; it replaces stale ciphertext from an older image's write; it writes nothing when `SECRET_KEY` cannot read stored access tokens.
- `test/migrations` up/down/up passes.
- Production after Release 1: the `/try` summary says it migrated to 23, the startup log shows every row checked, and Plaid sync and Investments still work.
