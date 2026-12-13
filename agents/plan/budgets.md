# fin — Budgets and push notifications plan

Users set monthly or weekly spending budgets, overall or per Plaid category. fin shows progress in the app, badges the Budgets tab while a budget is over, and sends a Web Push notification to every device that enabled alerts. The base application is planned in [init.md](init.md); "init.md §N" points there. Conventions from [STYLEGUIDE.md](../../STYLEGUIDE.md) apply unchanged.

This plan changes these sections of earlier plans:

- init.md §0 (Decisions): budgets and push notifications are no longer out of scope. `SYNC_CRON` now defaults to `*/15 * * * *` and `SYNC_COOLDOWN` to `2m`; both changes are already applied to init.md §0 and §3, mcp.md §6, `config.go`, the README and the MCP server instructions (`SYNC_CRON` only), and the stale-sync alert in init.md §5.8.
- init.md §3 (Configuration): `VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY` and `VAPID_SUBJECT`.
- init.md §4 (Database): migrations `000018_create_budgets`, `000019_create_budget_alerts`, `000020_create_push_subscriptions`.
- init.md §5.3 (Repository interfaces): `BudgetRepository`, `BudgetAlertRepository`, `PushSubscriptionRepository`.
- init.md §5.5 (Services): `BudgetService`, `PushService`; `ConnectionService` checks budgets after every successful sync; `NotificationService` merges two sources.
- init.md §5.6 (HTTP surface): `/api/budgets`, `/api/push/*`; the `Notification` DTO moves kind-specific fields into nested objects.
- init.md §5.8 (Observability): budget alert and push delivery metrics.
- init.md §5.12 (Re-auth notification): the DTO shape (§4.4 below).
- init.md §6.2 (Routes): `/budgets` is a fifth bottom tab. Admin stays a link at the bottom of Home (onboarding.md §4), outside the tab bar.
- init.md §6.5 (PWA): the service worker moves from `generateSW` to `injectManifest`.
- init.md §6.7 (Re-auth indicator): the banner still shows only re-auth items; the Connections badge counts re-auth items and the Budgets tab gets its own badge.
- init.md §8 (Justfile): `vapid-keys`.

## 1. Decisions

| Topic              | Decision                                                                                                                                                                                                                         | Why                                                                                                                  |
| ------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| Scope of a budget  | One amount per period (`monthly` or `weekly`) and currency, for one Plaid primary category or for all spending (`category` null). Unique per `(user, category, period, currency)`. At most 50 per user                            | Uses the category Plaid already provides; no categorization rules or user categories                                 |
| Categories         | `domain.SpendingCategory` enum of the Plaid PFC primaries that are spending (§3). PFCv2 is a superset of PFCv1, so the enum covers users on either version                                                                       | Plaid keys are per user; users created before December 2025 stay on PFCv1 unless they opt in                         |
| Periods            | Calendar month, or ISO week starting Monday, computed from Postgres `current_date` like the cash flow summary. No user time zone                                                                                                 | `posted_on` is a date; one clock for every summary                                                                   |
| Spending           | Net outflow in the budget's currency and window, refunds included, pending included, floored at zero (§3)                                                                                                                       | Matches what the bank shows; pending items are replaced by Plaid when they post                                       |
| Detection          | `BudgetService.Check(user)` after every successful sync (any trigger) and after a budget is created or updated                                                                                                                  | Sync is the only moment spending changes; an edit can push a budget over                                             |
| Deduplication      | `budget_alerts` row per `(budget_id, period_start)`, inserted with `ON CONFLICT DO NOTHING RETURNING`; only an inserted row sends pushes                                                                                       | One push per budget per period without database transactions                                                         |
| In-app alert       | `GET /api/notifications` gains `budget_exceeded`: budgets with an alert row for the current period that are still over. Shown only as the Budgets tab badge and the red bar on `/budgets`, never in the global banner | The banner is for problems you must fix; overspending is not fixable and a month-long banner on every page is nagging |
| Push               | Web Push (RFC 8030/8291/8292) with VAPID, sent by `github.com/SherClockHolmes/webpush-go` (v1.4.0 at writing). No third-party push service                                                                                     | Standard browser push; payloads are end-to-end encrypted so the push service never sees amounts                      |
| Push config        | The three `VAPID_*` variables are all set or all unset. Unset → push disabled: `/api/push/config` reports `enabled: false` and the UI hides the toggle; in-app alerts still work                                                | Deployable before keys exist; local development needs no keys                                                       |
| Push failures      | Never fail a sync or a budget save. `404`/`410` from the push service deletes the subscription; other failures are logged and counted. An alert whose push failed is not retried                                            | The in-app alert is the durable record                                                                               |
| Sync cadence       | `SYNC_CRON` default `*/15 * * * *`                                                                                                                                                                                              | Alerts arrive within 15 minutes of Plaid having the transaction                                                      |
| Not in this plan   | Push for re-auth, "approaching budget" thresholds, rollover, budgets in MCP tools, per-account budgets                                                                                                                          | Each is additive later: re-auth push needs only a second caller of `PushService.SendToUser`                          |

