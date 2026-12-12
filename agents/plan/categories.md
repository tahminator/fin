# Spending by category

Home shows the last 30 days of spending grouped by category. Each category opens a pushed, swipe-back page listing that category's transactions.

## Changes to earlier plans

- [init.md](init.md) §5.6 HTTP surface: `GET /api/transactions` takes `category`.
- [init.md](init.md) §6.2 Routes: the Home route gains a `categories/:category` child, and `TransactionList` moves to `src/components` so Home and Transactions share it.

## API

- `GET /api/summary/categories` takes the same `days` (default 30), `excludeAccountId` and `excludeAccountType` as `GET /api/summary/cash-flow`. It returns `{ currencies: [{ currency, categories: [{ category, spent }] }] }`, with categories ordered largest spending first.
- `spent` is net spending: `-SUM(amount)` per Plaid primary category, so refunds reduce it. Categories that net to zero or less are left out. `INCOME`, `TRANSFER_IN`, `TRANSFER_OUT`, `LOAN_PAYMENTS` and `LOAN_DISBURSEMENTS` are excluded, matching budgets. Transactions without a category form a `null` bucket.
- `GET /api/transactions?category=FOOD_AND_DRINK` lists one category; `category=UNCATEGORIZED` lists transactions without one.

## Frontend

- Home: after the cash flow card, a **Spending · Last 30 days** list per currency, each row showing the category, its share of the total and the amount. Hidden accounts are left out, as in the cash flow card.
- Tapping a row opens `/categories/:category` (`UNCATEGORIZED` for the `null` bucket) in a `DetailPanel` over Home, with hidden accounts carried as `hide` search params. It shows the category's 30-day total and every transaction in that category, newest first. Transactions open at `/categories/:category/:transactionId`, whose back button returns to the category.
- The Home tab stays active on category pages.
