# Paid-back transactions and notes

Sometimes the person pays for someone else, such as a $13.12 McDonald's order, and is paid right back. The charge is real, but it isn't their spending. They can mark a transaction **Paid back** and add a note. A paid-back transaction stays in every transaction list but stops counting toward spending and budgets. Conventions from [STYLEGUIDE.md](../../STYLEGUIDE.md) apply unchanged.

## Changes to earlier plans

- [init.md](init.md) §4 Database: migration `000035_add_transaction_excluded_and_note`.
- [init.md](init.md) §5.3 Repository interfaces: `TransactionRepository.SetExcluded` and `SetNote`.
- [init.md](init.md) §5.6 HTTP surface: `PUT /api/transactions/{transactionId}/excluded` and `/note`; `Transaction` gains `excluded` and `note`.
- [budgets.md](budgets.md) §3, [budget-transactions.md](budget-transactions.md) and [budget-history.md](budget-history.md): a budget never counts a paid-back transaction.
- [categories.md](categories.md) and [home-range.md](home-range.md): spending by category and cash flow on Home leave paid-back transactions out.
- [mcp.md](mcp.md): transactions carry `excluded` and `note`; `exclude_transfers` also leaves out paid-back transactions.

## Data

`000035_add_transaction_excluded_and_note` adds `transactions.excluded boolean NOT NULL DEFAULT false` and `transactions.note text`. Sync never writes either column; a posted transaction inherits both from the pending transaction it replaces.

## Behavior

- Budgets (current period, history and their transaction lists), spending by category and cash flow skip rows where `excluded` is true.
- Marking or unmarking runs the budget check, like a category change.
- A note is trimmed, up to 500 characters; blank removes it. It does not affect any total.

## API

- `PUT /api/transactions/{transactionId}/excluded` with `{excluded}` returns the `TransactionDetail`.
- `PUT /api/transactions/{transactionId}/note` with `{note}` (null or blank removes it) returns the `TransactionDetail`; 422 over 500 characters.
- Both return 404 for another person's transaction.

## Frontend

- The transaction page's Amount section has a **Paid back** switch and an inline **Note** field that saves on Done or when it loses focus. A paid-back amount is struck through.
- In transaction lists a paid-back row's amount is struck through and its subtitle starts with "Paid back". When a transaction has a note, the subtitle shows the note instead of the account name.
