package handler

import (
	"context"
	"net/http"
	"time"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/service"
)

type CustomCategory struct {
	ID        uuid.UUID               `json:"id"`
	Name      string                  `json:"name"`
	Parent    domain.SpendingCategory `json:"parent" enum:"BANK_FEES,ENTERTAINMENT,FOOD_AND_DRINK,GENERAL_MERCHANDISE,GENERAL_SERVICES,GOVERNMENT_AND_NON_PROFIT,HOME_IMPROVEMENT,MEDICAL,PERSONAL_CARE,RENT_AND_UTILITIES,TRANSPORTATION,TRAVEL,OTHER" doc:"The Plaid category this one sits under; its transactions count toward both"`
	Keywords  []string                `json:"keywords" doc:"Transactions whose name or merchant contains any of these, ignoring case, join this category automatically"`
	CreatedAt time.Time               `json:"createdAt"`
}

func newCustomCategory(category domain.CustomCategory) CustomCategory {
	keywords := category.Keywords
	if keywords == nil {
		keywords = []string{}
	}

	return CustomCategory{
		ID:        category.ID,
		Name:      category.Name,
		Parent:    category.Parent,
		Keywords:  keywords,
		CreatedAt: category.CreatedAt,
	}
}

type CustomCategoryBody struct {
	Name     string                  `json:"name" minLength:"1" maxLength:"40"`
	Parent   domain.SpendingCategory `json:"parent" enum:"BANK_FEES,ENTERTAINMENT,FOOD_AND_DRINK,GENERAL_MERCHANDISE,GENERAL_SERVICES,GOVERNMENT_AND_NON_PROFIT,HOME_IMPROVEMENT,MEDICAL,PERSONAL_CARE,RENT_AND_UTILITIES,TRANSPORTATION,TRAVEL,OTHER"`
	Keywords []string                `json:"keywords" maxItems:"20" doc:"Merchant or name keywords, up to 40 characters each"`
}

func (b CustomCategoryBody) input() domain.CustomCategoryInput {
	return domain.CustomCategoryInput{Name: b.Name, Parent: b.Parent, Keywords: b.Keywords}
}

type CustomCategoryPathInput struct {
	CategoryID string `path:"categoryId" format:"uuid"`
}

type CreateCustomCategoryInput struct {
	Body CustomCategoryBody
}

type UpdateCustomCategoryInput struct {
	CustomCategoryPathInput
	Body CustomCategoryBody
}

type CustomCategoryOutput struct {
	Body CustomCategory
}

type CustomCategoryList struct {
	Items []CustomCategory `json:"items"`
}

type CustomCategoryListOutput struct {
	Body CustomCategoryList
}

type TransactionCustomCategoryBody struct {
	CustomCategoryID *uuid.UUID `json:"customCategoryId" required:"false" nullable:"true" doc:"The custom category to put this transaction in, or null for none"`
	Automatic        bool       `json:"automatic,omitempty" required:"false" doc:"Let keyword rules decide again instead of a hand-picked choice"`
}

type SetTransactionCustomCategoryInput struct {
	TransactionID string `path:"transactionId" format:"uuid"`
	Body          TransactionCustomCategoryBody
}

type CustomCategoryHandler struct {
	categories *service.CustomCategoryService
}

func NewCustomCategoryHandler(categories *service.CustomCategoryService) *CustomCategoryHandler {
	return &CustomCategoryHandler{categories: categories}
}

func (h *CustomCategoryHandler) Register(api huma.API) {
	tags := []string{"custom-categories"}

	huma.Register(api, huma.Operation{
		OperationID: "list-custom-categories",
		Method:      http.MethodGet,
		Path:        "/custom-categories",
		Summary:     "Your own categories, by name",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID:   "create-custom-category",
		Method:        http.MethodPost,
		Path:          "/custom-categories",
		Summary:       "Create a category under a Plaid category and apply its keyword rules",
		Tags:          tags,
		Security:      cookieAuth,
		DefaultStatus: http.StatusCreated,
	}, h.create)

	huma.Register(api, huma.Operation{
		OperationID: "update-custom-category",
		Method:      http.MethodPut,
		Path:        "/custom-categories/{categoryId}",
		Summary:     "Rename a category, move it to another parent or change its keyword rules",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.update)

	huma.Register(api, huma.Operation{
		OperationID:   "delete-custom-category",
		Method:        http.MethodDelete,
		Path:          "/custom-categories/{categoryId}",
		Summary:       "Delete a category and its budgets; its transactions keep their bank category",
		Tags:          tags,
		Security:      cookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.remove)

	huma.Register(api, huma.Operation{
		OperationID:   "set-transaction-custom-category",
		Method:        http.MethodPut,
		Path:          "/transactions/{transactionId}/custom-category",
		Summary:       "Put a transaction in one of your categories, take it out, or hand it back to keyword rules",
		Tags:          tags,
		Security:      cookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.setTransaction)
}

func (h *CustomCategoryHandler) list(ctx context.Context, _ *struct{}) (*CustomCategoryListOutput, error) {
	categories, err := h.categories.List(ctx, UserFrom(ctx).ID)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &CustomCategoryListOutput{Body: CustomCategoryList{Items: mapItems(categories, newCustomCategory)}}, nil
}

func (h *CustomCategoryHandler) create(ctx context.Context, input *CreateCustomCategoryInput) (*CustomCategoryOutput, error) {
	category, err := h.categories.Create(ctx, UserFrom(ctx).ID, input.Body.input())
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &CustomCategoryOutput{Body: newCustomCategory(category)}, nil
}

func (h *CustomCategoryHandler) update(ctx context.Context, input *UpdateCustomCategoryInput) (*CustomCategoryOutput, error) {
	id, err := parseID(input.CategoryID)
	if err != nil {
		return nil, err
	}

	category, err := h.categories.Update(ctx, UserFrom(ctx).ID, id, input.Body.input())
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &CustomCategoryOutput{Body: newCustomCategory(category)}, nil
}

func (h *CustomCategoryHandler) remove(ctx context.Context, input *CustomCategoryPathInput) (*struct{}, error) {
	id, err := parseID(input.CategoryID)
	if err != nil {
		return nil, err
	}

	if err := h.categories.Delete(ctx, UserFrom(ctx).ID, id); err != nil {
		return nil, problem(ctx, err)
	}

	return nil, nil
}

func (h *CustomCategoryHandler) setTransaction(ctx context.Context, input *SetTransactionCustomCategoryInput) (*struct{}, error) {
	transactionID, err := parseID(input.TransactionID)
	if err != nil {
		return nil, err
	}

	err = h.categories.SetTransaction(ctx, UserFrom(ctx).ID, transactionID, input.Body.CustomCategoryID, input.Body.Automatic)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return nil, nil
}
