package handler

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"time"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
	"github.com/tahminator/fin/internal/service"
)

const dateLayout = time.DateOnly

type Transaction struct {
	ID           uuid.UUID `json:"id"`
	AccountID    uuid.UUID `json:"accountId"`
	AccountName  string    `json:"accountName"`
	Amount       string    `json:"amount" doc:"Decimal string; negative is an outflow"`
	Currency     *string   `json:"currency"`
	PostedOn     string    `json:"postedOn" format:"date"`
	AuthorizedOn *string   `json:"authorizedOn" format:"date"`
	Name         string    `json:"name"`
	MerchantName *string   `json:"merchantName"`
	Category     *string   `json:"category"`
	Pending      bool      `json:"pending"`

	CategoryEdited       bool       `json:"categoryEdited" doc:"True when the category was changed in fin instead of coming from the bank"`
	CustomCategoryID     *uuid.UUID `json:"customCategoryId" doc:"Your custom category for this transaction, or null"`
	CustomCategoryManual bool       `json:"customCategoryManual" doc:"True when the custom category was chosen by hand rather than by a keyword rule"`
	Excluded             bool       `json:"excluded" doc:"True when marked as paid back: still listed, but not counted toward spending or budgets"`
	Note                 *string    `json:"note" doc:"Your own note on this transaction, or null"`
}

func newTransaction(transaction domain.Transaction) Transaction {
	mapped := Transaction{
		ID:           transaction.ID,
		AccountID:    transaction.AccountID,
		AccountName:  transaction.AccountName,
		Amount:       transaction.Amount,
		Currency:     transaction.Currency,
		PostedOn:     transaction.PostedOn.Format(dateLayout),
		Name:         transaction.Name,
		MerchantName: transaction.MerchantName,
		Category:     transaction.Category,
		Pending:      transaction.Pending,

		CategoryEdited:       transaction.CategoryEdited,
		CustomCategoryID:     transaction.CustomCategoryID,
		CustomCategoryManual: transaction.CustomCategoryManual,
		Excluded:             transaction.Excluded,
		Note:                 transaction.Note,
	}

	if transaction.AuthorizedOn != nil {
		authorizedOn := transaction.AuthorizedOn.Format(dateLayout)
		mapped.AuthorizedOn = &authorizedOn
	}

	return mapped
}

type TransactionDetail struct {
	Transaction
	ExternalID     string     `json:"externalId"`
	SubscriptionID *uuid.UUID `json:"subscriptionId" doc:"The subscription this charge belongs to, or null"`
}

type GetTransactionInput struct {
	TransactionID string `path:"transactionId" format:"uuid"`
}

type TransactionOutput struct {
	Body TransactionDetail
}

type TransactionCategoryBody struct {
	Category *string `json:"category" enum:"BANK_FEES,ENTERTAINMENT,FOOD_AND_DRINK,GENERAL_MERCHANDISE,GENERAL_SERVICES,GOVERNMENT_AND_NON_PROFIT,HOME_IMPROVEMENT,MEDICAL,PERSONAL_CARE,RENT_AND_UTILITIES,TRANSPORTATION,TRAVEL,OTHER,INCOME,TRANSFER_IN,TRANSFER_OUT,LOAN_PAYMENTS,LOAN_DISBURSEMENTS" doc:"Plaid primary category, or null to use the bank's category again"`
}

type TransactionExcludedBody struct {
	Excluded bool `json:"excluded" doc:"True to stop counting this transaction toward spending and budgets, for example when you were paid back"`
}

type SetTransactionExcludedInput struct {
	GetTransactionInput
	Body TransactionExcludedBody
}

type TransactionNoteBody struct {
	Note *string `json:"note" maxLength:"500" doc:"Your note, or null or blank to remove it"`
}

type SetTransactionNoteInput struct {
	GetTransactionInput
	Body TransactionNoteBody
}

type SetTransactionCategoryInput struct {
	GetTransactionInput
	Body TransactionCategoryBody
}

