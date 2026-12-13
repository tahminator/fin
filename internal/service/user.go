package service

import (
	"context"
	"fmt"
	"strings"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
)

type UserService struct {
	users repository.UserRepository
}

func NewUserService(users repository.UserRepository) *UserService {
	return &UserService{users: users}
}

func (s *UserService) Create(ctx context.Context, email string, isAdmin bool) (domain.UserOverview, error) {
	return s.users.Create(ctx, strings.TrimSpace(email), isAdmin)
}

func (s *UserService) Update(ctx context.Context, actor domain.User, id uuid.UUID, email string, isAdmin bool) (domain.UserOverview, error) {
	email = strings.TrimSpace(email)

	if actor.ID == id && !isAdmin {
		return domain.UserOverview{}, fmt.Errorf("%w: you cannot remove your own admin access", domain.ErrConflict)
	}

	current, err := s.users.FindByID(ctx, id)
	if err != nil {
		return domain.UserOverview{}, err
	}

	if current.GoogleSub != nil && !strings.EqualFold(current.Email, email) {
		return domain.UserOverview{}, fmt.Errorf("%w: %s has already signed in, so their email cannot change; remove them and add the new email instead", domain.ErrConflict, current.Email)
	}

	return s.users.Update(ctx, id, email, isAdmin)
}

func (s *UserService) Delete(ctx context.Context, actor domain.User, id uuid.UUID) error {
	if actor.ID == id {
		return fmt.Errorf("%w: you cannot remove yourself", domain.ErrConflict)
	}

	return s.users.Delete(ctx, id)
}

func (s *UserService) AcceptTerms(ctx context.Context, actor domain.User) (domain.User, error) {
	return s.users.AcceptTerms(ctx, actor.ID)
}
