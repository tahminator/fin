package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/importer"
	"github.com/tahminator/fin/internal/repository"
)

type importAccounts struct {
	repository.AccountRepository
	account domain.Account
}

func (f importAccounts) Get(_ context.Context, _, id uuid.UUID) (domain.Account, error) {
	if id != f.account.ID {
		return domain.Account{}, domain.ErrNotFound
	}

	return f.account, nil
}

type importConnections struct {
	repository.ConnectionRepository
	connection domain.Connection
}

func (f importConnections) Get(context.Context, uuid.UUID, uuid.UUID) (domain.Connection, error) {
	return f.connection, nil
}

type importTransactions struct {
	repository.TransactionRepository
	upserted []domain.Transaction
}

func (f *importTransactions) Upsert(_ context.Context, _ uuid.UUID, transactions []domain.Transaction) error {
	f.upserted = append(f.upserted, transactions...)

	return nil
}

type importRepository struct {
	repository.TransactionImportRepository
	start *time.Time
	known []domain.NameCategory
}

func (f importRepository) ProviderStart(context.Context, uuid.UUID, uuid.UUID) (*time.Time, error) {
	return f.start, nil
}

func (f importRepository) ProviderNameCategories(context.Context, uuid.UUID, uuid.UUID) ([]domain.NameCategory, error) {
	return f.known, nil
}

func (f importRepository) ImportedRange(context.Context, uuid.UUID, uuid.UUID) (domain.ImportedRange, error) {
	return domain.ImportedRange{Count: 2}, nil
}

const importCSV = "Date,Bank RTN,Account Number,Transaction Type,Description,Debit,Credit,Check Number,Account Running Balance\n" +
	"2026-09-11,011103093,4370299103,DEBIT,TD ZELLE SENT 625400M0K2YJ Zelle ADA ,28.37,,,100\n" +
	"2026-09-10,011103093,4370299103,DEBIT,ROBINHOOD        DEBITS ,250,,,128.37\n" +
	"2026-09-10,011103093,4370299103,DEBIT,ROBINHOOD        DEBITS ,250,,,378.37\n" +
	"2026-09-09,011103093,4370299103,DEBIT,INTEGRAL AD -OSV PAYROLL101 ,,637.39,,628.37\n" +
	"2026-09-08,011103093,4370299103,DEBIT,CORNER DELI ,5.25,,,-9.02\n"

func newImportService(institution string, mask string, start *time.Time, known []domain.NameCategory) (*TransactionImportService, *importTransactions, domain.Account) {
	usd := "USD"
	account := domain.Account{ID: uuid.New(), ConnectionID: uuid.New(), Mask: &mask, Currency: &usd}
	transactions := &importTransactions{}

	return NewTransactionImportService(
		importAccounts{account: account},
		importConnections{connection: domain.Connection{InstitutionName: &institution}},
		transactions,
		importRepository{start: start, known: known},
		importer.Default(),
	), transactions, account
}

func TestImportKeepsOnlyRowsBeforeTheBankHistory(t *testing.T) {
	start := time.Date(2026, time.September, 11, 0, 0, 0, 0, time.UTC)
	known := []domain.NameCategory{
		{Name: "Robinhood", Category: "TRANSFER_OUT", Outflow: true},
		{Name: "Robinhood", Category: "TRANSFER_IN", Outflow: false},
		{Name: "INTEGRAL AD -OSV PAYROLL416", Category: "INCOME", Outflow: false},
	}
	svc, transactions, account := newImportService("TD Bank", "9103", &start, known)

	result, err := svc.Import(t.Context(), uuid.New(), account.ID, strings.NewReader(importCSV))
	if err != nil {
		t.Fatalf("Import: %v", err)
	}

	if result.Rows != 5 || result.Imported != 4 || result.Overlapping != 1 || !result.ProviderStart.Equal(start) {
		t.Fatalf("result = %+v", result)
	}

	got := transactions.upserted
	if len(got) != 4 {
		t.Fatalf("upserted %d", len(got))
	}

	wantCategories := []string{"TRANSFER_OUT", "TRANSFER_OUT", "INCOME", ""}

	for i, transaction := range got {
		category := ""
		if transaction.Category != nil {
			category = *transaction.Category
		}

		if category != wantCategories[i] {
			t.Errorf("row %d (%s) category = %q, want %q", i, transaction.Name, category, wantCategories[i])
		}

		if !domain.IsImportedExternalID(transaction.ExternalID) || !strings.HasPrefix(transaction.ExternalID, "import:td_bank:") {
			t.Errorf("row %d external id = %q", i, transaction.ExternalID)
		}

		if transaction.AccountID != account.ID || *transaction.Currency != "USD" || !transaction.PostedOn.Before(start) {
			t.Errorf("row %d = %+v", i, transaction)
		}
	}

	if got[0].ExternalID == got[1].ExternalID {
		t.Fatal("identical rows on one day share an external id")
	}

	repeat := &importTransactions{}
	svc.transactions = repeat

	if _, err := svc.Import(t.Context(), uuid.New(), account.ID, strings.NewReader(importCSV)); err != nil {
		t.Fatalf("Import again: %v", err)
	}

	for i := range got {
		if repeat.upserted[i].ExternalID != got[i].ExternalID {
			t.Fatalf("external id %d changed between imports", i)
		}
	}
}

func TestImportRejects(t *testing.T) {
	start := time.Date(2026, time.September, 11, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name        string
		institution string
		mask        string
		start       *time.Time
		want        error
		detail      string
	}{
		{"unsupported bank", "Chase", "9103", &start, domain.ErrUnsupported, "no file import"},
		{"another account", "TD Bank", "1234", &start, domain.ErrInvalidImport, "ending in 9103, not this one ending in 1234"},
		{"never synced", "TD Bank", "9103", nil, domain.ErrConflict, "sync this account first"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, transactions, account := newImportService(tt.institution, tt.mask, tt.start, nil)

			_, err := svc.Import(t.Context(), uuid.New(), account.ID, strings.NewReader(importCSV))
			if !errors.Is(err, tt.want) || !strings.Contains(err.Error(), tt.detail) {
				t.Fatalf("err = %v, want %v containing %q", err, tt.want, tt.detail)
			}

			if len(transactions.upserted) != 0 {
				t.Fatal("upserted on failure")
			}
		})
	}
}

func TestImportStatus(t *testing.T) {
	start := time.Date(2026, time.September, 11, 0, 0, 0, 0, time.UTC)

	svc, _, account := newImportService("TD Bank", "9103", &start, nil)

	status, err := svc.Status(t.Context(), uuid.New(), account.ID)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}

	if !status.Supported || status.Format != domain.ImportFormatTDBank || status.Institution != "TD Bank" || status.ImportedCount != 2 || !status.ProviderStart.Equal(start) {
		t.Fatalf("status = %+v", status)
	}

	unsupported, _, other := newImportService("Chase", "9103", &start, nil)

	status, err = unsupported.Status(t.Context(), uuid.New(), other.ID)
	if err != nil || status.Supported {
		t.Fatalf("status = %+v, err = %v", status, err)
	}
}
