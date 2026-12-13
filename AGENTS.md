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

## Working with the plans

- Check the relevant plan before changing behavior, and update the plan in the same change when behavior deliberately differs from it.
- New features get their own file in `agents/plan/` instead of growing `init.md`. A new plan lists the sections of earlier plans it changes.
- Plans describe intended design; not everything in them is implemented yet.

## Pull requests

- Fill in [.github/pull_request_template.md](.github/pull_request_template.md): summary, testing, and mobile screenshots.
- A PR that adds or changes UI must embed mobile screenshots of every new or changed screen, dialog, and state (loading, empty, and error included when they changed). A PR without them is not ready for review. Write "No UI changes" when nothing visible changed.
- Capture them in a real browser (such as Playwright) at a 390x844 viewport with `deviceScaleFactor: 2`, once with `colorScheme: "light"` and once with `colorScheme: "dark"`. Mock the API when there is no backend with data.
- To embed them, commit the PNGs under `agents/screenshots/<branch>/` and reference each by commit SHA: `https://raw.githubusercontent.com/tahminator/fin/<sha>/agents/screenshots/<branch>/<name>.png`. Then delete the directory in a later commit so the images stay out of the tree. After a rebase or force-push, update the SHAs in the PR description, since the old commits are no longer part of the PR.
