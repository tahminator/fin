package handler_test

import (
	"context"
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/handler"
	"github.com/tahminator/fin/internal/service"
)

type assignment struct {
	transactionID uuid.UUID
	categoryID    *uuid.UUID
	manual        bool
}

type fakeCustomCategories struct {
	categories []domain.CustomCategory
	assigned   []assignment
}

func (f *fakeCustomCategories) find(userID, id uuid.UUID) int {
	return slices.IndexFunc(f.categories, func(category domain.CustomCategory) bool {
		return category.UserID == userID && category.ID == id
	})
}

func (f *fakeCustomCategories) List(_ context.Context, userID uuid.UUID) ([]domain.CustomCategory, error) {
	var mine []domain.CustomCategory

	for _, category := range f.categories {
		if category.UserID == userID {
			mine = append(mine, category)
		}
	}

	return mine, nil
}

func (f *fakeCustomCategories) Get(_ context.Context, userID, id uuid.UUID) (domain.CustomCategory, error) {
	index := f.find(userID, id)
	if index < 0 {
		return domain.CustomCategory{}, domain.ErrNotFound
	}

	return f.categories[index], nil
}

func (f *fakeCustomCategories) Count(ctx context.Context, userID uuid.UUID) (int, error) {
	mine, _ := f.List(ctx, userID)

	return len(mine), nil
}

func (f *fakeCustomCategories) Create(_ context.Context, userID uuid.UUID, input domain.CustomCategoryInput) (domain.CustomCategory, error) {
	category := domain.CustomCategory{ID: uuid.New(), UserID: userID, Name: input.Name, Parent: input.Parent, Keywords: input.Keywords, CreatedAt: time.Now()}
	f.categories = append(f.categories, category)

	return category, nil
}

func (f *fakeCustomCategories) Update(_ context.Context, userID, id uuid.UUID, input domain.CustomCategoryInput) (domain.CustomCategory, error) {
	index := f.find(userID, id)
	if index < 0 {
		return domain.CustomCategory{}, domain.ErrNotFound
	}

	f.categories[index].Name = input.Name
	f.categories[index].Parent = input.Parent
	f.categories[index].Keywords = input.Keywords

	return f.categories[index], nil
}

func (f *fakeCustomCategories) Delete(_ context.Context, userID, id uuid.UUID) error {
	index := f.find(userID, id)
	if index < 0 {
		return domain.ErrNotFound
	}

	f.categories = slices.Delete(f.categories, index, index+1)

	return nil
}

func (f *fakeCustomCategories) SetTransaction(_ context.Context, userID, transactionID uuid.UUID, id *uuid.UUID, manual bool) error {
	if id != nil && f.find(userID, *id) < 0 {
		return domain.ErrNotFound
	}

	f.assigned = append(f.assigned, assignment{transactionID: transactionID, categoryID: id, manual: manual})

	return nil
}

type noBudgets struct{}

func (noBudgets) Check(context.Context, uuid.UUID) error { return nil }

func newCustomCategoryHandler(categories *fakeCustomCategories) *handler.CustomCategoryHandler {
	return handler.NewCustomCategoryHandler(service.NewCustomCategoryService(categories, noBudgets{}))
}

