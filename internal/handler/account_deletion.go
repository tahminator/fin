package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/fin/internal/service"
)

type AccountDeletionHandler struct {
	users   *service.UserService
	cookies CookieConfig
}

func NewAccountDeletionHandler(users *service.UserService, cookies CookieConfig) *AccountDeletionHandler {
	return &AccountDeletionHandler{users: users, cookies: cookies}
}

func (h *AccountDeletionHandler) Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "delete-me",
		Method:      http.MethodDelete,
		Path:        "/me",
		Summary:     "Permanently delete the current user and all of their data",
		Tags:        []string{"auth"},
		Security:    cookieAuth,
	}, h.remove)
}

type DeleteAccountBody struct {
	Confirmation string `json:"confirmation" maxLength:"100" doc:"Must be the exact phrase \"I want to delete my account\""`
}

type DeleteAccountInput struct {
	Body DeleteAccountBody
}

type DeletedAccount struct {
	UnrevokedInstitutions []string `json:"unrevokedInstitutions" nullable:"false" doc:"Banks that could not be disconnected at Plaid; remove them from the Plaid dashboard"`
}

type DeleteAccountOutput struct {
	SetCookie http.Cookie `header:"Set-Cookie"`
	Body      DeletedAccount
}

func (h *AccountDeletionHandler) remove(ctx context.Context, input *DeleteAccountInput) (*DeleteAccountOutput, error) {
	unrevoked, err := h.users.DeleteAccount(ctx, UserFrom(ctx), input.Body.Confirmation)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &DeleteAccountOutput{
		SetCookie: *sessionCookie(h.cookies, "", -1),
		Body:      DeletedAccount{UnrevokedInstitutions: unrevoked},
	}, nil
}
