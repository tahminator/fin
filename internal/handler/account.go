package handler

import (
	"context"
	"net/http"
	"strings"
	"unicode/utf8"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
)

type Account struct {
	ID                 uuid.UUID             `json:"id"`
	ConnectionID       uuid.UUID             `json:"connectionId"`
	InstitutionName    *string               `json:"institutionName"`
	InstitutionLogoURL *string               `json:"institutionLogoUrl"`
	Name               string                `json:"name" doc:"The bank's name for the account"`
	Nickname           *string               `json:"nickname" doc:"Name the user gave the account"`
	DisplayName        string                `json:"displayName" doc:"Nickname when set, otherwise the bank's name"`
	OfficialName       *string               `json:"officialName"`
	Mask               *string               `json:"mask"`
	Type               domain.AccountType    `json:"type" enum:"depository,credit,loan,investment,other"`
	Subtype            *string               `json:"subtype"`
	CurrentBalance     *string               `json:"currentBalance" doc:"Decimal string"`
	AvailableBalance   *string               `json:"availableBalance" doc:"Decimal string"`
	Currency           *string               `json:"currency"`
	CardArtID          *string               `json:"cardArtId" doc:"Catalog ID of the card shown for this account"`
	CardArtURL         *string               `json:"cardArtUrl" doc:"Card image URL; null shows the default icon"`
	CardArtSource      *domain.CardArtSource `json:"cardArtSource" enum:"matched,selected" doc:"null until the card has been matched"`
}

func newAccount(account domain.Account) Account {
	return Account{
		ID:                 account.ID,
		ConnectionID:       account.ConnectionID,
		InstitutionName:    account.InstitutionName,
		InstitutionLogoURL: institutionLogoURL(account.InstitutionURL),
		Name:               account.Name,
		Nickname:           account.Nickname,
		DisplayName:        account.DisplayName(),
		OfficialName:       account.OfficialName,
		Mask:               account.Mask,
		Type:               account.Type,
		Subtype:            account.Subtype,
		CurrentBalance:     account.CurrentBalance,
		AvailableBalance:   account.AvailableBalance,
		Currency:           account.Currency,
		CardArtID:          account.CardArtID,
		CardArtURL:         account.CardArtURL,
		CardArtSource:      account.CardArtSource,
	}
}

type ListAccountsInput struct {
	PageParams
	ConnectionID string               `query:"connectionId" format:"uuid" doc:"Only accounts of this connection"`
	ExcludeType  []domain.AccountType `query:"excludeType,explode" enum:"depository,credit,loan,investment,other" doc:"Leave out accounts of these types"`
}

type GetAccountInput struct {
	AccountID string `path:"accountId" format:"uuid"`
}

const maxNicknameLength = 40

type SetAccountNicknameBody struct {
	Nickname *string `json:"nickname" doc:"Up to 40 characters; blank or null clears the nickname"`
}

type SetAccountNicknameInput struct {
	AccountID string `path:"accountId" format:"uuid"`
	Body      SetAccountNicknameBody
}

type AccountHandler struct {
	accounts repository.AccountRepository
}

func NewAccountHandler(accounts repository.AccountRepository) *AccountHandler {
	return &AccountHandler{accounts: accounts}
}

func (h *AccountHandler) Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "list-accounts",
		Method:      http.MethodGet,
		Path:        "/accounts",
		Summary:     "List accounts",
		Tags:        []string{"accounts"},
		Security:    cookieAuth,
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID: "get-account",
		Method:      http.MethodGet,
		Path:        "/accounts/{accountId}",
		Summary:     "Get an account",
		Tags:        []string{"accounts"},
		Security:    cookieAuth,
	}, h.get)

	huma.Register(api, huma.Operation{
		OperationID: "set-account-nickname",
		Method:      http.MethodPut,
		Path:        "/accounts/{accountId}/nickname",
		Summary:     "Set or clear an account's nickname",
		Tags:        []string{"accounts"},
		Security:    cookieAuth,
	}, h.setNickname)
}

func (h *AccountHandler) get(ctx context.Context, input *GetAccountInput) (*AccountOutput, error) {
	id, err := parseID(input.AccountID)
	if err != nil {
		return nil, err
	}

	account, err := h.accounts.Get(ctx, UserFrom(ctx).ID, id)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &AccountOutput{Body: newAccount(account)}, nil
}

func (h *AccountHandler) list(ctx context.Context, input *ListAccountsInput) (*PageOutput[Account], error) {
	filter := repository.AccountFilter{ExcludeTypes: input.ExcludeType}

	if input.ConnectionID != "" {
		connectionID, err := uuid.Parse(input.ConnectionID)
		if err != nil {
			return nil, huma.Error422UnprocessableEntity("connectionId must be a UUID")
		}

		filter.ConnectionID = &connectionID
	}

	accounts, total, err := h.accounts.ListByUser(ctx, UserFrom(ctx).ID, filter, input.Limit(), input.Offset())
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &PageOutput[Account]{Body: NewPage(mapItems(accounts, newAccount), input.PageParams, total)}, nil
}

func (h *AccountHandler) setNickname(ctx context.Context, input *SetAccountNicknameInput) (*AccountOutput, error) {
	id, err := parseID(input.AccountID)
	if err != nil {
		return nil, err
	}

	nickname, err := parseNickname(input.Body.Nickname)
	if err != nil {
		return nil, err
	}

	account, err := h.accounts.SetNickname(ctx, UserFrom(ctx).ID, id, nickname)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &AccountOutput{Body: newAccount(account)}, nil
}

func parseNickname(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}

	nickname := strings.TrimSpace(*raw)

	if nickname == "" {
		return nil, nil
	}

	if utf8.RuneCountInString(nickname) > maxNicknameLength {
		return nil, huma.Error422UnprocessableEntity("nickname must be at most 40 characters")
	}

	return &nickname, nil
}