func TestCreateCustomCategoryNormalizes(t *testing.T) {
	categories := &fakeCustomCategories{}
	api := newAPI(t, newUser(), newCustomCategoryHandler(categories))

	rec := api.Post("/api/custom-categories", map[string]any{
		"name":     "  Coffee   shops ",
		"parent":   "FOOD_AND_DRINK",
		"keywords": []string{" Starbucks", "", "starbucks", "Blue  Bottle"},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d; body %s", rec.Code, rec.Body.String())
	}

	got := decode[handler.CustomCategory](t, rec)

	if got.Name != "Coffee shops" || !reflect.DeepEqual(got.Keywords, []string{"Starbucks", "Blue Bottle"}) {
		t.Errorf("created %+v, want trimmed name and deduplicated keywords", got)
	}
}

func TestCreateCustomCategoryRejectsBadInput(t *testing.T) {
	tests := []struct {
		name string
		body map[string]any
	}{
		{name: "blank name", body: map[string]any{"name": "   ", "parent": "TRAVEL", "keywords": []string{}}},
		{name: "unknown parent", body: map[string]any{"name": "Kids", "parent": "INCOME", "keywords": []string{}}},
		{name: "long keyword", body: map[string]any{"name": "Kids", "parent": "TRAVEL", "keywords": []string{"0123456789012345678901234567890123456789x"}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := newAPI(t, newUser(), newCustomCategoryHandler(&fakeCustomCategories{}))

			if rec := api.Post("/api/custom-categories", tt.body); rec.Code != http.StatusUnprocessableEntity {
				t.Errorf("status = %d, want 422; body %s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestCustomCategoriesBelongToTheirOwner(t *testing.T) {
	owner := newUser()
	coffee := domain.CustomCategory{ID: uuid.New(), UserID: owner.ID, Name: "Coffee", Parent: domain.SpendingCategoryFoodAndDrink}
	categories := &fakeCustomCategories{categories: []domain.CustomCategory{coffee}}
	path := "/api/custom-categories/" + coffee.ID.String()
	body := map[string]any{"name": "Cafes", "parent": "FOOD_AND_DRINK", "keywords": []string{}}

	stranger := newAPI(t, newUser(), newCustomCategoryHandler(categories))

	if rec := stranger.Get("/api/custom-categories"); len(decode[handler.CustomCategoryList](t, rec).Items) != 0 {
		t.Errorf("stranger listed %s", rec.Body.String())
	}

	if rec := stranger.Put(path, body); rec.Code != http.StatusNotFound {
		t.Errorf("stranger update status = %d, want 404", rec.Code)
	}

	if rec := stranger.Delete(path); rec.Code != http.StatusNotFound {
		t.Errorf("stranger delete status = %d, want 404", rec.Code)
	}

	if rec := stranger.Put("/api/transactions/"+uuid.New().String()+"/custom-category", map[string]any{"customCategoryId": coffee.ID}); rec.Code != http.StatusNotFound {
		t.Errorf("stranger assign status = %d, want 404", rec.Code)
	}

	if rec := newAPI(t, owner, newCustomCategoryHandler(categories)).Put(path, body); rec.Code != http.StatusOK {
		t.Errorf("owner update status = %d; body %s", rec.Code, rec.Body.String())
	}
}

func TestSetTransactionCustomCategory(t *testing.T) {
	owner := newUser()
	coffee := domain.CustomCategory{ID: uuid.New(), UserID: owner.ID, Name: "Coffee", Parent: domain.SpendingCategoryFoodAndDrink}
	transactionID := uuid.New()

	tests := []struct {
		name   string
		body   map[string]any
		status int
		want   *assignment
	}{
		{name: "pick a category", body: map[string]any{"customCategoryId": coffee.ID}, status: http.StatusNoContent, want: &assignment{transactionID, &coffee.ID, true}},
		{name: "take it out", body: map[string]any{"customCategoryId": nil}, status: http.StatusNoContent, want: &assignment{transactionID, nil, true}},
		{name: "back to rules", body: map[string]any{"automatic": true}, status: http.StatusNoContent, want: &assignment{transactionID, nil, false}},
		{name: "both", body: map[string]any{"customCategoryId": coffee.ID, "automatic": true}, status: http.StatusUnprocessableEntity},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			categories := &fakeCustomCategories{categories: []domain.CustomCategory{coffee}}

			rec := newAPI(t, owner, newCustomCategoryHandler(categories)).Put("/api/transactions/"+transactionID.String()+"/custom-category", tt.body)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tt.status, rec.Body.String())
			}

			if tt.want != nil && (len(categories.assigned) != 1 || !reflect.DeepEqual(categories.assigned[0], *tt.want)) {
				t.Errorf("assigned = %+v, want %+v", categories.assigned, *tt.want)
			}
		})
	}
}
