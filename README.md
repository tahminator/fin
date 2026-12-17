> [!NOTE]
> Moved to [tahminator/forthepeople](https://github.com/tahminator/forthepeople).

<a id="readme-top"></a>

<h1>
  <a href="https://fin.tahmid.io">
    <img src="js/public/logo.svg" alt="Logo" width="40" height="40" align="absmiddle">
  </a>
  <a href="https://fin.tahmid.io">
    fin
  </a>
</h1>

[![PROD VERSION](https://img.shields.io/badge/dynamic/json?label=PROD%20VERSION&query=$.version&style=flat&url=https://fin.tahmid.io/version)](https://fin.tahmid.io/version)
[![GO](https://img.shields.io/badge/Go-1.27-00add8?style=flat&logo=go&logoColor=white)](https://go.dev/)
[![REACT](https://img.shields.io/badge/React-19-61dafb?style=flat&logo=react&logoColor=black)](https://react.dev/)
[![POSTGRES 18+](https://img.shields.io/badge/Postgres-18%2B-4169e1?style=flat&logo=postgresql&logoColor=white)](https://www.postgresql.org/)

<div align="center">
  <img src="screenshots/home.png" alt="Home: net worth, cash flow and spending" width="24%">
  <img src="screenshots/investments.png" alt="Investments: portfolio chart and holdings" width="24%">
  <img src="screenshots/spending.png" alt="Spending by category" width="24%">
  <img src="screenshots/budgets.png" alt="Monthly budgets" width="24%">
</div>

<p align="center"><sub>Screenshots use demo data.</sub></p>

fin is a self-hosted personal finance tracker. It pulls your bank, card and brokerage accounts in through [Plaid](https://plaid.com/), prices your investments with [Alpaca](https://alpaca.markets/) market data, and shows it all in an installable mobile-first PWA. Each user brings their own Plaid and Alpaca keys.

## Features

- Net worth, cash flow and spending by category on Home, with a 1D to ALL time range picker
- Transactions across every account, filterable by account and category
- Investment holdings and portfolio performance, with live prices when Alpaca keys are set
- Monthly category budgets with in-app and Web Push alerts when you go over
- Account nicknames and card art
- Background sync every 15 minutes, plus manual refresh and in-app reauth prompts
- An [MCP](https://modelcontextprotocol.io/) server at `/mcp` (OAuth protected) so AI assistants can read your finances and, with your permission, recategorize transactions, manage budgets and mark subscriptions
- Admin-managed allow-list, operator terms, and self-service account deletion

## Structure

- The backend is written in [Go](https://go.dev/) with [Huma](https://huma.rocks/) for the OpenAPI-first HTTP API, and talks to [PostgreSQL](https://www.postgresql.org/), Plaid and Alpaca.
  - [Goto `internal/`](./internal/)
- The database schema is managed with [golang-migrate](https://github.com/golang-migrate/migrate) migrations.
  - [Goto `db/`](./db/)
- The frontend is a [React 19](https://react.dev/) + [Vite](https://vite.dev/) PWA with [Tailwind](https://tailwindcss.com/), [TanStack Query](https://tanstack.com/query) and a typed client generated from the OpenAPI schema.
  - [Goto `js/`](./js/)
- The container image is a multi-stage [Docker](https://www.docker.com/) build that serves the API and the built frontend from one binary.
  - [Goto `infra/`](./infra/)
- CI/CD runs on [GitHub Actions](https://github.com/features/actions). PRs build a staging image, `main` tags a release, and tags deploy to Kubernetes through a GitOps PR. Commenting `/try` on a PR deploys its image.
  - [Goto `.github/`](./.github/)
- Design docs for every feature live in [`agents/plan/`](./agents/plan/), and agent conventions in [`AGENTS.md`](./AGENTS.md) and [`STYLEGUIDE.md`](./STYLEGUIDE.md).

### Directory tree

```
fin
├── main.go, serve.go, openapi.go   # CLI entrypoint: serve, openapi
├── internal
│   ├── handler                     # HTTP handlers and request/response types
│   ├── service                     # business logic: sync, budgets, portfolio, auth
│   ├── repository                  # Postgres queries
│   ├── domain                      # core types
│   ├── provider/plaid              # Plaid client
│   ├── marketdata                  # Alpaca prices
│   ├── mcpserver, oauth            # MCP server and its OAuth authorization server
│   ├── push                        # Web Push notifications
│   ├── encryption                  # AES-GCM for stored credentials and tokens
│   └── config, server, metrics     # env config, router, Prometheus metrics
├── db                              # numbered up/down migrations
│   └── seed                        # optional local sample data
├── cmd                             # seed and sandbox helper commands
├── js                              # React PWA
│   └── src
│       ├── app                     # routes, mirroring the URL structure
│       ├── components              # shared UI
│       ├── lib                     # API client, queries, formatting
│       └── sw.ts                   # service worker
├── infra                           # Dockerfile and local Postgres compose file
├── agents/plan                     # feature plans
├── tools/nocomments                # lint rule: no code comments
├── .github                         # workflows, composite actions, scripts
└── Justfile                        # every dev command
```

## Setup

### Requirements

Go, Node, [pnpm](https://pnpm.io/), [just](https://github.com/casey/just), Docker, golangci-lint, golang-migrate and jq.

### Running locally

1. Copy `.env.example` to `.env`, fill in your Google OAuth client, and generate a `SECRET_KEY` with the command in the file. Keep that key: stored credentials can't be decrypted without it.
2. Register `http://localhost:5173/auth/google/callback` on the Google OAuth client.
3. Install, start Postgres and migrate:

   ```sh
   just install
   just db
   just migrate
   ```

4. Allow yourself in, optionally with sample data:

   ```sh
   just seed-admin you@example.com
   just seed-dev you@example.com   # fictional accounts and transactions
   ```

5. Run `just dev` and open http://localhost:5173. After signing in, enter your Plaid and Alpaca keys on the onboarding screen.

> [!TIP]
> Mobile browsers must install the PWA before signing in. To use a desktop tab during development, set `VITE_SKIP_INSTALL_GATE=true` in `js/.env.local`. Set `SYNC_CRON=off` to stop scheduled syncs, which the seeded sample connection can't do.

### Commands

```sh
just dev          # Postgres, migrations, codegen, API and web
just lint         # Go and frontend checks
just test         # backend tests
just migration x  # new migration pair
just --list       # everything else
```

## Deploying

The server listens on `:8080` and also serves `/openapi.json`, `/swagger`, `/healthz`, `/readyz` and `/metrics`. Block `/metrics` at the ingress because it includes per-user data.

- Migrations never run on startup. Apply them with `just migrate` against the target database first.
- Production needs a public HTTPS URL, a cookie domain, secure cookies and Google OAuth credentials with `<PUBLIC_URL>/auth/google/callback` registered.
- Bootstrap the first admin once with `just seed-admin <email>`. Admins manage everyone else from the Admin page.
- Each user registers `<PUBLIC_URL>/connections/oauth` as a redirect URI in their own Plaid dashboard.
- Web Push is off until `VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY` and `VAPID_SUBJECT` are set. Generate keys once with `just vapid-keys`.
- `SYNC_CRON` controls scheduled syncs (default `*/15 * * * *`, or `off`).

See [`agents/plan/init.md`](./agents/plan/init.md) for the full CI/CD contract and configuration.
