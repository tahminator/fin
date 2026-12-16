# AGENTS.md

fin is a personal finance tracker: a Go backend (`./`), a Vite + React PWA (`./js/`), Postgres migrations (`./db/`) and the container build (`./infra/`).

## Read first

- [STYLEGUIDE.md](STYLEGUIDE.md): engineering conventions and hard rules (no comments, natural blank lines, layering, lint, tests). Follow it for every change.
- [agents/plan/](agents/plan): build plans, the source of truth for behavior, endpoints, configuration, milestones and deployment.
  - [init.md](agents/plan/init.md): the base application, CI/CD included.
  - [mcp.md](agents/plan/mcp.md): the MCP server and its OAuth authorization server at `/mcp`.
  - [investments.md](agents/plan/investments.md): investment sync, Alpaca market data and the Investments tab.
  - [onboarding.md](agents/plan/onboarding.md): per-user Plaid and Alpaca keys entered during onboarding, and the admin-managed allow-list.
  - [budgets.md](agents/plan/budgets.md): category budgets, over-budget alerts in the app, and Web Push notifications.
  - [categories.md](agents/plan/categories.md): spending by category on Home and the per-category transactions page.
  - [account-edit.md](agents/plan/account-edit.md): account nicknames, the Edit account page and the one rule for an account's logo.
  - [method-metrics.md](agents/plan/method-metrics.md): per-route and per-repository-method call counts and latency in Prometheus.
  - [home-range.md](agents/plan/home-range.md): the time range picker on Home for cash flow and spending by category.
  - [terms.md](agents/plan/terms.md): the operator terms every user accepts before using fin, enforced by the API, MCP server and scheduled sync.
  - [credential-encryption.md](agents/plan/credential-encryption.md): Plaid and Alpaca client IDs and secrets encrypted at rest.
  - [account-deletion.md](agents/plan/account-deletion.md): self-service hard deletion of an account, including Plaid item removal.
  - [budget-transactions.md](agents/plan/budget-transactions.md): the per-budget page listing the transactions counted toward it in the current period.
  - [budget-history.md](agents/plan/budget-history.md): past weeks and months of a budget, with a history chart and each period's transactions.
  - [transaction-category.md](agents/plan/transaction-category.md): changing a transaction's category, kept across syncs.
  - [settings.md](agents/plan/settings.md): the Settings page behind the toolbar cog, holding theme, provider keys, MCP and sign out.
  - [subscriptions.md](agents/plan/subscriptions.md): recurring charges from Plaid, the Subscriptions row on Home, adding and removing subscriptions, and the MCP `find_recurring` tool.
  - [transaction-map.md](agents/plan/transaction-map.md): transaction locations from Plaid and the map view on Transactions.
  - [transaction-search.md](agents/plan/transaction-search.md): searching transactions by text, amount and date, and collapsing a day of transactions.
  - [mcp-write.md](agents/plan/mcp-write.md): MCP write tools behind the `fin:write` scope: set a transaction's category, create and edit budgets, mark subscriptions.
  - [net-worth-history.md](agents/plan/net-worth-history.md): daily account balance snapshots and the net worth chart on Home.
  - [transaction-import.md](agents/plan/transaction-import.md): importing older transactions from a bank's CSV export (TD Bank first), never replacing synced data.
  - [custom-categories.md](agents/plan/custom-categories.md): your own categories inside a bank category, filled by merchant keyword rules or by hand, with their own budgets.
  - [paid-back.md](agents/plan/paid-back.md): marking a transaction paid back so it stays listed but leaves spending and budgets, and notes on transactions.

## Working with the plans

- Check the relevant plan before changing behavior, and update the plan in the same change when behavior deliberately differs from it.
- New features get their own file in `agents/plan/` instead of growing `init.md`. A new plan lists the sections of earlier plans it changes.
- Plans describe intended design; not everything in them is implemented yet.

## Pull requests

- Database migrations go in DB-only PRs (any number of migrations, nothing else), merged before the app PR that uses them. Follow [Database changes](STYLEGUIDE.md#database-changes) in STYLEGUIDE.md, including the one-open-DB-PR merge queue; CI fails a PR that mixes migrations with other files or collides on a migration number.

- Fill in [.github/pull_request_template.md](.github/pull_request_template.md): summary, testing, and mobile screenshots.
- A PR that adds or changes UI must embed mobile screenshots of every new or changed screen, dialog, and state (loading, empty, and error included when they changed). A PR without them is not ready for review. Write "No UI changes" when nothing visible changed.
- Capture them in a real browser (such as Playwright) at a 390x844 viewport with `deviceScaleFactor: 2`, once with `colorScheme: "light"` and once with `colorScheme: "dark"`. Mock the API when there is no backend with data.
- Never commit PR screenshots, not even temporarily: they stay in git history. The only committed screenshots are the README's, in `screenshots/`, taken with demo data. Upload each PNG the way the web editor does and embed the returned `https://github.com/user-attachments/assets/...` URL:

  ```sh
  curl -sS -X POST \
    "https://uploads.github.com/user-attachments/assets?name=home-light.png&content_type=image/png&repository_id=$(gh api repos/tahminator/fin --jq .id)" \
    -H "Authorization: Bearer $(gh auth token)" -H "Accept: application/json" \
    --data-binary @home-light.png
  ```

  The endpoint is undocumented and may change. If it fails, or your environment can't reach it, share the screenshots where the requester can see them, such as the chat or thread that asked for the PR, and say in the PR's Mobile screenshots section where they are.
