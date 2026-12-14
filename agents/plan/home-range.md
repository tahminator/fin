# Home time range

Home gets a range picker like the one on Investments, so cash flow and spending by category can cover a different window than the last 30 days.

## Changes to earlier plans

- [categories.md](categories.md) API: `GET /api/summary/cash-flow` and `GET /api/summary/categories` take `all`.
- [categories.md](categories.md) Frontend: the spending list moves off Home to `/spending`, categories move to `/spending/:category`, and both follow the selected range instead of a fixed 30 days.
- [mcp.md](mcp.md) §6: the shared transaction filter takes `all`, so agents can cover the same all-time window as the ALL range, and `cash_flow` reports `truncated`.
- [investments.md](investments.md) §6: the range picker moves to `src/components` and takes its options, so Home and Investments share it.

## API

- `all=true` covers every transaction up to today and ignores `days`. For cash flow, the daily series starts at the first day with a counted transaction.
- `days` keeps its default of 30 and its 1 to 365 bounds.

## Frontend

- Ranges are `1D` (1 day), `1W` (7), `2W` (14), `1M` (30), `1Y` (365) and `ALL`. There is no `1H`, because transactions only carry a date.
- The range is a saved preference in `localStorage` (`fin.summary-range`), defaulting to `1m` so Home opens on the same window as before. Home and Spending share it, so a change on either shows on the other, and it survives reloads.
- Home has one **Cash flow & spending** card below net worth, replacing the separate cash flow card and spending list. Per currency it shows cash flow in the left two thirds (in and out totals over a small area chart with a three-tick y-axis, hidden for a single day) and spending in the right third (total and a donut of the four largest categories plus Other, with a tooltip naming each slice). The range picker sits at the bottom of the card, inside it, so it stays reachable when a range has no activity.
- The spending heading is a link, marked with a vertically centred chevron, to `/spending`: a `DetailPanel` over Home with a card holding the total, a larger donut and the same range picker, then every category for the range, as the Home list used to. Hidden accounts travel as `hide` search params. The accounts hidden on Home are kept in `localStorage` (`fin.hidden-accounts`), like the selected range, so they survive switching tabs and reopening the app.
- Categories open at `/spending/:category` (formerly `/categories/:category`), whose back button returns to Spending; transactions open at `/spending/:category/:transactionId`. The category's totals use the range; its transaction list stays unfiltered by date. The Home tab stays active on all of these pages.
