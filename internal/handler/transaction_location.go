package handler

import (
	"context"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
)

const locatedTransactionLimit = 2000

type LocatedTransaction struct {
	Transaction
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Address   *string `json:"address"`
	City      *string `json:"city"`
	Region    *string `json:"region"`
	Country   *string `json:"country" doc:"ISO 3166-1 alpha-2 country code"`
}

func newLocatedTransaction(transaction domain.LocatedTransaction) LocatedTransaction {
	return LocatedTransaction{
		Transaction: newTransaction(transaction.Transaction),
		Latitude:    transaction.Latitude,
		Longitude:   transaction.Longitude,
		Address:     transaction.Address,
		City:        transaction.City,
		Region:      transaction.Region,
		Country:     transaction.Country,
	}
}

type TransactionLocations struct {
	Items     []LocatedTransaction `json:"items" nullable:"false" doc:"Newest first"`
	Truncated bool                 `json:"truncated" doc:"True when more located transactions exist than were returned"`
}

type TransactionLocationsInput struct {
	Days               int                  `query:"days" minimum:"1" maximum:"365" default:"30" doc:"Number of days, ending today"`
	All                bool                 `query:"all" doc:"Cover every transaction up to today; days is ignored"`
	AccountID          string               `query:"accountId" format:"uuid" doc:"Only transactions of this account"`
	ExcludeAccountID   []string             `query:"excludeAccountId,explode" format:"uuid" doc:"Exclude transactions of these accounts"`
	ExcludeAccountType []domain.AccountType `query:"excludeAccountType,explode" enum:"depository,credit,loan,investment,other" doc:"Exclude transactions of accounts of these types"`
}

type TransactionLocationsOutput struct {
	Body TransactionLocations
}

func (h *TransactionHandler) locations(ctx context.Context, input *TransactionLocationsInput) (*TransactionLocationsOutput, error) {
	filter := repository.LocatedTransactionFilter{ExcludeAccountTypes: input.ExcludeAccountType}

	if !input.All {
		filter.Days = &input.Days
	}

	if input.AccountID != "" {
		accountID, err := uuid.Parse(input.AccountID)
		if err != nil {
			return nil, huma.Error422UnprocessableEntity("accountId must be a UUID")
		}

		filter.AccountID = &accountID
	}

	excludeAccountIDs, err := parseExcludeAccountIDs(input.ExcludeAccountID)
	if err != nil {
		return nil, err
	}

	if len(excludeAccountIDs) > 0 {
		filter.ExcludeAccountID = excludeAccountIDs
	}

	transactions, err := h.transactions.ListLocated(ctx, UserFrom(ctx).ID, filter, locatedTransactionLimit+1)
	if err != nil {
		return nil, problem(ctx, err)
	}

	truncated := len(transactions) > locatedTransactionLimit
	if truncated {
		transactions = transactions[:locatedTransactionLimit]
	}

	return &TransactionLocationsOutput{Body: TransactionLocations{
		Items:     mapItems(transactions, newLocatedTransaction),
		Truncated: truncated,
	}}, nil
}
