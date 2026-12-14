package mcpserver

import (
	"context"
	"slices"
	"strings"
	"uuid"
)

var transactionCategories = append(slices.Clone(budgetCategories),
	"INCOME", "TRANSFER_IN", "TRANSFER_OUT", "LOAN_PAYMENTS", "LOAN_DISBURSEMENTS",
)

type SetTransactionCategoryInput struct {
	TransactionID string  `json:"transaction_id" jsonschema:"ID returned by search_transactions"`
	Category      *string `json:"category" jsonschema:"New category, or null to go back to the bank's category"`
}

type SetTransactionCategoryOutput struct {
	Transaction    TransactionOutput `json:"transaction"`
	CategoryEdited bool              `json:"category_edited" jsonschema:"True when fin uses a category set in fin instead of the bank's"`
}

func (t *toolset) setTransactionCategory(ctx context.Context, input SetTransactionCategoryInput) (SetTransactionCategoryOutput, error) {
	id, err := uuid.Parse(input.TransactionID)
	if err != nil {
		return SetTransactionCategoryOutput{}, invalidParams("transaction_id must be an ID returned by search_transactions")
	}

	if input.Category != nil && !slices.Contains(transactionCategories, *input.Category) {
		return SetTransactionCategoryOutput{}, invalidParams("category must be one of %s, or null for the bank's category", strings.Join(transactionCategories, ", "))
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	updated, err := t.deps.Categories.SetCategory(ctx, t.userID(), id, input.Category)
	if err != nil {
		return SetTransactionCategoryOutput{}, err
	}

	transaction, err := t.deps.Transactions.Get(ctx, t.userID(), id)
	if err != nil {
		return SetTransactionCategoryOutput{}, err
	}

	return SetTransactionCategoryOutput{Transaction: newTransactionOutput(transaction), CategoryEdited: updated.CategoryEdited}, nil
}

type SetSubscriptionInput struct {
	TransactionID string `json:"transaction_id" jsonschema:"ID of a charge from the merchant, returned by search_transactions"`
	Subscribed    bool   `json:"subscribed" jsonschema:"True to count the merchant's charges as a subscription, false to stop counting them"`
}

type SetSubscriptionOutput struct {
	TransactionID string `json:"transaction_id"`
	Subscribed    bool   `json:"subscribed" jsonschema:"Whether fin now counts the merchant's charges as a subscription"`
}

func (t *toolset) setSubscription(ctx context.Context, input SetSubscriptionInput) (SetSubscriptionOutput, error) {
	id, err := uuid.Parse(input.TransactionID)
	if err != nil {
		return SetSubscriptionOutput{}, invalidParams("transaction_id must be an ID returned by search_transactions")
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	_, subscription, err := t.deps.Subscriptions.SetTransactionSubscription(ctx, t.userID(), id, input.Subscribed)
	if err != nil {
		return SetSubscriptionOutput{}, err
	}

	return SetSubscriptionOutput{TransactionID: id.String(), Subscribed: subscription != nil}, nil
}
