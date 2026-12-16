package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
)

const maxTransactionNoteLength = 500

type TransactionService struct {
	transactions repository.TransactionRepository
	budgets      budgetChecker
}

func NewTransactionService(transactions repository.TransactionRepository, budgets budgetChecker) *TransactionService {
	return &TransactionService{transactions: transactions, budgets: budgets}
}

func (s *TransactionService) SetExcluded(ctx context.Context, userID, id uuid.UUID, excluded bool) (domain.Transaction, error) {
	if err := s.transactions.SetExcluded(ctx, userID, id, excluded); err != nil {
		return domain.Transaction{}, err
	}

	if err := s.budgets.Check(ctx, userID); err != nil {
		slog.WarnContext(ctx, "check budgets after excluding a transaction", "transaction_id", id, "err", err)
	}

	return s.transactions.Get(ctx, userID, id)
}

func (s *TransactionService) SetNote(ctx context.Context, userID, id uuid.UUID, note *string) (domain.Transaction, error) {
	if note != nil {
		trimmed := strings.TrimSpace(*note)
		if utf8.RuneCountInString(trimmed) > maxTransactionNoteLength {
			return domain.Transaction{}, fmt.Errorf("%w: a note is at most %d characters", domain.ErrInvalidTransactionNote, maxTransactionNoteLength)
		}

		note = &trimmed
		if trimmed == "" {
			note = nil
		}
	}

	if err := s.transactions.SetNote(ctx, userID, id, note); err != nil {
		return domain.Transaction{}, err
	}

	return s.transactions.Get(ctx, userID, id)
}

func (s *TransactionService) SetCategory(ctx context.Context, userID, id uuid.UUID, category *string) (domain.Transaction, error) {
	if err := s.transactions.SetCategory(ctx, userID, id, category); err != nil {
		return domain.Transaction{}, err
	}

	if err := s.budgets.Check(ctx, userID); err != nil {
		slog.WarnContext(ctx, "check budgets after recategorizing", "transaction_id", id, "err", err)
	}

	return s.transactions.Get(ctx, userID, id)
}
