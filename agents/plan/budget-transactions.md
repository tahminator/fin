# Budget transactions

Each budget opens a page that shows what was spent in its current period: every transaction counted toward it, newest first, grouped by day, with the merchant, the account and the amount. Conventions from [STYLEGUIDE.md](../../STYLEGUIDE.md) apply unchanged.

## Changes to earlier plans

- [budgets.md](budgets.md) §4.1 Repositories: `BudgetRepository` gains `ListTransactions`.
- [budgets.md](budgets.md) §4.4 HTTP surface: `GET /api/budgets/{budgetId}/transactions`.
- [budgets.md](budgets.md) §5.1 Budgets: tapping a budget row opens its page instead of the edit dialog; editing and deleting move to that page's **Edit** button.

## API

- `GET /api/budgets/{budgetId}/transactions` returns `Page[Transaction]`, the same DTO as `GET /api/transactions`, ordered by `postedOn` then `id`, newest first. It takes `page` and `pageSize`.
- It lists exactly the transactions that make up the budget's `spent` (budgets.md §3): the budget's currency, `posted_on` in the current period, the budget's category (any category for an overall budget), pending included, and `INCOME`, `TRANSFER_IN`, `TRANSFER_OUT`, `LOAN_PAYMENTS` and `LOAN_DISBURSEMENTS` left out. Refunds are listed as inflows, which is why they lower `spent`.
- The period window and the matching rule are shared SQL fragments in `postgres/budget.go`, so the list and `ListWithSpending` cannot drift apart.
- `BudgetService.Transactions` checks the budget with `Get` first, so another user's budget is a 404 rather than an empty list.

## Frontend

- Routes: `/budgets/:budgetId` (lazy) as a `DetailPanel` over `/budgets`, and `/budgets/:budgetId/:transactionId` for a transaction, whose back button returns to the budget. The Budgets tab stays active.
- The page header is the budget's name with an **Edit** button that opens the existing edit dialog; deleting from it returns to `/budgets`.
- A summary card shows the period (`This week · Dec 7 – Dec 13`), `spent of amount`, the progress bar (destructive when over) and the amount left or over.
- Below it, the shared `TransactionList` groups the transactions by day with **Load more** paging. With none, an empty state says nothing was spent this week or month.
- The budget itself comes from the cached `useBudgets` list, so the page needs no single-budget endpoint. `useBudgetTransactions` is an infinite query, invalidated by budget mutations and by `invalidateFinanceData` after a sync.

## Verification

- Handler tests: the owner gets the transactions in order and paged; another user gets 404; a malformed ID gets 422.
- Manual: a $100 weekly Food and drink budget with $64 spent lists exactly the transactions adding up to $64; a transfer or loan payment in the same week is not listed.
