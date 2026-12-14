# fin — Onboarding and admin plan

Users bring their own provider keys, and admins manage the allow-list from the app. The base application is planned in [init.md](init.md); "init.md §N" points there. Conventions from [STYLEGUIDE.md](../../STYLEGUIDE.md) apply unchanged.

This plan changes these sections of earlier plans:

- init.md §0 (Decisions): provider keys are entered by each user in the app instead of by the operator; the allow-list gains an admin UI, so "admin UI" is no longer out of scope.
- init.md §4 (Database): migration `000017_add_users_is_admin` adds `users.is_admin`.
- init.md §5.1 (Commands): `cmd/seed` only allows an email (`-email`) and optionally grants admin (`-admin`); it no longer stores credentials.
- init.md §5.3 (Repository interfaces): `UserRepository` gains `List`, `Create`, `Update`, `Delete`; `CredentialRepository` gains `ListByUser`.
- init.md §5.4 (Provider abstraction): `provider.Provider` gains `VerifyKeys`.
- init.md §5.5 (Services): `CredentialService` and `UserService`.
- init.md §5.6 (HTTP surface): `/api/provider-keys` and `/api/admin/users`; `/api/me` returns `isAdmin`.
- init.md §6.2 (Routes): the onboarding gate, `/settings`, and an admin-only `/settings/admin` page linked from Settings ([settings.md](settings.md)).
- init.md §8 (Justfile): `seed email` and `seed-admin email` replace the credential recipes.
- investments.md §1 and §8: Alpaca keys are entered during onboarding; `seed-alpaca` is removed.

## 1. Decisions

| Topic            | Decision                                                                                                                                                                                                  | Why                                                                                                           |
| ---------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| Who enters keys  | Each allowed user, after signing in. The operator never sees them                                                                                                                                         | Users own their Plaid and Alpaca accounts and rate limits                                                     |
| Onboarding gate  | The app is unusable until Plaid keys are stored. Alpaca is required too unless the user taps **Skip Alpaca for now**, remembered per user in `localStorage` (`fin.alpaca-skipped.<userId>`); the gate is frontend-only | Plaid is essential; without Alpaca the backend already falls back to brokerage prices (`marketData: not_configured`) |
| Verification     | Keys are stored only after the provider accepts them: Plaid by creating a Link token with fin's redirect URI and products, Alpaca by fetching the latest `SPY` trade                                       | Catches wrong keys, an unregistered redirect URI and missing products at entry instead of at first bank link |
| Switching Plaid  | Changing the Plaid client ID or environment is refused while the user has connections; rotating the secret is allowed                                                                                     | Access tokens belong to the client and environment that created them                                          |
| Storage          | `user_provider_credentials` rows hold only the encrypted client ID and secret ([credential-encryption.md](credential-encryption.md)); secrets never appear in a DTO                    | Plaid's Developer Policy requires the client ID and secret to be encrypted in storage                          |
| Admin            | `users.is_admin boolean NOT NULL DEFAULT false`. The first admin is bootstrapped with `just seed-admin <email>` against the target `DATABASE_URL`                                                         | One flag is enough for a handful of users                                                                     |
| Admin guardrails | Admins cannot demote or delete themselves. A user's email can change only before their first sign-in; afterwards remove and re-add them                                                                  | Prevents lock-out, and an email change after sign-in would hand someone else's data to a new Google account   |
| Removal          | Deleting a user cascades every row they own: sessions, keys, connections, accounts, transactions, investments and OAuth grants                                                                           | Same as removing a row by hand before                                                                         |

## 2. Data

`000017_add_users_is_admin` adds `is_admin boolean NOT NULL DEFAULT false` to `users`. `domain.User` gains `IsAdmin`; `domain.UserOverview` embeds `User` with `PlaidConfigured` and `AlpacaConfigured`, selected with `EXISTS` subqueries for the admin list.

`UserRepository.Create` and `Update` map a unique violation on `lower(email)` to `domain.ErrConflict`. `Delete` returns `domain.ErrNotFound` when no row matched.

## 3. Backend