## 2. Data

`000018_create_budgets`:

```sql
CREATE TABLE budgets (
    id          uuid           PRIMARY KEY DEFAULT uuidv7(),
    user_id     uuid           NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    category    text,
    period      text           NOT NULL,
    amount      numeric(19, 4) NOT NULL,
    currency    text           NOT NULL,
    created_at  timestamptz    NOT NULL DEFAULT now(),
    updated_at  timestamptz    NOT NULL DEFAULT now(),
    UNIQUE NULLS NOT DISTINCT (user_id, category, period, currency)
);
```

`000019_create_budget_alerts`:

```sql
CREATE TABLE budget_alerts (
    budget_id     uuid        NOT NULL REFERENCES budgets (id) ON DELETE CASCADE,
    period_start  date        NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (budget_id, period_start)
);
```

`000020_create_push_subscriptions`:

```sql
CREATE TABLE push_subscriptions (
    id               uuid        PRIMARY KEY DEFAULT uuidv7(),
    user_id          uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    endpoint         text        NOT NULL UNIQUE,
    p256dh           text        NOT NULL,
    auth             text        NOT NULL,
    created_at       timestamptz NOT NULL DEFAULT now(),
    last_success_at  timestamptz
);

CREATE INDEX push_subscriptions_user_id_idx ON push_subscriptions (user_id);
```

- `domain.BudgetPeriod` (`monthly`, `weekly`) and `domain.SpendingCategory` are string enums with `Valid()`.
- Updating a budget's amount, period or currency deletes its `budget_alerts` rows, so a budget raised and exceeded again alerts again. Deleting a budget cascades.
- The subscription endpoint is a capability URL. It is stored in plaintext like the provider secrets and never appears in a DTO. Upserting by `endpoint` reassigns it to the current user, so a shared device alerts only its last signed-in user.
- Old `budget_alerts` rows are harmless and small (at most one per budget per period); no cleanup job.

## 3. Spending rule

