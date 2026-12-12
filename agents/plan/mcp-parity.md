# MCP parity with the app

Closes the gaps between what the fin app shows or does and what the MCP server exposes: budgets (read and write), spending by category as Home counts it, Home's net worth, per-security market prices, and bank error details.

## Changes to earlier plans

- [mcp.md](mcp.md) §1 (Decisions, Scopes): a third scope, `fin:budgets`, for the budget write tools.
- [mcp.md](mcp.md) §4 (consent) and §11 (frontend): the consent page lists each optional scope with its own checkbox; `/apps` shows "Read + refresh + budgets".
- [mcp.md](mcp.md) §6 (Tools): new tools and fields below; the server instructions say which problems only the person can fix in the app.
- [mcp.md](mcp.md) §10 (metrics): `MCPTool` gains five values (18 tools).
- [budgets.md](budgets.md): budgets are readable and, with `fin:budgets`, writable over MCP.

## Scope

- `fin:budgets` lets an app create, change and delete budgets, nothing else. It is in `scopes_supported` and the `WWW-Authenticate` challenge, so clients request it by default; the person can untick it at consent. Existing grants keep their scopes, so a client re-authorizes to get it.
- The consent footnote reads "it cannot change anything in fin except your budgets" when the scope is ticked.

## Tools

| Tool | Scope | Input | Output |
| --- | --- | --- | --- |
| `list_budgets` | `fin:read` | none | each budget: `id`, `category` (null for all spending), `period`, `amount`, `currency`, current `period_start` and `period_end` (inclusive), `spent`, `remaining`, `over` |
| `create_budget` | `fin:budgets` | `category` (a spending category or `ALL_SPENDING`, the default), `period`, `amount`, `currency` | the budget as in `list_budgets` |
| `update_budget` | `fin:budgets` | `budget_id`; any of `category`, `period`, `amount`, `currency` (omitted fields keep their values) | the budget |
| `delete_budget` | `fin:budgets` | `budget_id` | `deleted` id. `destructiveHint: true` |
| `spending_by_category` | `fin:read` | `days` (1–365, default 30), `exclude_account_ids` | `from`, `to`, and per currency the categories (`UNCATEGORIZED` for none) with net `spent`, largest first |

- Budget writes go through `BudgetService`, so validation, the 50-budget cap, duplicate checks and over-budget alerts behave as in the app. Invalid input and conflicts are `invalid_params` with the service's message.
- `spending_by_category` uses `SummaryRepository.SpendingByCategory` with investment accounts excluded, so its numbers equal the Home screen's ([categories.md](categories.md)).

## Changed tools

- `get_balances` accepts `exclude_account_types`; `["investment"]` matches Home's net worth.
- `get_investment_performance` positions carry `market_price_change`, `market_price_change_percent` and, when `security_id` is set, `market_price_points`.
- `list_connections` adds `last_error` and `status_changed_at`.

## Fixing things in the app

Tools never fix banks or keys. Field descriptions and the server instructions tell the assistant to send the person to the app: `needs_reauth` or a `last_error` is fixed under Connections (Reconnect, or remove and link again); `market_data: not_configured` means adding Alpaca keys from the key button in the toolbar.
