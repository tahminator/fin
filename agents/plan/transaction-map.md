# Transaction map

The Transactions page can switch from its list to a map of where the money was spent, so the person can explore transactions by place without a new tab or nav item. Conventions from [STYLEGUIDE.md](../../STYLEGUIDE.md) apply unchanged.

## Changes to earlier plans

- [init.md](init.md) §4 Database: migrations `000029_add_transaction_location` and `000030_resync_transactions_for_location`.
- [init.md](init.md) §5.3 Repository interfaces: `TransactionRepository.ListLocated`; `Upsert` writes the location.
- [init.md](init.md) §5.4 Provider: `provider.Transaction` gains an optional `Location`.
- [init.md](init.md) §5.6 HTTP surface: `GET /api/transactions/locations`.
- [home-range.md](home-range.md) Frontend: the map's range picker shares the saved `fin.summary-range` preference with Home and Spending.

## Data

- `000029_add_transaction_location` adds nullable `latitude` and `longitude` (`double precision`) and `address`, `city`, `region` and `country` (`text`) to `transactions`, plus a partial index on `(user_id, posted_on DESC)` for rows that have coordinates.
- Plaid's `location` maps to a `Location` only when both `lat` and `lon` are present, finite and in range, and not `0, 0`. Empty strings become null. Every sync rewrites the location, like the other bank fields.
- `000030_resync_transactions_for_location` clears every connection's `sync_cursor`, so the next scheduled sync fetches each item's full history again and the upsert fills in locations for existing rows. Its down migration does nothing.

## API

- `GET /api/transactions/locations` takes `days` (1 to 365, default 30) or `all=true`, plus `accountId`, `excludeAccountId` and `excludeAccountType` like `GET /api/transactions`. It returns `{items, truncated}`: up to 2,000 transactions that have coordinates, newest first, each a `Transaction` with `latitude`, `longitude`, `address`, `city`, `region` and `country`. `truncated` is true when more exist.

## Frontend

- A map or list icon button in the Transactions header switches views with `?view=map`, keeping `accountId` and `hide`. The account filter works the same in both views.
- The map card holds the map and, below it, the shared range picker. Transactions at the same merchant and coordinates (rounded to four decimals) form one place, drawn as a dot sized by its transaction count. Places close together cluster into a numbered circle (MapLibre GeoJSON clustering, radius 36 px, up to zoom 16).
- Tapping a dot rings it and lists that place's transactions below the card. Tapping a cluster lists its places, busiest first; picking one zooms in to it and shows its transactions. Tapping empty map clears the selection. There is no close button.
- MapLibre GL draws OpenFreeMap vector tiles (`tiles.openfreemap.org`, no key): the `positron` style in light mode and `dark` in dark mode, switching with the app theme. MapLibre and its worker load in their own chunk only when the map is shown. The service worker caches OpenFreeMap requests in a separate `map-tiles` cache so they don't evict remote logos.
- Loading shows a skeleton the size of the map with the range picker visible; an empty range explains that only transactions your connections share a location for appear.
