package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
	"github.com/tahminator/fin/internal/service"
)

type PlaidKeyStatus struct {
	Configured  bool                        `json:"configured"`
	Environment *domain.ProviderEnvironment `json:"environment" enum:"sandbox,production" doc:"null until configured"`
	ClientID    *string                     `json:"clientId" doc:"null until configured"`
}

type AlpacaKeyStatus struct {
	Configured bool `json:"configured"`
}

type ProviderKeys struct {
	Plaid            PlaidKeyStatus  `json:"plaid"`
	Alpaca           AlpacaKeyStatus `json:"alpaca"`
	PlaidRedirectURI string          `json:"plaidRedirectUri" doc:"Register this exact URI under Allowed redirect URIs in the Plaid dashboard"`
}

type SavePlaidKeysBody struct {
	Environment domain.ProviderEnvironment `json:"environment" enum:"sandbox,production"`
	ClientID    string                     `json:"clientId" minLength:"1" maxLength:"200"`
	Secret      string                     `json:"secret" minLength:"1" maxLength:"200"`
}

type SaveAlpacaKeysBody struct {
	KeyID     string `json:"keyId" minLength:"1" maxLength:"200"`
	SecretKey string `json:"secretKey" minLength:"1" maxLength:"200"`
}

type SavePlaidKeysInput struct {
	Body SavePlaidKeysBody
}

type SaveAlpacaKeysInput struct {
	Body SaveAlpacaKeysBody
}

type ProviderKeysOutput struct {
	Body ProviderKeys
}

type ProviderKeysHandler struct {
	credentials repository.CredentialRepository
	service     *service.CredentialService
}

func NewProviderKeysHandler(credentials repository.CredentialRepository, credentialService *service.CredentialService) *ProviderKeysHandler {
	return &ProviderKeysHandler{credentials: credentials, service: credentialService}
}

func (h *ProviderKeysHandler) Register(api huma.API) {
	tags := []string{"provider-keys"}

	huma.Register(api, huma.Operation{
		OperationID: "get-provider-keys",
		Method:      http.MethodGet,
		Path:        "/provider-keys",
		Summary:     "Which Plaid and Alpaca keys are configured",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.get)

	huma.Register(api, huma.Operation{
		OperationID: "save-plaid-keys",
		Method:      http.MethodPut,
		Path:        "/provider-keys/plaid",
		Summary:     "Verify and store the user's Plaid keys",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.savePlaid)

	huma.Register(api, huma.Operation{
		OperationID: "save-alpaca-keys",
		Method:      http.MethodPut,
		Path:        "/provider-keys/alpaca",
		Summary:     "Verify and store the user's Alpaca market data keys",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.saveAlpaca)
}

func (h *ProviderKeysHandler) get(ctx context.Context, _ *struct{}) (*ProviderKeysOutput, error) {
	return h.status(ctx)
}

func (h *ProviderKeysHandler) savePlaid(ctx context.Context, input *SavePlaidKeysInput) (*ProviderKeysOutput, error) {
	err := h.service.SavePlaid(ctx, UserFrom(ctx).ID, service.PlaidKeys{
		Environment: input.Body.Environment,
		ClientID:    input.Body.ClientID,
		Secret:      input.Body.Secret,
	})
	if err != nil {
		return nil, problem(ctx, err)
	}

	return h.status(ctx)
}

func (h *ProviderKeysHandler) saveAlpaca(ctx context.Context, input *SaveAlpacaKeysInput) (*ProviderKeysOutput, error) {
	err := h.service.SaveAlpaca(ctx, UserFrom(ctx).ID, service.AlpacaKeys{
		KeyID:     input.Body.KeyID,
		SecretKey: input.Body.SecretKey,
	})
	if err != nil {
		return nil, problem(ctx, err)
	}

	return h.status(ctx)
}

func (h *ProviderKeysHandler) status(ctx context.Context) (*ProviderKeysOutput, error) {
	credentials, err := h.credentials.ListByUser(ctx, UserFrom(ctx).ID)
	if err != nil {
		return nil, problem(ctx, err)
	}

	keys := ProviderKeys{PlaidRedirectURI: h.service.PlaidRedirectURI()}

	for _, credential := range credentials {
		switch credential.Provider {
		case domain.ProviderPlaid:
			keys.Plaid = PlaidKeyStatus{
				Configured:  true,
				Environment: &credential.Environment,
				ClientID:    &credential.ClientID,
			}
		case domain.ProviderAlpaca:
			keys.Alpaca = AlpacaKeyStatus{Configured: true}
		}
	}

	return &ProviderKeysOutput{Body: keys}, nil
}