Budgetable categories (`domain.SpendingCategory`): `BANK_FEES`, `ENTERTAINMENT`, `FOOD_AND_DRINK`, `GENERAL_MERCHANDISE`, `GENERAL_SERVICES`, `GOVERNMENT_AND_NON_PROFIT`, `HOME_IMPROVEMENT`, `MEDICAL`, `PERSONAL_CARE`, `RENT_AND_UTILITIES`, `TRANSPORTATION`, `TRAVEL`, `OTHER` (from Plaid's [PFCv1/v2 taxonomy](https://plaid.com/documents/pfc-taxonomy-all.csv)).

Never counted: `INCOME`, `TRANSFER_IN`, `TRANSFER_OUT`, `LOAN_PAYMENTS`, `LOAN_DISBURSEMENTS`. Credit card payments and moves between your own accounts are transfers or loan payments, so card spending is not counted twice. Transactions with a null category count only toward overall budgets.

`spent = GREATEST(-SUM(amount), 0)` over the user's transactions with `currency = budget.currency`, `posted_on` in `[period_start, period_end)`, and (`budget.category IS NULL` or `category = budget.category`). A refund (positive amount) in a category lowers that category's spending. One query computes every budget of a user with a `LEFT JOIN` and `GROUP BY b.id`; period bounds are `date_trunc('month' | 'week', current_date)::date` and `+ interval '1 month' | '7 days'`.

The cash flow summary (`summaryCashFlow`) excludes only `TRANSFER_IN`, `TRANSFER_OUT` and `LOAN_PAYMENTS`. Adding `LOAN_DISBURSEMENTS` there is a separate fix, not part of this plan.

## 4. Backend

### 4.1 Repositories

- `BudgetRepository`: `ListWithSpending(ctx, userID) ([]domain.BudgetStatus, error)` (budget + `PeriodStart`, `PeriodEnd`, `Spent`), `Get`, `Create`, `Update`, `Delete`, `Count(ctx, userID)`. Unique violation → `ErrConflict`; no row → `ErrNotFound`. Every method takes `userID`.
- `BudgetAlertRepository`: `Record(ctx, userID, budgetID, periodStart) (created bool, err error)` (inserts only for a budget the user owns), `ListCurrent(ctx, userID) ([]domain.BudgetAlert, error)` (alert rows whose `period_start` equals the budget's current period start; `NotificationService` keeps those whose budget is still over by matching `ListWithSpending`, so the spending SQL exists once), `DeleteByBudget(ctx, userID, budgetID)`.
- `PushSubscriptionRepository`: `Upsert(ctx, userID, sub)`, `ListByUser(ctx, userID)`, `Delete(ctx, userID, endpoint)`, `DeleteByEndpoint(ctx, endpoint)` (used when the push service reports the subscription gone), `MarkSuccess(ctx, id, at)`.

### 4.2 Services

`BudgetService` (`service/budget.go`, types in `budget_types.go` if it outgrows a screen):

- `List(user)` → `ListWithSpending`.
- `Create(user, input)` validates the enums and a positive amount, refuses the 51st budget with `ErrConflict`, creates, then `Check(user)`.
- `Update(user, id, input)` → update, `DeleteByBudget` when amount, period or currency changed, then `Check(user)`.
- `Delete(user, id)`.
- `Check(user)`: `ListWithSpending`; for each budget with `spent > amount` (compared in SQL as `numeric`, exposed as a boolean `Over` on `BudgetStatus`) → `Record(id, periodStart)`; for each newly created row → `recorder.BudgetAlerted()` and `push.SendToUser(user, message)`. Errors from `Record` are returned; push errors are logged only.

Push message: title `Over budget`, body `Food and drink: $512.40 of $500.00 this month`, `tag` `budget-<id>-<periodStart>` so a repeat replaces instead of stacking, `url` `/budgets`. TTL 24 h, urgency `normal`. Amounts are formatted in Go with the currency symbol for `USD` and the ISO code otherwise; this is the one server-rendered money string.

`PushService` (`service/push.go`) depends on a `PushSender` interface (`Send(ctx, domain.PushSubscription, payload []byte) error`, returning `push.ErrGone` for 404/410):

- `SendToUser(user, message)`: `ListByUser`, send to each, `DeleteByEndpoint` on `ErrGone`, `MarkSuccess` on success, `recorder.PushSent(outcome)` for each.
- `ScheduleTest(user) (sendAt time.Time, err error)`: refuses with `ErrConflict` when push is disabled or the user has no subscriptions, takes the `push_test` cooldown (`RateLimiter`, key = user ID, one per 60 seconds; refused → `ThrottledError` with `RetryAfter`), then starts a goroutine that waits 10 seconds and calls `SendToUser` with title `fin`, body `Test notification`, tag `test`, url `/budgets`. The goroutine runs on `context.WithoutCancel(ctx)` with a 30-second send timeout, so it outlives the request. The wait uses an injected `after func(time.Duration) <-chan time.Time`, so tests never sleep. A test still waiting when the server shuts down is dropped; the cooldown already stamped stays.
- `internal/push/webpush.go` implements `PushSender` with webpush-go, the VAPID keys and subject, and its own `*http.Client` with a 10-second timeout. webpush-go prefixes `mailto:` to any subject not starting with `https:`, so `NewWebPush` strips a leading `mailto:` first. `push.Disabled{}` returns nil without sending when VAPID is unset, and the service reports `Enabled() == false`.

`ConnectionService` gains a `budgetChecker` interface (`Check(ctx, userID) error`). `recordSync` calls it after a successful `sync` and logs a failure without changing the sync outcome. A user with three banks is checked three times per scheduled run; the alert row keeps it to one push.

`NotificationService` gains `BudgetAlertRepository` and `BudgetRepository`. `List` loads every `needs_reauth` connection (`syncAllLimit`) and every current alert still over, merges them newest first by `since`, and pages in memory. Both sources are small and bounded, so this replaces the repository-level paging.

### 4.3 Configuration

```go
Push: PushConfig{
	VAPIDPublicKey:  env.optional("VAPID_PUBLIC_KEY", ""),
	VAPIDPrivateKey: env.optional("VAPID_PRIVATE_KEY", ""),
	VAPIDSubject:    env.optional("VAPID_SUBJECT", ""),
},
```

`validate` requires all three or none, and `VAPID_SUBJECT` to start with `mailto:` or `https://`. `just vapid-keys` runs `pnpm dlx web-push generate-vapid-keys`. Keys are generated once per environment; rotating them invalidates every subscription, so users re-enable alerts.

### 4.4 HTTP surface

| Method | Path                         | Notes                                                                                                                                                      |
| ------ | ---------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- |
| GET    | `/api/budgets`               | `Page[Budget]`: `{id, category \| null, period, amount, currency, periodStart, periodEnd, spent, remaining, over}`; overall budget first, then by category |
| POST   | `/api/budgets`               | `{category, period, amount, currency}` → 201; 409 duplicate or over the limit; 422 invalid enum or non-positive amount                                     |
| PUT    | `/api/budgets/{budgetId}`    | Same body; 404, 409                                                                                                                                        |
| DELETE | `/api/budgets/{budgetId}`    | 204; 404                                                                                                                                                   |
| GET    | `/api/push/config`           | `{enabled, publicKey \| null}`                                                                                                                             |
| PUT    | `/api/push/subscriptions`    | `{endpoint, keys: {p256dh, auth}}` from `PushSubscription.toJSON()`; upsert by endpoint; 204; 409 when push is disabled; 422 unless the endpoint is `https://` (max 2048 chars), so the server never posts to internal addresses |
| DELETE | `/api/push/subscriptions`    | Query `endpoint`; 204 whether or not it existed                                                                                                            |
| POST   | `/api/push/test`             | 202 `{sendAt}`; the server waits 10 seconds, then pushes a test to every subscription of the user. 409 when push is disabled or there are no subscriptions; 429 with `Retry-After` within 60 seconds of the previous test |

`amount` is a decimal string with `pattern:"^\d{1,15}(\.\d{1,4})?$"`; the repository casts it to `numeric`. `currency` is three uppercase letters.

`Notification` DTO:

```go
type Notification struct {
	Kind   domain.NotificationKind `json:"kind" enum:"reauth_required,budget_exceeded"`
	Since  time.Time               `json:"since"`
	Reauth *ReauthNotification     `json:"reauth,omitempty"`
	Budget *BudgetNotification     `json:"budget,omitempty"`
}

type ReauthNotification struct {
	ConnectionID    uuid.UUID `json:"connectionId"`
	InstitutionName string    `json:"institutionName"`
}

type BudgetNotification struct {
	BudgetID uuid.UUID                `json:"budgetId"`
	Category *domain.SpendingCategory `json:"category" enum:"BANK_FEES,ENTERTAINMENT,FOOD_AND_DRINK,GENERAL_MERCHANDISE,GENERAL_SERVICES,GOVERNMENT_AND_NON_PROFIT,HOME_IMPROVEMENT,MEDICAL,PERSONAL_CARE,RENT_AND_UTILITIES,TRANSPORTATION,TRAVEL,OTHER"`
	Period   domain.BudgetPeriod      `json:"period" enum:"monthly,weekly"`
	Amount   string                   `json:"amount"`
	Spent    string                   `json:"spent"`
	Currency string                   `json:"currency"`
}
```

`since` for a budget alert is `budget_alerts.created_at`. Moving `connectionId` and `institutionName` under `reauth` breaks the current client, so the frontend changes ship in the same release.

### 4.5 Observability

| Metric                       | Type    | Labels    | Values                    |
| ---------------------------- | ------- | --------- | ------------------------- |
| `fin_budget_alerts_total`    | counter | —         | —                         |
| `fin_push_deliveries_total`  | counter | `outcome` | `success`, `gone`, `error` |
| `fin_push_subscriptions`     | gauge   | `user`    | DB snapshot               |

`PushOutcome` is an `iota` enum; `Recorder` gains `BudgetAlerted()` and `PushSent(PushOutcome)`. Alert: `increase(fin_push_deliveries_total{outcome="error"}[1d]) > 0`.

## 5. Frontend

### 5.1 Budgets

- `lib/queries/budgets.ts`: `useBudgets`, `useCreateBudget`, `useUpdateBudget`, `useDeleteBudget`. Mutations invalidate budgets and notifications. `invalidateFinanceData` also invalidates budgets, so a sync refreshes progress.
- `lib/format.ts` gains `formatCategory` (`FOOD_AND_DRINK` → `Food and drink`), also used by the transaction detail row.
- `/budgets` is a bottom tab (§5.2): the full list, over budgets first, each a list row with a shadcn `Progress` bar (destructive when over) and `spent of amount`; an **Add budget** dialog (category select with "All spending", period, amount, currency defaulting to `USD`); edit and delete per row; and the alerts card (§5.3). With no budgets it shows an empty state with **Add budget**.
- `/budgets` is a lazy route like `/settings` and `/admin`, which keeps `router.ts` under the import limit. A 409 on save shows the server's problem detail inline, because the same status covers both a duplicate and the 50-budget limit.

### 5.2 Tab bar and notifications

- Tabs, in order: Home, Transactions, **Budgets** (`PiggyBankIcon`), Investments, Connections. Admin stays out of the tab bar.
- The tab bar is icon-only (already shipped for four tabs): each tab has an `aria-label` instead of visible text, and its badge sits at the icon's bottom right. A fifth tab needs no spacing change: four tabs measure an equal 77 px at 375 px and 90 px at 430 px, so five are about 62 px and 72 px, far wider than the 24 px icon.
- The global banner stays `reauth-banner.tsx` and shows only `reauth` items. Budget items are deliberately not in it: the Budgets tab badge and the red progress bars carry them, and the push notification is the one-time interruption.
- The Connections tab badge counts items with `reauth`; the Budgets tab gets the same badge counting items with `budget`.

### 5.3 Push

- `vite.config.ts` switches to `strategies: "injectManifest"`, `srcDir: "src"`, `filename: "sw.ts"`, keeping the manifest (the update flow is in init.md §6.5). The service worker has its own `tsconfig.sw.json` with the `WebWorker` lib, because a triple-slash reference would be a comment. That config turns `exactOptionalPropertyTypes` off: workbox's own plugin types fail under it, and the alternative is type assertions. Payloads are validated by hand instead of with zod, which would quadruple the worker's size.
- `src/sw.ts` reproduces today's generated worker: `precacheAndRoute(self.__WB_MANIFEST)`, `cleanupOutdatedCaches()`, a `NavigationRoute` to `/index.html` with the exact `navigateFallbackDenylist` from init.md §6.5 and mcp.md, the `remote-images` `CacheFirst` route with its expiration and cacheable-response plugins, and `clientsClaim`, with `skipWaiting` only on a `SKIP_WAITING` message from the update dialog. Add `workbox-precaching`, `workbox-routing`, `workbox-strategies`, `workbox-expiration`, `workbox-cacheable-response` and `workbox-core` as dependencies.
- `push` shows `showNotification(title, {body, tag, icon: "/pwa-192x192.png", badge, data: {url}})`. `notificationclick` focuses an open fin window and navigates it to `data.url`, or opens a new one. The memory router reads its initial entry from the URL, so `/budgets` opens the right page.
- `lib/hooks/use-push-status.ts` exposes `unsupported | disabled | denied | off | on` via `useSyncExternalStore` over `Notification.permission` (a `permissions.query` change listener) and the registration's current subscription.
- `lib/queries/push.ts`: `usePushConfig`, `useEnablePush` (on tap: `Notification.requestPermission()` → `pushManager.subscribe({userVisibleOnly: true, applicationServerKey})` → `PUT`), `useDisablePush` (`unsubscribe()` → `DELETE`), `useTestPush`.
- The alerts card on `/budgets` shows a switch and **Send test**. Tapping **Send test** shows the toast "Test notification in 10 seconds. Lock your phone or switch apps to see it." and disables the button for 60 seconds; a 429 shows the remaining seconds from `Retry-After`. Delivery results are not returned to the client: the test is sent after the response, so outcomes appear only in `fin_push_deliveries_total` and the logs. `denied` explains how to re-allow notifications in system settings. On iOS outside standalone mode (only reachable with the dev install-gate escape hatch) it says alerts need the installed app.
- When push is on, `AuthenticatedLayout` re-sends the current subscription once per app start, so rotated endpoints are picked up without handling `pushsubscriptionchange`. Sign out deletes this device's subscription before calling logout.

## 6. Operations

- Generate VAPID keys once with `just vapid-keys` and add the three variables to the SOPS-managed manifest. `VAPID_SUBJECT` is `mailto:<operator email>`.
- Run migrations before rollout. Existing users see no budgets and alerts off.
- With a 15-minute `SYNC_CRON`, each active connection costs Plaid about 96 scheduled syncs a day instead of 4: `/accounts/get`, `/transactions/sync`, and for investment accounts `/investments/holdings/get` and `/investments/transactions/get`. The code calls `/accounts/get`, not the per-call-billed `/accounts/balance/get`. [INFERENCE] Transactions and Investments are billed per Item per month, so the extra calls should not change cost; confirm in each user's Plaid dashboard. Per-Item rate limits are per minute, far above one call per 15 minutes.
- `SYNC_COOLDOWN` defaults to `2m`. Scheduled syncs stamp that window, so a manual **Refresh** is throttled for at most 2 minutes after each scheduled run. Refresh and MCP `refresh_data` can together trigger at most one sync per connection every 2 minutes, about 720 a day at worst; Plaid's per-Item limits are per minute and higher than that.
- The stale-sync alert in init.md §5.8 now fires after 30 minutes without a successful scheduled run; update it wherever the alert rules live.

## 7. Verification

- Unit tests:
  - `BudgetService`: enum and amount validation, the 50-budget limit, `Check` pushes only for newly recorded alerts, `Update` clears alerts only when amount, period or currency changes, push errors never fail `Create`/`Update`/`Check`.
  - `PushService`: `ErrGone` deletes the subscription, success marks it, every outcome is recorded, disabled sender sends nothing. `ScheduleTest`: nothing is sent before the injected 10-second timer fires and everything is sent after it; a second call within 60 seconds is throttled with the right `RetryAfter`; disabled push or no subscriptions → `ErrConflict` without stamping the cooldown; cancelling the request context does not cancel the send.
  - `ConnectionService`: `Check` runs after a successful sync for every trigger, never after a failure, and its error does not change the sync outcome.
  - `NotificationService`: merges both kinds newest first and pages correctly across them.
  - Handlers: `/api/budgets` tenancy (404 for another user's budget), 409 duplicates, `/api/push/subscriptions` returns 409 when disabled, the `Notification` DTO never carries both nested objects.
- Manual (local, `SYNC_COOLDOWN=0`, seeded data): create a `FOOD_AND_DRINK` budget below the seeded spending → the Budgets badge appears, no banner appears, and one push arrives; Refresh → no second push; raise the amount above spending → the badge clears; lower it again → a new push. Enable alerts on an installed iOS 16.4+ PWA, an Android PWA and desktop Chrome; on each, tap **Send test**, lock the device, and see the notification about 10 seconds later; a second tap within 60 seconds is refused with the remaining time. Tap a notification → `/budgets`. Revoke permission in system settings → the next send records `gone` and removes the row.
- Tab bar on an installed PWA at 375 and 430 px: five equal icon tabs, badges at the icons' bottom right inside their tabs, VoiceOver reads each tab's name.
- Service worker regression: after the `injectManifest` switch, `/api/*`, `/auth/*`, `/oauth/*`, `/.well-known/*`, `/mcp` and `/swagger` still bypass `index.html`; card art still comes from `remote-images`; a new deploy still auto-updates.

## 8. Risks

- **iOS push**: only installed web apps on iOS 16.4+ get push, permission must come from a tap, and iOS may stop delivering to a PWA that has not been opened for a long time. In-app alerts cover the gap.
- **Plaid latency**: Plaid refreshes institution data on its own schedule, typically a few times a day. A 15-minute `SYNC_CRON` removes fin's own delay, not the bank's or Plaid's. `/transactions/refresh` is a paid add-on and is not used.
- **Period boundaries use the database clock**: in production `current_date` is UTC, so a monthly budget for a US user rolls over in the evening of the last day of the month.
- **webpush-go** has had no release since v1.4.0 (January 2025). The protocol is stable; if the library becomes a problem, replacing it is contained in `internal/push/webpush.go`.
- **Push after a lost alert**: if sending fails after the alert row is written, that period never pushes again for that budget. The Budgets badge still shows it.
