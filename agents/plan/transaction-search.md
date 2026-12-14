# Transaction search and collapsible days

The Transactions tab gains a search button that filters the list by text, amount and date, and every day of a transaction list can be collapsed under its date. Conventions from [STYLEGUIDE.md](../../STYLEGUIDE.md) apply unchanged.

## Changes to earlier plans

- [init.md](init.md) transactions API: `GET /api/transactions` takes `search`, `from`, `to`, `minAmount` and `maxAmount`.
- [transaction-map.md](transaction-map.md): the search button shows in the list view only; the map is unchanged.

## API

- `search` (up to 100 characters, trimmed) matches transactions whose name or merchant contains it, case-insensitively, with `%` and `_` taken literally. When it reads as an amount once `$` and `,` are removed (`64`, `$12.50`, `1,064`), a transaction of exactly that amount, in or out, matches too.
- `from` and `to` are inclusive `posted_on` days.
- `minAmount` and `maxAmount` are non-negative decimals with at most two places, compared against the amount's absolute value, so they find money in and out alike.
- Filters combine with each other and with the existing account, category and subscription filters. A malformed date or amount is a 422.
- `TransactionFilter` gains `Search`, `SearchAmount`, `From`, `To`, `MinAmount` and `MaxAmount`; `ListByUser` and its count apply them in SQL.

## Frontend

- A magnifier button in the Transactions header opens a search card (`?searching=1`). It holds a text box for name, merchant or `$` amount, **From** and **To** date pickers, **Min $** and **Max $**, and a **Search** button. Submitting writes the filled fields to the URL (`search`, `from`, `to`, `minAmount`, `maxAmount`, with `$` and `,` stripped from amounts), so a search survives opening a transaction and coming back.
- While searching, the button becomes an ✕ that closes the card and clears every search field. With no results, the empty state says nothing matched.
- Every day header in a transaction list (Transactions, budgets, categories, subscriptions) is a button with a ^ chevron. Tapping it collapses that day to one line: the date, the number of transactions and the day's net total (when the day has one currency). Collapsing is per day and not remembered across visits.

## Verification

- Handler tests: each parameter reaches the repository filter, a `$1,064.5` search also sets the amount, and malformed dates and amounts get 422.
- Manual against Postgres: text matches name and merchant case-insensitively, `%` and `_` match literally, a `$130` search finds the $130 purchase, and date and amount ranges combine.