type ListTransactionsInput struct {
	PageParams
	AccountID          string               `query:"accountId" format:"uuid" doc:"Only transactions of this account"`
	ExcludeAccountID   []string             `query:"excludeAccountId,explode" format:"uuid" doc:"Exclude transactions of these accounts"`
	ExcludeAccountType []domain.AccountType `query:"excludeAccountType,explode" enum:"depository,credit,loan,investment,other" doc:"Exclude transactions of accounts of these types"`
	Category           string               `query:"category" pattern:"^[A-Z_]+$" doc:"Only transactions with this Plaid primary category; UNCATEGORIZED for those without one"`
	SubscriptionID     string               `query:"subscriptionId" format:"uuid" doc:"Only the charges of this subscription"`
	Search             string               `query:"search" maxLength:"100" doc:"Only transactions whose name or merchant contains this text, or whose amount equals it when it is a number such as 64 or $12.50"`
	From               string               `query:"from" format:"date" doc:"Only transactions posted on or after this day"`
	To                 string               `query:"to" format:"date" doc:"Only transactions posted on or before this day"`
	MinAmount          string               `query:"minAmount" pattern:"^[0-9]+(\\.[0-9]{1,2})?$" doc:"Only transactions of at least this much, in or out"`
	MaxAmount          string               `query:"maxAmount" pattern:"^[0-9]+(\\.[0-9]{1,2})?$" doc:"Only transactions of at most this much, in or out"`
}

var searchAmountPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,2})?$`)

func optionalString(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

func optionalDate(value, name string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}

	day, err := time.Parse(dateLayout, value)
	if err != nil {
		return nil, huma.Error422UnprocessableEntity(name + " must be a date")
	}

	return &day, nil
}

func applySearch(filter *repository.TransactionFilter, input *ListTransactionsInput) error {
	search := strings.TrimSpace(input.Search)
	filter.Search = optionalString(search)

	amount := strings.NewReplacer("$", "", ",", "").Replace(search)
	if searchAmountPattern.MatchString(amount) {
		filter.SearchAmount = &amount
	}

	from, err := optionalDate(input.From, "from")
	if err != nil {
		return err
	}

	to, err := optionalDate(input.To, "to")
	if err != nil {
		return err
	}

	filter.From = from
	filter.To = to
	filter.MinAmount = optionalString(input.MinAmount)
	filter.MaxAmount = optionalString(input.MaxAmount)

	return nil
}

type TransactionHandler struct {
	transactions  repository.TransactionRepository
	categories    *service.TransactionService
	subscriptions *service.SubscriptionService
}

func NewTransactionHandler(
	transactions repository.TransactionRepository,
	categories *service.TransactionService,
	subscriptions *service.SubscriptionService,
) *TransactionHandler {
	return &TransactionHandler{transactions: transactions, categories: categories, subscriptions: subscriptions}
}

func (h *TransactionHandler) Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "list-transaction-locations",
		Method:      http.MethodGet,
		Path:        "/transactions/locations",
		Summary:     "List transactions that carry a map location, newest first",
		Tags:        []string{"transactions"},
		Security:    cookieAuth,
	}, h.locations)

	huma.Register(api, huma.Operation{
		OperationID: "get-transaction",
		Method:      http.MethodGet,
		Path:        "/transactions/{transactionId}",
		Summary:     "Get a transaction",
		Tags:        []string{"transactions"},
		Security:    cookieAuth,
	}, h.get)

	huma.Register(api, huma.Operation{
		OperationID: "list-transactions",
		Method:      http.MethodGet,
		Path:        "/transactions",
		Summary:     "List transactions, newest first",
		Tags:        []string{"transactions"},
		Security:    cookieAuth,
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID: "set-transaction-category",
		Method:      http.MethodPut,
		Path:        "/transactions/{transactionId}/category",
		Summary:     "Change a transaction's category, or reset it to the bank's",
		Tags:        []string{"transactions"},
		Security:    cookieAuth,
	}, h.setCategory)

	huma.Register(api, huma.Operation{
		OperationID: "set-transaction-excluded",
		Method:      http.MethodPut,
		Path:        "/transactions/{transactionId}/excluded",
		Summary:     "Stop or start counting a transaction toward spending and budgets",
		Tags:        []string{"transactions"},
		Security:    cookieAuth,
	}, h.setExcluded)

	huma.Register(api, huma.Operation{
		OperationID: "set-transaction-note",
		Method:      http.MethodPut,
		Path:        "/transactions/{transactionId}/note",
		Summary:     "Set or remove your note on a transaction",
		Tags:        []string{"transactions"},
		Security:    cookieAuth,
	}, h.setNote)

	huma.Register(api, huma.Operation{
		OperationID: "set-transaction-subscription",
		Method:      http.MethodPost,
		Path:        "/transactions/{transactionId}/subscription",
		Summary:     "Count a charge's merchant as a subscription, or stop counting it",
		Tags:        []string{"transactions"},
		Security:    cookieAuth,
	}, h.setSubscription)
}

func (h *TransactionHandler) get(ctx context.Context, input *GetTransactionInput) (*TransactionOutput, error) {
	id, err := uuid.Parse(input.TransactionID)
	if err != nil {
		return nil, huma.Error422UnprocessableEntity("transactionId must be a UUID")
	}

	transaction, err := h.transactions.Get(ctx, UserFrom(ctx).ID, id)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return h.detail(ctx, transaction)
}

func (h *TransactionHandler) detail(ctx context.Context, transaction domain.Transaction) (*TransactionOutput, error) {
	subscriptionID, err := h.subscriptions.SubscriptionOf(ctx, UserFrom(ctx).ID, transaction.ID)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return newTransactionOutput(transaction, subscriptionID), nil
}

func newTransactionOutput(transaction domain.Transaction, subscriptionID *uuid.UUID) *TransactionOutput {
	return &TransactionOutput{Body: TransactionDetail{
		Transaction:    newTransaction(transaction),
		ExternalID:     transaction.ExternalID,
		SubscriptionID: subscriptionID,
	}}
}

func (h *TransactionHandler) setCategory(ctx context.Context, input *SetTransactionCategoryInput) (*TransactionOutput, error) {
	id, err := uuid.Parse(input.TransactionID)
	if err != nil {
		return nil, huma.Error422UnprocessableEntity("transactionId must be a UUID")
	}

	transaction, err := h.categories.SetCategory(ctx, UserFrom(ctx).ID, id, input.Body.Category)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return h.detail(ctx, transaction)
}

func (h *TransactionHandler) setExcluded(ctx context.Context, input *SetTransactionExcludedInput) (*TransactionOutput, error) {
	id, err := uuid.Parse(input.TransactionID)
	if err != nil {
		return nil, huma.Error422UnprocessableEntity("transactionId must be a UUID")
	}

	transaction, err := h.categories.SetExcluded(ctx, UserFrom(ctx).ID, id, input.Body.Excluded)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return h.detail(ctx, transaction)
}

func (h *TransactionHandler) setNote(ctx context.Context, input *SetTransactionNoteInput) (*TransactionOutput, error) {
	id, err := uuid.Parse(input.TransactionID)
	if err != nil {
		return nil, huma.Error422UnprocessableEntity("transactionId must be a UUID")
	}

	transaction, err := h.categories.SetNote(ctx, UserFrom(ctx).ID, id, input.Body.Note)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return h.detail(ctx, transaction)
}

func (h *TransactionHandler) setSubscription(ctx context.Context, input *SetTransactionSubscriptionInput) (*TransactionOutput, error) {
	id, err := uuid.Parse(input.TransactionID)
	if err != nil {
		return nil, huma.Error422UnprocessableEntity("transactionId must be a UUID")
	}

	transaction, subscriptionID, err := h.subscriptions.SetTransactionSubscription(ctx, UserFrom(ctx).ID, id, input.Body.Subscribed)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return newTransactionOutput(transaction, subscriptionID), nil
}

func (h *TransactionHandler) list(ctx context.Context, input *ListTransactionsInput) (*PageOutput[Transaction], error) {
	filter := repository.TransactionFilter{ExcludeAccountTypes: input.ExcludeAccountType}

	if err := applySearch(&filter, input); err != nil {
		return nil, err
	}

	switch input.Category {
	case "":
	case domain.UncategorizedSpending:
		filter.Uncategorized = true
	default:
		filter.Category = &input.Category
	}

	if input.SubscriptionID != "" {
		subscriptionID, err := uuid.Parse(input.SubscriptionID)
		if err != nil {
			return nil, huma.Error422UnprocessableEntity("subscriptionId must be a UUID")
		}

		filter.SubscriptionID = &subscriptionID
	}

	if input.AccountID != "" {
		accountID, err := uuid.Parse(input.AccountID)
		if err != nil {
			return nil, huma.Error422UnprocessableEntity("accountId must be a UUID")
		}

		filter.AccountID = &accountID
	}

	if len(input.ExcludeAccountID) > 0 {
		excludeAccountIDs := make([]uuid.UUID, len(input.ExcludeAccountID))

		for i, raw := range input.ExcludeAccountID {
			excludeAccountID, err := uuid.Parse(raw)
			if err != nil {
				return nil, huma.Error422UnprocessableEntity("excludeAccountId must be a list of UUIDs")
			}

			excludeAccountIDs[i] = excludeAccountID
		}

		filter.ExcludeAccountID = excludeAccountIDs
	}

	transactions, total, err := h.transactions.ListByUser(ctx, UserFrom(ctx).ID, filter, input.Limit(), input.Offset())
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &PageOutput[Transaction]{Body: NewPage(mapItems(transactions, newTransaction), input.PageParams, total)}, nil
}
