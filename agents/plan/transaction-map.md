# Transaction map

The Transactions page can switch from its list to a map of where the money was spent, so the person can explore transactions by place without a new tab or nav item. Conventions from [STYLEGUIDE.md](../../STYLEGUIDE.md) apply unchanged.

## Changes to earlier plans

- [init.md](init.md) §4 Database: migrations `000029_add_transaction_location`, `000030_create_geocodes` and `000031_resync_transactions_for_location`, each in its own DB-only PR.
- [init.md](init.md) §5.5 Services: a geocoding job runs beside the scheduled sync.
- [init.md](init.md) §5.3 Repository interfaces: `TransactionRepository.ListLocated`; `Upsert` writes the location.
- [init.md](init.md) §5.4 Provider: `provider.Transaction` gains an optional `Location`.
- [init.md](init.md) §5.6 HTTP surface: `GET /api/transactions/locations`.
- [home-range.md](home-range.md) Frontend: the map's range picker shares the saved `fin.summary-range` preference with Home and Spending.

## Data

- `000029_add_transaction_location` adds nullable `latitude` and `longitude` (`double precision`) and `address`, `city`, `region`, `postal_code` and `country` (`text`) to `transactions`, plus a stored generated `place_key`: the lowercased address, city, region, postal code and country, set only when the row has a city and no coordinates.
- Plaid's `location` maps to a `Location` when it has valid coordinates or a city. Coordinates are kept only when both `lat` and `lon` are present, finite and in range, and not `0, 0`. Empty strings become null. Every sync rewrites the location, like the other bank fields.
- `000030_create_geocodes` adds `geocodes (place_key, latitude, longitude, looked_up_at)`, a cache shared by all users because it holds only public place names. A row with null coordinates records a place that could not be found, so it is not looked up again.
- `000031_resync_transactions_for_location` ships after the app PR. It clears every connection's `sync_cursor`, so the next sync fetches each item's full history again and the upsert fills in locations for existing rows. Its down migration does nothing.
- Order: `000029`, then `000030`, then the app PR, then `000031`. Each DB PR is tried and merged before the next opens.

## Geocoding

- `GeocodeService` runs in its own goroutine when `SYNC_CRON` is not `off`. It runs once at startup, right after every successful sync (`ConnectionService` wakes it), and every 5 minutes. Each run takes up to 100 place keys that have no `geocodes` row and looks each one up with Nominatim's structured search (`nominatim.openstreetmap.org/search`), one request every 1.1 seconds with a `fin` User-Agent, as Nominatim's usage policy requires. A full batch is followed straight away by another. It tries the street address first and falls back to city, region, postal code and country. A failed request ends the run without saving, so the place is retried next time.
- Coordinates from Plaid win; geocoded ones fill in only where Plaid sent none. City-level matches put every purchase in that city on one point, which the map's clustering groups.

## API

- `GET /api/transactions/locations` takes `days` (1 to 365, default 30) or `all=true`, plus `accountId`, `excludeAccountId` and `excludeAccountType` like `GET /api/transactions`. It returns `{items, truncated}`: up to 2,000 transactions that have coordinates from Plaid or the geocode cache, newest first, each a `Transaction` with `latitude`, `longitude`, `address`, `city`, `region` and `country`. `truncated` is true when more exist.

## Frontend

- A map or list icon button in the Transactions header switches views with `?view=map`, keeping `accountId` and `hide`. The account filter works the same in both views.
- The map card holds the map and, below it, the shared range picker. Transactions at the same merchant and coordinates (rounded to four decimals) form one place, drawn as a rounded balloon pin in the app's primary color with a white dot, following Apple's map annotation guidance. Places close together cluster into the same pin with the count inside (MapLibre GeoJSON clustering, radius 44 px, up to zoom 16).
- Tapping a pin enlarges it and lists that place's transactions below the card. Tapping a cluster lists its places, busiest first; picking one zooms in to it and shows its transactions. Tapping empty map clears the selection. There is no close button.
- The map is built on mapcn's `Map` and `MapControls` (`src/components/ui/map.tsx`, vendored from mapcn.dev and trimmed to those two, lint-exempt like `chart.tsx`). mapcn swaps the style when the app theme changes without recreating the map, and the place layers are re-added after each swap.
- MapLibre GL draws OpenFreeMap's OpenMapTiles vector tiles (`tiles.openfreemap.org/planet`, no key) with fin's own Apple Maps–like style in `src/lib/map-style/`: warm-gray land, light blue water, muted green parks, white roads with gray casings, yellow freeways, a blue-gray dark variant, few POIs (rank-filtered, from zoom 15) with category-colored dots and labels, soft uppercase neighborhood labels, and 3D buildings from zoom 15. Labels use Inter, self-hosted as MapLibre PBF glyphs in `js/public/map-fonts/` (Regular, Medium, SemiBold; Latin, Greek and Cyrillic ranges, OFL license alongside). The SPA server answers 404 for a missing glyph range instead of `index.html`. CJK labels use the device's local font.
- Gestures: drag, pinch, two-finger rotate and tilt, double-tap zoom. Wheel and trackpad zoom run about 3x and 2x MapLibre's default rate. A compass appears top-right only while the map is rotated or tilted; tapping it resets north and pitch.
- MapLibre and its worker load in their own chunk only when the map is shown. The service worker caches OpenFreeMap requests in a separate `map-tiles` cache so they don't evict remote logos.
- Loading shows a skeleton the size of the map with the range picker visible; an empty range explains that only transactions your connections share a location for appear.
