# MCP write tools

Assistants connected to fin's MCP server can fix what they find instead of only reporting it: change a transaction's category, create or edit a budget, and mark or unmark a subscription. Every write goes through the same service the fin app uses, so budget alerts, category overrides and subscription streams behave exactly as they do in the app. Conventions from [STYLEGUIDE.md](../../STYLEGUIDE.md) apply unchanged.

## Changes to earlier plans

- [mcp.md](mcp.md) Decisions, Scopes: a third scope, `fin:write`, for the write tools. Discovery, the `WWW-Authenticate` challenge, `scopes_supported` and the authorize default (empty scope → all three) include it.
- [mcp.md](mcp.md) Decisions, Plaid isolation: `mcpserver` gains three narrow interfaces, `CategoryWriter`, `BudgetWriter` and `SubscriptionWriter`, satisfied by `TransactionService`, `BudgetService` and `SubscriptionService`. None of them can link, reconnect or remove a bank, and none can delete a budget. `depguard` still forbids importing `internal/service`.
- [mcp.md](mcp.md) Consent: requested optional scopes each get a checkbox ticked by default. `fin:write` reads "Edit categories, budgets and subscriptions". With it ticked the footnote says the app cannot connect, reconnect or remove banks, or delete anything in fin.
- Settings → Connected apps: a grant's subtitle lists its extras, such as "Read + refresh + edit".
- [budgets.md](budgets.md) "Not in this plan": budgets are now in MCP tools.

## Tools

| Tool                       | Scope       | Service call                                     | Notes                                                                                                                                                |
| -------------------------- | ----------- | ------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| `list_budgets`             | `fin:read`  | `BudgetService.List`                             | Every budget with its current period, spent, remaining and over                                                                                      |
| `set_transaction_category` | `fin:write` | `TransactionService.SetCategory`                 | `category` is one of the 18 Plaid primary categories, or null to use the bank's again. Returns the transaction and `category_edited`. Re-checks budgets |
| `create_budget`            | `fin:write` | `BudgetService.Create`                           | `category` left out means all spending. `period` monthly or weekly, positive decimal `amount`, 3-letter `currency` (upper-cased). At most 50 budgets |
| `update_budget`            | `fin:write` | `BudgetService.Update`                           | Changes `period`, `amount` or `currency`; fields left out keep their value. The category cannot change                                             |
| `set_subscription`         | `fin:write` | `SubscriptionService.SetTransactionSubscription` | Takes a transaction of the merchant, like the app's Subscription switch. Only outflows. Returns whether the merchant now counts as a subscription      |

Write tools are hidden from `tools/list` without `fin:write`, like `refresh_data` without `fin:sync`. Their annotations are `readOnlyHint: false`, `destructiveHint: false`, `openWorldHint: false`, and `idempotentHint` true except for `create_budget`.

Service errors reach the assistant as text: `ErrNotAllowed`, `ErrConflict` and `ErrInvalidBudget` return their message (for example "only money going out can be a subscription") and count as `invalid_params` in `fin_mcp_tool_calls_total`. All tools share the per-grant call limit.

Existing grants keep `fin:read` and `fin:sync` only. A client calling a write tool gets an error and must send the person back through consent to add `fin:write`.

## Not in this plan

Deleting budgets, adding or removing banks, editing account nicknames, and any write without the person asking for it. The server instructions tell assistants to change data only when the person asks.
