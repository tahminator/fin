package service

import (
	"context"
	"log/slog"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
)

type TransactionService struct {
	transactions repository.TransactionRepository
	budgets      budgetChecker
}

func NewTransactionService(transactions repository.TransactionRepository, budgets budgetChecker) *TransactionService {
	return &TransactionService{transactions: transactions, budgets: budgets}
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
