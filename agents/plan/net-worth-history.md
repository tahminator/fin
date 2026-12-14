# Net worth history

Home's net worth card shows how net worth moved over the selected range, not only today's number.

## Changes to earlier plans

- [init.md](init.md) sync: after saving a connection's accounts, the sync records each account's balance for the day.
- [home-range.md](home-range.md) Frontend: the net worth card gets a chart and the shared range picker; changing either picker on Home changes both cards.
- [investments.md](investments.md) Frontend: `ChangeLabel` moves to `src/components` so Home can use it.

## Storage

- `account_balance_snapshots` holds one row per account per day (`account_id`, `day`), with `user_id` and the account's `current_balance`. Rows go when the account or user is deleted.
- Every sync upserts today's row for each account on the connection that has a balance, so the last sync of the day wins. Days use the database's `current_date`.
- The migration seeds today's row from current balances.

## API

- `GET /api/summary/net-worth` takes the same `days`, `all`, `excludeAccountId` and `excludeAccountType` as cash flow.
- Per currency it returns `days` of `{date, net}`, oldest first, from `days` days ago (so `days=1` gives yesterday and today) through today. `all=true` starts at the user's first snapshot.
- Each day's net is the sum over included accounts of their balance at the end of that day, with credit and loan balances subtracted, matching `GET /api/summary`.
- On and after an account's first snapshot, its balance is its latest snapshot on or before the day. Snapshots always win.
- Before its first snapshot, the balance is rebuilt at query time, never stored: start from the first snapshot and undo every posted (not pending) transaction dated after the day, up to the snapshot's day. Amounts are negative for money out, so the signed net contribution is `sign * snapshot - sum(amount)` for every account type. Investment accounts aren't rebuilt, since their value moves with prices rather than transactions.
- `all=true` starts at the earliest of the first snapshot and the first posted transaction of a rebuildable account. Before an account's first transaction its rebuilt balance stays flat.

## Frontend

- The net worth card keeps today's live total as its headline, then Assets and Liabilities, then a very dim divider. Below it: the change over the range with percent (from the first to the last point), an area chart coloured by direction with a three-tick compact y-axis and the first and last dates under it (like cash flow), then the range picker.
- With fewer than two points the chart area says the chart fills in as fin records balances each day. Hidden accounts and the cash-only filter (investments excluded) apply as they do to the headline.
