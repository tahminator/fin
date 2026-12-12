# fin

Personal finance tracking with a Go API, Postgres, Plaid and an installable React PWA.

## Local setup

Install Go, Node, pnpm, just, Docker, golangci-lint, golang-migrate and jq. Docker must be running.

1. Copy `.env.example` to `.env` and fill in the Google OAuth client ID and secret. Generate a persistent `SECRET_KEY` using the command in the example. Do not change or lose it: stored Plaid access tokens cannot be decrypted without it.
2. Register `http://localhost:5173/auth/google/callback` with the Google OAuth web client. Add each local user as a Google test user if the OAuth app is in testing mode.
3. Run `just install`, `just db` and `just migrate`.
4. Allow each user with `just seed <email>`, or `just seed-admin <email>` to also make them an admin. Admins open the Admin page from the link at the bottom of Home, where they add, edit and remove allowed users. After signing in, each user enters their own Plaid and Alpaca keys on the onboarding screen, which explains how to create both accounts and which redirect URI to register with Plaid; fin checks the keys with each provider before saving them.
5. Run `just dev` and open `http://localhost:5173`. Mobile browsers must install the app using the on-screen guide before signing in; desktop browsers can use fin directly or install it through the browser. For development in a browser tab, set `VITE_SKIP_INSTALL_GATE=true` in `js/.env.local` and restart Vite.

The local Postgres container listens on port 5433. `just --list` shows all available commands. `just lint` runs Go and frontend checks; `just test` runs backend tests. To use your own Postgres instead of the Docker container, set `DATABASE_URL` and run `just dev --no-db`, which skips `just db` but still runs migrations, codegen, the API and web against it.

For optional local sample data, after migrating run `just seed-dev your-google-email@example.com`. It uses `DATABASE_URL` from `.env` and requires `psql`. The script creates the allowed user if needed and adds a fictional bank connection, accounts and transactions; rerunning it does not duplicate them or replace existing data. The sample connection has no usable Plaid token: do not sync or reauthenticate it. Set `SYNC_CRON=off` locally to avoid scheduled sync attempts. The script is never run automatically and must not be used against production.

The frontend uses React Router with an explicit route table in `js/src/router.ts`. `js/src/app` mirrors the URL structure, with page entry points named `name.Page.tsx`; `_`-prefixed files and directories are implementation details rather than routes.

## Operations

`SYNC_CRON` controls scheduled account refreshes. The default is `*/15 * * * *`; use `off` to disable scheduled refreshes. Users can also refresh manually. Re-authentication requirements appear in the app after a sync detects them.

**Edit accounts** on an active connection reopens Plaid Link in update mode with Account Select, so users can share additional accounts or stop sharing existing ones without relinking. Completing it syncs the connection and deletes de-selected accounts and their transactions from fin. Whether individual accounts can be de-selected depends on the Account Select setting of the Link customization in each user's Plaid dashboard; when it shares all accounts, Link only confirms the full account list.

The server listens on `:8080`; `/openapi.json` and `/swagger` expose the API schema. The same listener serves `/healthz` (liveness), `/readyz` (Postgres check) and `/metrics` (Prometheus). Block `/metrics` at the ingress because metrics include per-user data.

Run migrations explicitly with `just migrate`; the server never applies migrations on startup. `just docker-build` builds the runtime image without migrations. Before deploying, apply migrations separately with the golang-migrate CLI against the target database.

Production requires a public HTTPS URL, a cookie domain, secure cookies and Google OAuth credentials. Register the production Google callback at `<PUBLIC_URL>/auth/google/callback`. Bootstrap the first admin once with `just seed-admin <email>` against the production `DATABASE_URL`; admins manage everyone else from the Admin page. Each user registers `<PUBLIC_URL>/connections/oauth` as an allowed redirect URI in their own Plaid dashboard. Protect the database and backups: Plaid access tokens are encrypted, but the Plaid and Alpaca secrets users enter are stored in plaintext.

Push notifications for budget alerts are off until `VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY` and `VAPID_SUBJECT` are all set; in-app alerts work either way. Generate the key pair once per environment with `just vapid-keys` and set `VAPID_SUBJECT` to `mailto:<operator email>` or an `https://` URL. Rotating the keys invalidates every subscription, so users must turn alerts on again.

## CI/CD

GitHub Actions (`.github/workflows/ci.yaml`) runs on pull requests and `main`: Go lint, format and tests; frontend codegen, check and build; and a migration up/down cycle against a disposable Postgres container. When all three pass, it builds one `linux/amd64` image. Pull requests push `tahminator/fin:staging-<short-sha>` and `sha-<sha>` and comment the tags on the PR; nothing is deployed. `main` pushes `<short-sha>` and `sha-<sha>`, then creates the next plain `X.Y.Z` Git tag (the first is `1.0.0`).

The tag push starts `.github/workflows/cd.yaml`. The tag points at a release commit whose parent is the `main` commit that was built, so CD promotes the parent SHA's image to `<version>` and `latest`, runs `just migrate` against `PRODUCTION_MIGRATION_DATABASE_URL`, then opens and merges the image-tag PR in `tahminator/k8s-personal`. Flux applies it; CI never touches the cluster, and a merged manifest update does not prove the app is healthy.

Secrets are repository-level: `DOCKER_HUB_PAT`, `_GITHUB_APP_APP_ID`, `_GITHUB_APP_INSTALLATION_ID` and `_GITHUB_APP_PEM_CONTENT` (shared), plus `PRODUCTION_MIGRATION_DATABASE_URL` for CD. Application runtime secrets belong in the SOPS-managed Kubernetes manifest, not CI.

`backendTest` installs golangci-lint through the pipeline setup action, and the migration test runs `LocalPostgresClient` with Postgres 19 because fin's migrations use `uuidv7()`. Both require `@tahminator/pipeline` 1.0.105 or later. See `agents/plan/init.md` §12 for the full contract and prerequisites.
