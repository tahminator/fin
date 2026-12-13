# Account editing

Users can give an account a nickname, such as "Main card", that fin shows instead of the bank's name. The account page gets an **Edit account** page that sets the nickname and, for credit cards, changes the card logo. One rule picks an account's image on every surface.

## Changes to earlier plans

- [init.md](init.md) §4 Database: migration `000021_add_account_nickname` adds `accounts.nickname`.
- [init.md](init.md) §5.5 Services: `CardArtService` no longer describes debit accounts as showing a generic icon. They show the bank's logo through `AccountLogo`.
- [init.md](init.md) §5.6 HTTP surface: `Account` gains `nickname` and `displayName`, and `PUT /api/accounts/{accountId}/nickname` is added.
- [init.md](init.md) §6.3 Data layer: `accounts.ts` gains `useSetAccountNickname`. The account page and card art bullets describe the Edit button, the edit page and its nested card picker.

## Database

- `000021_add_account_nickname` adds `nickname text` (nullable) to `accounts`. `NULL` means no nickname.
- Account upserts from sync never write `nickname`, so a sync cannot overwrite it.

## API

- `PUT /api/accounts/{accountId}/nickname` on `AccountHandler` takes `{nickname: string | null}` and returns the `Account`. The handler trims whitespace. A blank value or `null` clears the nickname. More than 40 characters after trimming returns 422. An unknown account, or one owned by another user, returns 404.
- `Account` keeps `name` as the bank's name, because card art search depends on it. It adds `nickname` (`string | null`) and `displayName`, which is the nickname when set and otherwise `name`. `domain.Account.DisplayName()` holds this rule.
- Server-joined account names use the nickname. These are `accountName` on transactions, transaction details and investment holdings and transactions, the account dimension of MCP aggregates, and `name` in the MCP account tools. The SQL is `COALESCE(a.nickname, a.name)`.

## Frontend

- `AccountLogo` (`src/components/account-logo.tsx`) is the one rule for an account's image. A credit account whose card art loads shows the card. Otherwise an account with an institution logo shows that logo in a circle. Otherwise the account-type icon shows in a muted circle. Transaction rows, Connections account rows and the account page hero for non-credit accounts use it. The hero keeps its large card for credit accounts. Home's account list shows the account-type icon (or card art) in a muted circle with the institution logo as a small badge at its bottom right.
- Every place that names an account to the user shows `displayName`: the account page title, Connections rows, Home's account list, the transactions filter and back labels. When a nickname is set, the account details add a **Bank name** row.
- The account page's header has an **Edit** button on the right. Tapping a credit card's art also opens the edit page. The **Change logo** button under the hero is gone.
- `/connections/accounts/:accountId/edit` (`accounts/edit.Page.tsx`) is a pushed page titled **Edit account**. Its **Nickname** section has a field prefilled with the nickname, with the bank's name as the placeholder and a 40-character limit. For credit accounts, its **Logo** section has a **Change logo** row with the current card thumbnail. **Save** (or Enter) saves the nickname and goes back to the account page. Errors show as a toast.
- `/connections/accounts/:accountId/edit/card` (`accounts/edit-card.Page.tsx`) is the card picker. It stacks over the edit page and returns to it when done.
- `useSetAccountNickname` invalidates finance data through `invalidateFinanceData`, because transactions embed the account name. That list now includes transaction details.
