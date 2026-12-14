# Subscriptions

fin shows what a person pays for on repeat: Netflix, Spotify, a phone plan. Plaid detects the recurring charges with `/transactions/recurring/get`; fin stores them on every sync, shows a monthly total on Home and a page per subscription, and lets the person remove a wrong one or add a missed one. Every user runs on Plaid's Trial plan, which includes Recurring Transactions, so there is no detection of fin's own. Conventions from [STYLEGUIDE.md](../../STYLEGUIDE.md) apply unchanged.

A subscription is not a category. Netflix stays `ENTERTAINMENT` for budgets and spending; being a subscription is a separate fact about it.

## Changes to earlier plans

- [init.md](init.md) §4 Database: migration `000028_create_recurring_streams`.
- [init.md](init.md) §5.3 Repository interfaces: `RecurringStreamRepository`.
- [init.md](init.md) §5.4 Provider abstraction: `Provider.RecurringStreams`.
- [init.md](init.md) §1 Metric labels: provider operation `recurring_transactions`.
- [init.md](init.md) §5.5 Services: sync stores recurring streams after transactions; `SubscriptionService`.
- [init.md](init.md) §5.6 HTTP surface: `GET /api/subscriptions`, `GET /api/subscriptions/{subscriptionId}`, `DELETE /api/subscriptions/{subscriptionId}`, `POST /api/transactions/{transactionId}/subscription`; `GET /api/transactions` takes `subscriptionId`; `TransactionDetail` gains `subscriptionId`.
- [init.md](init.md) §6.2 Routes: the Home route gains `subscriptions` and `subscriptions/:subscriptionId` children.
- [mcp.md](mcp.md): `find_recurring` reads the stored streams instead of detecting series in Go; `recurring.go` and `RecurringCandidates` are deleted.

## Data

`000028_create_recurring_streams` creates one table holding both Plaid's streams and the person's own additions:

| Column                     | Type            | Notes                                                                                         |
| -------------------------- | --------------- | --------------------------------------------------------------------------------------------- |
| `id`                       | `uuid`          | `uuidv7()`                                                                                    |
| `user_id`                  | `uuid`          | cascades                                                                                      |
| `account_id`               | `uuid`          | cascades                                                                                      |
| `external_id`              | `text`          | Plaid `stream_id`; null for a stream the person added                                         |
| `origin`                   | `text`          | `provider` or `user`                                                                          |
| `direction`                | `text`          | `outflow` or `inflow`                                                                         |
| `name`                     | `text`          | `merchant_name`, else `description`                                                           |
| `merchant_key`             | `text`          | lowercased, whitespace-collapsed `COALESCE(merchant_name, name)`, used to match `user` streams |
| `frequency`                | `text`          | `WEEKLY`, `BIWEEKLY`, `SEMI_MONTHLY`, `MONTHLY`, `ANNUALLY`, `UNKNOWN`                        |
| `last_amount`              | `numeric(19,4)` | signed like transactions: outflows negative                                                   |
| `average_amount`           | `numeric(19,4)` | signed                                                                                        |
| `currency`                 | `text`          | stream currency, else the account's                                                           |
| `first_on`, `last_on`      | `date`          |                                                                                               |
| `next_on`                  | `date`          | Plaid's `predicted_next_date`; null for `user` streams, whose next charge is computed on read |
| `status`                   | `text`          | Plaid's `MATURE`, `EARLY_DETECTION`, `TOMBSTONED`, `UNKNOWN`; `MATURE` for `user`             |
| `active`                   | `boolean`       | Plaid's `is_active`                                                                           |
| `category`                 | `text`          | personal finance category, primary                                                            |
| `category_detailed`        | `text`          | personal finance category, detailed                                                           |
| `transaction_external_ids` | `text[]`        | Plaid's `transaction_ids`                                                                     |
| `dismissed`                | `boolean`       | the person said "Not a subscription"; default false                                           |
| `created_at`, `updated_at` | `timestamptz`   |                                                                                               |

`UNIQUE (account_id, external_id)`, and `UNIQUE (account_id, merchant_key) WHERE origin = 'user'`.

A stream is a **subscription** when `direction = 'outflow'`, `dismissed` is false, and either `origin = 'user'` with no provider subscription on the same account and merchant key (so one Plaid later confirms is never listed twice), or `status` is `MATURE` and the category is none of `LOAN_PAYMENTS`, `INCOME`, `TRANSFER_IN`, `BANK_FEES` and the detailed category is not `RENT_AND_UTILITIES_RENT`. One SQL predicate holds this rule; every read uses it. `TRANSFER_OUT` stays in because Plaid files some subscriptions there (OpenAI in Sandbox).

A subscription is **stopped** when `active` is false. A `user` stream follows its charges on read: `first_on`, `last_on`, `last_amount` and `average_amount` come from the account's outflows with its merchant key, `next_on` is `last_on` plus the frequency, and `active` is `next_on + 7 days >= today`. Without this, a `user` subscription would show as stopped one period after it was added even while the charges continue.

The **monthly amount** converts `last_amount` by frequency: weekly × 52 / 12, biweekly × 26 / 12, semi-monthly × 2, monthly × 1, annually / 12. `UNKNOWN` counts once a month. It is computed in SQL and rounded to cents, and `monthlyTotal` adds the rounded amounts so the list adds up to the total.

