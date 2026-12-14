# Net worth history

Home's net worth card shows how net worth moved over the selected range, not only today's number.

## Changes to earlier plans

- [init.md](init.md) sync: after saving a connection's accounts, the sync records each account's balance for the day.
- [home-range.md](home-range.md) Frontend: the net worth card gets a chart and the shared range picker; changing either picker on Home changes both cards.
- [investments.md](investments.md) Frontend: `ChangeLabel` moves to `src/components` so Home can use it.

## Storage

- `account_balance_snapshots` holds one row per account per day (`account_id`, `day`), with `user_id` and the account's `current_balance`. Rows go when the account or user is deleted.
- Every sync upserts today's row for each account on the connection that has a balance, so the last sync of the day wins. Days use the database's `current_date`.
- The migration seeds today's row from current balances, so history starts the day it ships. Nothing is reconstructed for earlier days.

## API

- `GET /api/summary/net-worth` takes the same `days`, `all`, `excludeAccountId` and `excludeAccountType` as cash flow.
- Per currency it returns `days` of `{date, net}`, oldest first, from `days` days ago (so `days=1` gives yesterday and today) through today. `all=true` starts at the user's first snapshot.
- Each day's net is the sum over included accounts of their latest snapshot on or before that day, with credit and loan balances subtracted, matching `GET /api/summary`. A day before any included account has a snapshot is left out.

## Frontend

- The net worth card keeps today's live total as its headline. Below it: the change over the range with percent (from the first to the last point), an area chart coloured by direction, then the range picker, then Assets and Liabilities.
- With fewer than two points the chart area says the chart fills in as fin records balances each day. Hidden accounts and the cash-only filter (investments excluded) apply as they do to the headline.
