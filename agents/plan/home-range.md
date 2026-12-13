# Home time range

Home gets a range picker like the one on Investments, so cash flow and spending by category can cover a different window than the last 30 days.

## Changes to earlier plans

- [categories.md](categories.md) API: `GET /api/summary/cash-flow` and `GET /api/summary/categories` take `all`.
- [categories.md](categories.md) Frontend: the spending list and category page follow the selected range instead of a fixed 30 days.
- [investments.md](investments.md) §6: the range picker moves to `src/components` and takes its options, so Home and Investments share it.

## API

- `all=true` covers every transaction up to today and ignores `days`. For cash flow, the daily series starts at the first day with a counted transaction.
- `days` keeps its default of 30 and its 1 to 365 bounds.

## Frontend

- Ranges are `1D` (1 day), `1W` (7), `2W` (14), `1M` (30), `1Y` (365) and `ALL`. There is no `1H`, because transactions only carry a date.
- The range lives in the URL as `/?range=`, defaulting to `1m` so Home opens as before. The picker sits between the net worth card and the cash flow card, so it stays reachable when a range has no activity.
- The cash flow card and spending list label the selected range, for example **Past week**. The chart is hidden when the range has a single day, leaving the in and out totals.
- Category links carry `range` alongside `hide`. The category page totals use that range, and its back button returns to Home with the same range. The category's transaction list stays unfiltered by date.
