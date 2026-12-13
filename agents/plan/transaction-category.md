# Changing a transaction's category

Plaid's category is sometimes wrong: a Zelle payment to a business named "HEALTHY CHOICE GF LLC" came back as `FOOD_AND_DRINK` and counted toward a food budget. The person can change a transaction's category in fin; the change survives every later sync and feeds budgets, spending by category, cash flow and the MCP tools. Conventions from [STYLEGUIDE.md](../../STYLEGUIDE.md) apply unchanged.

## Changes to earlier plans

- [init.md](init.md) §4 Database: migration `000027_add_transaction_category_override`.
- [init.md](init.md) §5.3 Repository interfaces: `TransactionRepository.SetCategory`.
- [init.md](init.md) §5.5 Services: `TransactionService`; sync keeps a person's category through upserts and from a pending transaction to its posted one.
- [init.md](init.md) §5.6 HTTP surface: `PUT /api/transactions/{transactionId}/category`; `Transaction` gains `categoryEdited`.
- [budgets.md](budgets.md) §3 and [categories.md](categories.md): "category" means the effective category below.

## Data

`000027_add_transaction_category_override` adds two nullable `text` columns to `transactions` and backfills one:

- `provider_category`: the category from the bank, rewritten on every sync.
- `category_override`: the person's choice, or null.
- `category` stays the effective value, `COALESCE(category_override, provider_category)`, so every existing query (budgets, summaries, the MCP query builder) needs no change.

The upsert writes `provider_category` from Plaid and sets `category = COALESCE(transactions.category_override, EXCLUDED.provider_category)`. A newly inserted posted transaction whose Plaid `pending_transaction_id` names an existing pending row inherits that row's override; sync upserts before it removes the pending row. The down migration restores `category` from `provider_category` for overridden rows before dropping the columns.

## API

- `PUT /api/transactions/{transactionId}/category` with `{category}`: one of the 13 spending categories of budgets.md §3 or `TRANSFER_OUT`, `TRANSFER_IN`, `INCOME`, `LOAN_PAYMENTS`, `LOAN_DISBURSEMENTS`; `null` resets to the bank's. Returns the `TransactionDetail`; 404 for another user's transaction; 422 for an unknown category.
- `TransactionService.SetCategory` updates the row, then runs `BudgetService.Check`, logging rather than returning its error, so recategorizing into an over-budget category alerts like a sync would.

## Frontend

- The transaction page's **Category** row is a select with **Spending** and **Not spending** groups; when the category was changed it shows "Changed by you" and offers **Use the bank's category** first. The Details footer says transfers, income and loan payments don't count toward budgets or spending.
- `useSetTransactionCategory` invalidates all finance data, so budgets, spending and lists update at once.

## Verification

- Handler tests: change and reset round-trip with `categoryEdited`, budget check called each time and its failure not failing the request, 404 for another user, 422 for an unknown category.
- Against Postgres: a $60 Zelle in `FOOD_AND_DRINK` raises a $100 weekly food budget from $64 to $124; changing it to `TRANSFER_OUT` brings it back to $64; a re-sync keeps the override; a pending row's override carries to the posted row; reset restores `FOOD_AND_DRINK`; the down and up migrations both apply.
