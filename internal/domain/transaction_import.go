package domain

import (
	"errors"
	"strings"
	"time"
)

type ImportFormat string

const ImportFormatTDBank ImportFormat = "td_bank"

func (f ImportFormat) Valid() bool {
	return f == ImportFormatTDBank
}

const ImportedExternalIDPrefix = "import:"

var ErrInvalidImport = errors.New("invalid import")

type ImportedRow struct {
	Line          int
	PostedOn      time.Time
	Amount        string
	Description   string
	AccountNumber string
	Category      *string
}

type ImportStatus struct {
	Supported     bool
	Format        ImportFormat
	Institution   string
	ProviderStart *time.Time
	ImportedCount int
	ImportedFrom  *time.Time
	ImportedTo    *time.Time
}

type ImportedRange struct {
	Count int        `db:"count"`
	From  *time.Time `db:"first_posted_on"`
	To    *time.Time `db:"last_posted_on"`
}

type ImportResult struct {
	Rows          int
	Imported      int
	Overlapping   int
	ProviderStart time.Time
}

type NameCategory struct {
	Name     string `db:"name"`
	Category string `db:"category"`
	Outflow  bool   `db:"outflow"`
}

func IsImportedExternalID(externalID string) bool {
	return strings.HasPrefix(externalID, ImportedExternalIDPrefix)
}