`provider.Provider.VerifyKeys(ctx, creds, userID, redirectURI)` creates a Link token exactly like a new connection. Plaid `API_ERROR`, `RATE_LIMIT_EXCEEDED`, `INSTITUTION_ERROR` and transport failures are `domain.ErrUnavailable`; every other Plaid error is `domain.ErrInvalidKeys` carrying Plaid's message. `marketdata.Provider.VerifyKeys` maps Alpaca 401 and 403 to `ErrInvalidKeys` and other failures to `ErrUnavailable`.

`CredentialService.SavePlaid` trims input, checks the switching rule, verifies and upserts. `SaveAlpaca` verifies and upserts with environment `production`. `UserService` applies the admin guardrails; listing reads the repository directly.

`ErrInvalidKeys` maps to 422 with the provider's reason as the problem detail.

| Method | Path                         | Notes                                                                                                        |
| ------ | ---------------------------- | ------------------------------------------------------------------------------------------------------------ |
| GET    | `/api/provider-keys`         | `{plaid: {configured, environment, clientId}, alpaca: {configured}, plaidRedirectUri}`; secrets never appear |
| PUT    | `/api/provider-keys/plaid`   | `{environment, clientId, secret}`; 422 rejected, 409 switching with connections, 503 outage                  |
| PUT    | `/api/provider-keys/alpaca`  | `{keyId, secretKey}`; 422 rejected, 503 outage                                                               |
| GET    | `/api/admin/users`           | Paginated `AllowedUser` (`signedIn`, `plaidConfigured`, `alpacaConfigured`), ordered by email                |
| POST   | `/api/admin/users`           | `{email, isAdmin}` → 201; 409 duplicate                                                                      |
| PUT    | `/api/admin/users/{userId}`  | `{email, isAdmin}`; 409 for the guardrails                                                                   |
| DELETE | `/api/admin/users/{userId}`  | 204; 409 for yourself                                                                                        |

`/api/admin` is a nested huma group whose `RequireAdmin` middleware runs after `RequireSession` and answers 403 for non-admins.

## 4. Frontend

`AuthenticatedLayout` loads `/api/me` and `/api/provider-keys`. Until Plaid is configured, and Alpaca is configured or skipped, it renders the onboarding screen (no tab bar) with step-by-step instructions and a form per provider; saving updates the cached status, so the app opens as soon as both are stored.

The Plaid instructions cover creating a dashboard account, copying the client ID and Sandbox or Production secret from Developers → Keys, adding the exact `plaidRedirectUri` under Developers → API → Allowed redirect URIs (HTTPS, or `http://localhost` in Sandbox only), applying for the free Trial plan or Pay-as-you-go with Transactions and Investments for real banks, and completing the compliance profile for OAuth banks. The Alpaca instructions cover a free Paper account and generating a key pair from the dashboard's API Keys panel; the free Basic market data plan is enough.

`/settings/keys` (titled **Provider keys**) reuses the same forms to rotate keys later and opens from the **Provider keys** row on **Settings** ([settings.md](settings.md)). The old `/keys` path redirects there. Admins get an **Admin** row on Settings (kept out of the tab bar) that opens `/settings/admin` (the old `/admin` redirects there), listing allowed users with add, edit and remove dialogs; the UI disables the email of users who have signed in and the admin toggle and removal for the current user.

## 5. Operations

- Run migrations before rolling out, then bootstrap the first admin once: `DATABASE_URL=<production> just seed-admin a@tahmid.io` (or `UPDATE users SET is_admin = true WHERE lower(email) = lower('a@tahmid.io');`).
- Existing users keep any stored keys; users without Plaid keys, or without Alpaca keys who have not skipped it on that device, see onboarding on their next visit.
- Each user's Plaid dashboard must list `<PUBLIC_URL>/connections/oauth` as an allowed redirect URI; verification fails with Plaid's message until it does.

## 6. Verification

- Unit tests: Plaid key error classification, Alpaca 401/403 handling, the switching rule and trimming in `CredentialService`, admin guardrails in `UserService`, the provider-keys DTO never exposing secrets, and `/api/admin` returning 401/403/200 by session and role.
- Manual: sign in as a user without keys and complete onboarding with Sandbox Plaid keys and Alpaca paper keys; enter a wrong secret and see Plaid's reason; as an admin add, promote, rename (before sign-in) and remove a user.
