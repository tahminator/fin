package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/fin/internal/service"
)

type TermsHandler struct {
	users *service.UserService
}

func NewTermsHandler(users *service.UserService) *TermsHandler {
	return &TermsHandler{users: users}
}

func (h *TermsHandler) Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "accept-terms",
		Method:      http.MethodPut,
		Path:        "/me/terms",
		Summary:     "Accept the terms for the current user",
		Description: "Records that the user agrees the operator uses their provider keys and data only to run fin for them. Every other endpoint and the MCP server answer 403 until the current terms are accepted.",
		Tags:        []string{"auth"},
		Security:    cookieAuth,
	}, h.accept)
}

func (h *TermsHandler) accept(ctx context.Context, _ *struct{}) (*MeOutput, error) {
	user, err := h.users.AcceptTerms(ctx, UserFrom(ctx))
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &MeOutput{Body: newUser(user)}, nil
}
