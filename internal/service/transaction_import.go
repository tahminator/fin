package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/importer"
	"github.com/tahminator/fin/internal/repository"
)

type TransactionImportService struct {
	accounts     repository.AccountRepository
	connections  repository.ConnectionRepository
	transactions repository.TransactionRepository
	imports      repository.TransactionImportRepository
	parsers      importer.Registry
}

func NewTransactionImportService(
	accounts repository.AccountRepository,
	connections repository.ConnectionRepository,
	transactions repository.TransactionRepository,
	imports repository.TransactionImportRepository,
	parsers importer.Registry,
) *TransactionImportService {
	return &TransactionImportService{
		accounts:     accounts,
		connections:  connections,
		transactions: transactions,
		imports:      imports,
		parsers:      parsers,
	}
}

func (s *TransactionImportService) Status(ctx context.Context, userID, accountID uuid.UUID) (domain.ImportStatus, error) {
	_, parser, err := s.parser(ctx, userID, accountID)
	if err != nil {
		return domain.ImportStatus{}, err
	}

	if parser == nil {
		return domain.ImportStatus{}, nil
	}

	start, err := s.imports.ProviderStart(ctx, userID, accountID)
	if err != nil {
		return domain.ImportStatus{}, err
	}

	imported, err := s.imports.ImportedRange(ctx, userID, accountID)
	if err != nil {
		return domain.ImportStatus{}, err
	}

	return domain.ImportStatus{
		Supported:     true,
		Format:        parser.Format(),
		Institution:   parser.Institution(),
		ProviderStart: start,
		ImportedCount: imported.Count,
		ImportedFrom:  imported.From,
		ImportedTo:    imported.To,
	}, nil
}

func (s *TransactionImportService) Import(ctx context.Context, userID, accountID uuid.UUID, file io.Reader) (domain.ImportResult, error) {
	account, parser, err := s.parser(ctx, userID, accountID)
	if err != nil {
		return domain.ImportResult{}, err
	}

	if parser == nil {
		return domain.ImportResult{}, fmt.Errorf("%w: this bank has no file import", domain.ErrUnsupported)
	}

	rows, err := parser.Parse(file)
	if err != nil {
		return domain.ImportResult{}, err
	}

	if err := checkAccountNumber(account, rows); err != nil {
		return domain.ImportResult{}, err
	}

	start, err := s.imports.ProviderStart(ctx, userID, accountID)
	if err != nil {
		return domain.ImportResult{}, err
	}

	if start == nil {
		return domain.ImportResult{}, fmt.Errorf("%w: sync this account first so fin knows where the bank's history starts", domain.ErrConflict)
	}

	known, err := s.imports.ProviderNameCategories(ctx, userID, accountID)
	if err != nil {
		return domain.ImportResult{}, err
	}

	transactions := importedTransactions(account, parser.Format(), rows, *start, newCategoryGuesser(known))

	if err := s.transactions.Upsert(ctx, userID, transactions); err != nil {
		return domain.ImportResult{}, err
	}

	return domain.ImportResult{
		Rows:          len(rows),
		Imported:      len(transactions),
		Overlapping:   len(rows) - len(transactions),
		ProviderStart: *start,
	}, nil
}

func (s *TransactionImportService) Clear(ctx context.Context, userID, accountID uuid.UUID) (int, error) {
	if _, err := s.accounts.Get(ctx, userID, accountID); err != nil {
		return 0, err
	}

	return s.imports.DeleteImported(ctx, userID, accountID)
}

func (s *TransactionImportService) parser(ctx context.Context, userID, accountID uuid.UUID) (domain.Account, importer.Parser, error) {
	account, err := s.accounts.Get(ctx, userID, accountID)
	if err != nil {
		return domain.Account{}, nil, err
	}

	connection, err := s.connections.Get(ctx, userID, account.ConnectionID)
	if err != nil {
		return domain.Account{}, nil, err
	}

	parser, ok := s.parsers.For(connection)
	if !ok {
		return account, nil, nil
	}

	return account, parser, nil
}

func checkAccountNumber(account domain.Account, rows []domain.ImportedRow) error {
	if account.Mask == nil || *account.Mask == "" {
		return nil
	}

	for _, row := range rows {
		if row.AccountNumber != "" && !strings.HasSuffix(row.AccountNumber, *account.Mask) {
			return fmt.Errorf(
				"%w: line %d is for an account ending in %s, not this one ending in %s",
				domain.ErrInvalidImport,
				row.Line,
				lastDigits(row.AccountNumber, len(*account.Mask)),
				*account.Mask,
			)
		}
	}

	return nil
}

func lastDigits(value string, count int) string {
	if len(value) <= count {
		return value
	}

	return value[len(value)-count:]
}

func importedTransactions(
	account domain.Account,
	format domain.ImportFormat,
	rows []domain.ImportedRow,
	start time.Time,
	guesser categoryGuesser,
) []domain.Transaction {
	seen := map[string]int{}
	transactions := make([]domain.Transaction, 0, len(rows))

	for _, row := range rows {
		identity := strings.Join([]string{row.PostedOn.Format(time.DateOnly), row.Amount, row.Description}, "|")
		occurrence := seen[identity]
		seen[identity] = occurrence + 1

		if !row.PostedOn.Before(start) {
			continue
		}

		category := guesser.guess(row.Description, row.Amount)
		if category == nil {
			category = row.Category
		}

		transactions = append(transactions, domain.Transaction{
			AccountID:  account.ID,
			ExternalID: importedExternalID(format, identity, occurrence),
			Amount:     row.Amount,
			Currency:   account.Currency,
			PostedOn:   row.PostedOn,
			Name:       row.Description,
			Category:   category,
		})
	}

	return transactions
}

func importedExternalID(format domain.ImportFormat, identity string, occurrence int) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%s|%d", identity, occurrence))

	return domain.ImportedExternalIDPrefix + string(format) + ":" + hex.EncodeToString(sum[:16])
}
