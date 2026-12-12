# fin — Recurring payments plan

fin shows the subscriptions, bills and paychecks it detects in a user's transactions: a Recurring page at `/recurring`, and the next few bills on Home. Detection is the `find_recurring` logic from the MCP server ([mcp.md](mcp.md)), moved so the app and the MCP tool share it. The base application is planned in [init.md](init.md); "init.md §N" points there. Conventions from [STYLEGUIDE.md](../../STYLEGUIDE.md) apply unchanged.

This plan changes these sections of earlier plans:

- init.md §1 (Repository layout): a new `internal/recurring` package holds `recurring.Detect`, a pure function over `repository.RecurringCandidate` rows returning `domain.RecurringSeries`. It is its own package because the MCP server may not import `internal/service` (depguard).
- init.md §5.6 (HTTP surface): `GET /api/recurring`.
- init.md §6.2 (Routes): `/recurring`, reached from Home, outside the tab bar.
- mcp.md §1 (Layout) and §4 (Tools): `find_recurring` calls `recurring.Detect`; `internal/mcpserver/recurring.go` moves to `internal/recurring/recurring.go` with its tests. The tool's input and output are unchanged; detection now splits a merchant's payments into chains (§1).

## 1. Decisions

| Topic         | Decision                                                                                                                                         | Why                                                                     |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------- |
| Detection     | Group by normalized merchant, currency and direction, then split each group into chains: a payment joins the chain whose last payment is one cadence earlier (weekly ±1 day, biweekly ±1.5, monthly ±5, quarterly ±10, yearly ±15) with an amount within 25%. Cadences are tried shortest first; a chain is accepted when it has enough payments (at least 6 weekly, 4 biweekly, otherwise `min_occurrences`), makes up at least half of the group's payments with a similar amount (within 25%) over its span, and 70% of its amounts are within 15% of the median | One merchant can bill two subscriptions, or mix one-off charges with a subscription; a subscription billed under the same name as purchases of other amounts is still found; frequent same-price purchases such as fares never form a chain that is most of their span |
| Replaced series | A series is dropped when another series from the same merchant started after its last payment | A price or billing-date change shows once |
| Candidates    | Pending transactions and `TRANSFER_IN`, `TRANSFER_OUT`, `LOAN_PAYMENTS` are left out | Card payments are moves between the user's own accounts, not bills; same set as `exclude_transfers` |
| Window        | The last 13 months (`recurring.Lookback`), at least 3 payments (`recurring.DefaultOccurrences`), at most 20000 candidate rows       | Same defaults as `find_recurring`; yearly payments need 13 months       |
| Persistence   | None. Computed on each request from `TransactionQueryRepository.RecurringCandidates`                                                            | No migration; results follow every sync                                 |
| Layering      | `RecurringHandler` reads the repository directly and calls the pure detection function                                                          | Read-only endpoint (STYLEGUIDE); no pass-through service                 |
| Enums         | `domain.RecurringDirection` (`inflow`, `outflow`) and `domain.RecurringCadence` (`weekly`, `biweekly`, `monthly`, `quarterly`, `yearly`)        | Exposed with huma `enum` tags                                           |
| Lapsed series | The client lists a series under "May have stopped" when its next expected date is more than 14 days before the user's local today               | A cancelled subscription keeps its last 13 months of history            |
| Monthly total | The page opens with a card per currency: active bills a month, the next bill and income a month, scaling each typical amount by 30.44 days over its cadence | Display-only estimate; no stored amounts are computed in floating point |
| Due dates     | Rows say "today", "tomorrow", "in N days" within a week, the date after that, and "expected <date>" once the date has passed without a payment | Relative dates read faster for what is coming up |
| Not in plan   | Dismissing or renaming a series, notifications before a bill, editing detection thresholds                                                       | Each needs storage; additive later                                      |

## 2. API

`GET /api/recurring` (session required) returns `{ "items": RecurringSeries[] }`, soonest `nextExpected` first; `items` is `[]` when nothing qualifies.

`RecurringSeries`: `merchant`, `direction`, `currency`, `typicalAmount` (decimal string, negative for outflows), `cadence`, `occurrences`, `firstSeen`, `lastSeen`, `nextExpected` (dates).

## 3. Frontend

- `lib/queries/recurring.ts`: `useRecurring()`.
- `lib/recurring.ts`: grouping into bills, income and lapsed series; per-currency summaries; due labels; cadence labels; row keys (merchant and first payment, since one merchant can have two series).
- `app/recurring/recurring.Page.tsx`: the summary cards, then sections "Bills and subscriptions", "Income" and "May have stopped", each hidden when empty. Bills show the amount without a sign; income shows `+`.
- `app/_components/home/upcoming-recurring.tsx`: a "Recurring" list on Home with the next three active bills and a "See all recurring" row linking to `/recurring`. The row is always shown, so the page stays reachable when nothing is detected.

## 4. Tests

| Package                          | Covers                                                                                                   |
| -------------------------------- | -------------------------------------------------------------------------------------------------------- |
| `internal/recurring`             | cadences detected; jitter accepted; amount drift rejected; minimum occurrences; soonest next payment first; two subscriptions at one merchant; one-off charges beside a subscription; frequent purchases ignored; replaced series dropped |
| `internal/handler` — recurring   | user ID and 13-month window passed to the repository; DTO mapping; empty result is `[]`                   |
