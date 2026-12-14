package handler

import (
	"time"

	"github.com/tahminator/fin/internal/domain"
)

const maxImportBytes = 5 << 20

type AccountImport struct {
	Supported        bool                 `json:"supported" doc:"True when fin can read this bank's transaction export"`
	Format           *domain.ImportFormat `json:"format" enum:"td_bank" doc:"File format fin reads for this bank; null when unsupported"`
	Institution      *string              `json:"institution" doc:"Bank whose export fin reads; null when unsupported"`
	ProviderStartsOn *string              `json:"providerStartsOn" format:"date" doc:"Earliest bank-synced transaction; only older rows are imported"`
	ImportedCount    int                  `json:"importedCount" doc:"Transactions imported from files"`
	ImportedFrom     *string              `json:"importedFrom" format:"date"`
	ImportedTo       *string              `json:"importedTo" format:"date"`
}

func newAccountImport(status domain.ImportStatus) AccountImport {
	mapped := AccountImport{
		Supported:        status.Supported,
		ProviderStartsOn: formatOptionalDate(status.ProviderStart),
		ImportedCount:    status.ImportedCount,
		ImportedFrom:     formatOptionalDate(status.ImportedFrom),
		ImportedTo:       formatOptionalDate(status.ImportedTo),
	}

	if status.Supported {
		mapped.Format = &status.Format
		mapped.Institution = &status.Institution
	}

	return mapped
}

func formatOptionalDate(date *time.Time) *string {
	if date == nil {
		return nil
	}

	formatted := date.Format(dateLayout)

	return &formatted
}

type ImportTransactionsBody struct {
	CSV string `json:"csv" minLength:"1" maxLength:"5000000" doc:"Contents of the bank's CSV export"`
}

type ImportTransactionsInput struct {
	AccountID string `path:"accountId" format:"uuid"`
	Body      ImportTransactionsBody
}

type ImportResult struct {
	Rows             int    `json:"rows" doc:"Transactions read from the file"`
	Imported         int    `json:"imported" doc:"Rows before providerStartsOn, added or updated"`
	Overlapping      int    `json:"overlapping" doc:"Rows on or after providerStartsOn, skipped because the bank sync has them"`
	ProviderStartsOn string `json:"providerStartsOn" format:"date"`
}

type AccountImportOutput struct {
	Body AccountImport
}

type ImportResultOutput struct {
	Body ImportResult
}

type ClearImportedOutput struct {
	Body struct {
		Deleted int `json:"deleted"`
	}
}