## Sync

- `Provider.RecurringStreams(ctx, credential, accessToken)` calls `/transactions/recurring/get` for the Item's accounts and returns both directions, mapped at the provider boundary: amounts negated so outflows are negative, `merchant_name` falling back to `description`.
- After a successful transaction sync, `ConnectionService` fetches the streams and `RecurringStreamRepository.ReplaceForConnection` upserts provider rows on `(account_id, external_id)` without touching `dismissed`, then deletes provider rows on the connection's accounts that Plaid no longer returns. `user` rows are never touched by sync. Running it twice converges to the same rows.
- `PRODUCT_NOT_READY` and any other failure are logged and do not fail the sync, like the budget check; the next sync retries.

## Adding and removing

- **Not a subscription** (`DELETE /api/subscriptions/{id}`): sets `dismissed` on a provider stream so sync keeps it hidden, and deletes a `user` stream. 204; 404 for another user's.
- **Subscription** switch on a transaction (`POST /api/transactions/{id}/subscription` with `{ "subscribed": true | false }`), shown only for outflows; an inflow is refused with 403:
  - On, when the transaction already belongs to a subscription: changes nothing.
  - On, when the transaction belongs to a dismissed provider stream (its external ID is in `transaction_external_ids`): clears `dismissed`. If that stream still is not a subscription (not `MATURE`, or an excluded category), the next rule applies too.
  - On, otherwise: creates a `user` stream from the transaction: its account, name, `merchant_key`, amount and date. `frequency` comes from the median gap between that merchant's outflows on the account (the nearest of 7, 14, 30 and 365 days), `MONTHLY` with one charge. Adding the same merchant on the same account twice keeps one stream.
  - Off calls **Not a subscription** on every stream the transaction belongs to that is not already dismissed, including a provider stream that is not a subscription yet, so it cannot appear later when Plaid confirms it.
  - A transaction belongs to a stream that lists its external ID, or to any stream on its account with its merchant key, so a pending or newer charge Plaid has not listed yet still shows the switch on.
  - Returns the `TransactionDetail`. Its `subscriptionId` names the subscription the transaction belongs to; null otherwise or when that stream is not a subscription.

## API

- `GET /api/subscriptions` takes `excludeAccountId` and `excludeAccountType` like the summaries, and returns `{ currencies: [{ currency, monthlyTotal, active: [Subscription], stopped: [Subscription] }] }`. `active` is ordered by `monthlyAmount` largest first; `stopped` by `lastOn` newest first. `monthlyTotal` sums `active` only.
- `Subscription`: `id`, `name`, `accountId`, `frequency`, `amount` (last, signed), `monthlyAmount` (positive), `currency`, `firstOn`, `lastOn`, `nextOn`, `active`, `origin`, `category`.
- `GET /api/subscriptions/{id}` returns one `Subscription`; 404 when it is not a subscription.
- `GET /api/transactions?subscriptionId=` lists its charges, newest first: transactions whose external ID is in `transaction_external_ids`, plus for a `user` stream the account's outflows with the same merchant key.

## Frontend

- Home: a **Subscriptions** row after Spending, with the monthly total per currency (`$52.22/mo`). It is hidden when there are none, and also while loading or after an error, so Home never shows a row that then disappears. Tapping opens `/subscriptions` in a `DetailPanel` over Home, carrying hidden accounts as `hide` params.
- `/subscriptions`: the total, then each active subscription as a list row (account logo, name, frequency, amount), then a **Stopped** section when there are any. No suggestions, banners or review buttons.
- `/subscriptions/:subscriptionId`: name, amount, frequency and next charge date, the charges as a `TransactionList`, and **Not a subscription** as the last row, which asks for confirmation first. Removing it returns to `/subscriptions`. Transactions open at `/subscriptions/:subscriptionId/:transactionId`.
- Transaction page: a **Subscription** switch row for outflows.
- `useSetTransactionSubscription` and `useRemoveSubscription` invalidate all finance data.
- The Home tab stays active on subscription pages.

## MCP

`find_recurring` returns the stored streams of both directions for the user, soonest next payment first, each with `merchant`, `direction`, `currency`, `typical_amount` (average), `last_amount`, `cadence`, `first_seen`, `last_seen`, `next_expected` (omitted when unknown), `active` and `is_subscription`. `cadence` is the frequency in lowercase. Its `from`, `to` and `min_occurrences` inputs are removed. `internal/mcpserver/recurring.go`, its tests and `TransactionQueryRepository.RecurringCandidates` are deleted.

## Verification

- Provider mapping tests: sign flip, merchant fallback, currency fallback, both directions.
- Service tests: a failed recurring fetch does not fail sync; dismiss survives a re-sync; adding from a transaction in a dismissed stream clears the dismissal; adding from an unknown merchant creates a `user` stream with the inferred frequency.
- Handler tests: list shape and ordering, 404 for another user's subscription, the transaction switch round trip, `subscriptionId` on `TransactionDetail`.
- Against Postgres with Plaid Sandbox (`user_transactions_dynamic`): sync stores Netflix, Spotify and OpenAI as monthly outflows; Home shows `$52.22/mo`; dismissing Netflix survives a re-sync; the switch on a Netflix charge brings it back; the switch on a one-off charge adds a `user` subscription; the down and up migrations apply.
