package service

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"unicode/utf8"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
)

const (
	maxCustomCategories  = 50
	maxCategoryNameRunes = 40
	maxCategoryKeywords  = 20
	maxKeywordRunes      = 40
)

type CustomCategoryService struct {
	categories repository.CustomCategoryRepository
	budgets    budgetChecker
}

func NewCustomCategoryService(categories repository.CustomCategoryRepository, budgets budgetChecker) *CustomCategoryService {
	return &CustomCategoryService{categories: categories, budgets: budgets}
}

func (s *CustomCategoryService) List(ctx context.Context, userID uuid.UUID) ([]domain.CustomCategory, error) {
	categories, err := s.categories.List(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list custom categories: %w", err)
	}

	return categories, nil
}

func (s *CustomCategoryService) Create(ctx context.Context, userID uuid.UUID, input domain.CustomCategoryInput) (domain.CustomCategory, error) {
	input, err := normalizeCustomCategory(input)
	if err != nil {
		return domain.CustomCategory{}, err
	}

	count, err := s.categories.Count(ctx, userID)
	if err != nil {
		return domain.CustomCategory{}, fmt.Errorf("count custom categories: %w", err)
	}

	if count >= maxCustomCategories {
		return domain.CustomCategory{}, fmt.Errorf("%w: you can have at most %d categories", domain.ErrConflict, maxCustomCategories)
	}

	category, err := s.categories.Create(ctx, userID, input)
	if err != nil {
		return domain.CustomCategory{}, err
	}

	s.check(ctx, userID)

	return category, nil
}

func (s *CustomCategoryService) Update(ctx context.Context, userID, id uuid.UUID, input domain.CustomCategoryInput) (domain.CustomCategory, error) {
	input, err := normalizeCustomCategory(input)
	if err != nil {
		return domain.CustomCategory{}, err
	}

	category, err := s.categories.Update(ctx, userID, id, input)
	if err != nil {
		return domain.CustomCategory{}, err
	}

	s.check(ctx, userID)

	return category, nil
}

func (s *CustomCategoryService) Delete(ctx context.Context, userID, id uuid.UUID) error {
	if err := s.categories.Delete(ctx, userID, id); err != nil {
		return err
	}

	s.check(ctx, userID)

	return nil
}

func (s *CustomCategoryService) SetTransaction(ctx context.Context, userID, transactionID uuid.UUID, id *uuid.UUID, automatic bool) error {
	if automatic && id != nil {
		return fmt.Errorf("%w: choose a category or automatic, not both", domain.ErrInvalidCustomCategory)
	}

	if err := s.categories.SetTransaction(ctx, userID, transactionID, id, !automatic); err != nil {
		return err
	}

	s.check(ctx, userID)

	return nil
}

func (s *CustomCategoryService) Get(ctx context.Context, userID, id uuid.UUID) (domain.CustomCategory, error) {
	return s.categories.Get(ctx, userID, id)
}

func (s *CustomCategoryService) check(ctx context.Context, userID uuid.UUID) {
	if err := s.budgets.Check(ctx, userID); err != nil {
		slog.WarnContext(ctx, "check budgets", "user_id", userID, "err", err)
	}
}

func normalizeCustomCategory(input domain.CustomCategoryInput) (domain.CustomCategoryInput, error) {
	name := strings.Join(strings.Fields(input.Name), " ")

	if name == "" || utf8.RuneCountInString(name) > maxCategoryNameRunes {
		return input, fmt.Errorf("%w: name must be 1 to %d characters", domain.ErrInvalidCustomCategory, maxCategoryNameRunes)
	}

	if !input.Parent.Valid() {
		return input, fmt.Errorf("%w: unknown parent category %q", domain.ErrInvalidCustomCategory, input.Parent)
	}

	keywords := make([]string, 0, len(input.Keywords))

	for _, keyword := range input.Keywords {
		keyword = strings.Join(strings.Fields(keyword), " ")

		if keyword == "" || slices.ContainsFunc(keywords, func(existing string) bool { return strings.EqualFold(existing, keyword) }) {
			continue
		}

		if utf8.RuneCountInString(keyword) > maxKeywordRunes {
			return input, fmt.Errorf("%w: each keyword must be at most %d characters", domain.ErrInvalidCustomCategory, maxKeywordRunes)
		}

		keywords = append(keywords, keyword)
	}

	if len(keywords) > maxCategoryKeywords {
		return input, fmt.Errorf("%w: at most %d keywords", domain.ErrInvalidCustomCategory, maxCategoryKeywords)
	}

	return domain.CustomCategoryInput{Name: name, Parent: input.Parent, Keywords: keywords}, nil
}
