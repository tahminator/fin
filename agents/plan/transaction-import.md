# Importing older transactions from a bank's CSV export

Some banks give Plaid only about 90 days of history (TD Bank's history in fin starts in September 2026), and an Item's history can't be extended after it is linked. The person can download a CSV export from the bank's own website and import it into the matching account. Imported transactions fill in the time before the bank sync's history and never replace anything Plaid returned. Conventions from [STYLEGUIDE.md](../../STYLEGUIDE.md) apply unchanged.

## Changes to earlier plans

- [init.md](init.md) §5.3 Repository interfaces: `TransactionImportRepository`.
- [init.md](init.md) §5.5 Services: `TransactionImportService`.
- [init.md](init.md) §5.6 HTTP surface: `GET`, `POST` and `DELETE /api/accounts/{accountId}/import`.
- [account-edit.md](account-edit.md): the account page gains an **Older history** section for supported banks.

## Data

No migration. Imported rows are ordinary `transactions` rows on the account, so spending, budgets, cash flow, the net worth backfill, search, the map and the MCP tools read them unchanged.

- `external_id` is `import:<format>:<hash>`, where the hash covers the posted date, amount, description and the row's occurrence among identical rows in the file. Re-importing the same or an overlapping export updates rows instead of duplicating them. Plaid IDs never start with `import:`, so sync's upserts and removals never touch imported rows.
- Imported rows are posted, have the account's currency, no merchant, location or authorized date.
- A changed category survives re-imports through the existing `category_override`.

## Never replacing Plaid data

- The cutoff is the earliest posted date among the account's non-imported transactions. Only rows strictly before it are imported; the rest are counted as overlapping and skipped.
- An account with no synced transactions can't import yet (409), because the cutoff is unknown.
- Every row's account number must end with the account's mask (422 otherwise), so a file from another account can't be imported by mistake.

## Parsers

`internal/importer` holds one `Parser` per bank behind a `Registry`:

- `Parser` has `Format()`, `Institution()`, `Supports(connection)` and `Parse(io.Reader) ([]domain.ImportedRow, error)`. Adding a bank is a new parser file plus a `domain.ImportFormat` constant, registered in `importer.Default()`.
- Shared CSV helpers find columns by header name (with aliases, case-insensitive, BOM tolerated), skip blank lines, report the file's line number in errors, cap files at 20,000 rows, and parse amounts like `1,010.00` or `$5`.
- `TDBank` (`td_bank`) matches Plaid institution `ins_14` or the name "TD Bank". It reads TD's US online banking export, `Date,Bank RTN,Account Number,Transaction Type,Description,Debit,Credit,Check Number,Account Running Balance`, with `YYYY-MM-DD` or `MM/DD/YYYY` dates. A debit is an outflow and a credit an inflow; each row has exactly one. Repeated spaces in descriptions collapse.

## Categories

Exports carry no category, and an uncategorized credit card payment would count as spending. Each row gets:

1. The most common Plaid category among the account's synced transactions whose names share the row's leading words (up to three, ignoring words with digits) and direction. `TD ZELLE SENT ... Zelle ADA` learns `TRANSFER_OUT` from synced Zelle payments.
2. Otherwise the parser's hint. TD: direct deposits and payroll are `INCOME`; Zelle, Venmo, transfers and `XFER` are `TRANSFER_OUT`/`TRANSFER_IN`; outgoing `PYMT`, `PAYMENT`, `EPAY` and `AUTOPAY` are `LOAN_PAYMENTS`.
3. Otherwise none. The person can change it like any other transaction.

## API

- `GET /api/accounts/{accountId}/import`: `supported`, `format`, `institution`, `providerStartsOn` (the cutoff), `importedCount`, `importedFrom`, `importedTo`. Unsupported banks return `supported: false`.
- `POST /api/accounts/{accountId}/import` with `{csv}` (up to 5 MB): returns `rows`, `imported`, `overlapping` and `providerStartsOn`. 422 for a file the parser can't read (with the line), another account's file, or an unsupported bank; 409 before the first sync.
- `DELETE /api/accounts/{accountId}/import`: removes the account's imported rows and returns `deleted`.

## Frontend

The account page shows **Older history** after Recent transactions when the bank is supported: **Bank sync starts** with the cutoff date, the imported count and date range with a remove button (confirmed in a dialog), and **Import TD Bank CSV**, a file picker. The footer says only transactions before the cutoff are added. A toast reports how many rows were imported and how many were skipped as already synced. Import and removal invalidate all finance data.

## Verification

- Parser tests: real TD export rows, blank lines, BOM, quoted thousands, both date formats, and rejected files with line numbers.
- Service tests: rows on or after the cutoff skipped, learned and hinted categories, stable external IDs across imports, identical rows kept apart, another account's file, unsupported bank, never-synced account.
- Against Postgres: importing twice leaves one copy, status reports the range, removal deletes only imported rows.
