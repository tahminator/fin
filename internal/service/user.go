package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
)

const AccountDeletionPhrase = "I want to delete my account"

type connectionRevoker interface {
	RevokeAll(ctx context.Context, userID uuid.UUID) ([]string, error)
}

type UserService struct {
	users       repository.UserRepository
	connections connectionRevoker
}

func NewUserService(users repository.UserRepository, connections connectionRevoker) *UserService {
	return &UserService{users: users, connections: connections}
}

func (s *UserService) Create(ctx context.Context, email string, isAdmin bool) (domain.UserOverview, error) {
	return s.users.Create(ctx, strings.TrimSpace(email), isAdmin)
}

func (s *UserService) Update(ctx context.Context, actor domain.User, id uuid.UUID, input domain.UserUpdate) (domain.UserOverview, error) {
	input.Email = strings.TrimSpace(input.Email)

	if actor.ID == id && !input.IsAdmin {
		return domain.UserOverview{}, fmt.Errorf("%w: you cannot remove your own admin access", domain.ErrConflict)
	}

	current, err := s.users.FindByID(ctx, id)
	if err != nil {
		return domain.UserOverview{}, err
	}

	if current.GoogleSub != nil && !strings.EqualFold(current.Email, input.Email) {
		return domain.UserOverview{}, fmt.Errorf("%w: %s has already signed in, so their email cannot change; remove them and add the new email instead", domain.ErrConflict, current.Email)
	}

	return s.users.Update(ctx, id, input)
}

func (s *UserService) Delete(ctx context.Context, actor domain.User, id uuid.UUID) error {
	if actor.ID == id {
		return fmt.Errorf("%w: you cannot remove yourself", domain.ErrConflict)
	}

	if _, err := s.users.FindByID(ctx, id); err != nil {
		return err
	}

	unrevoked, err := s.purge(ctx, id)
	if err != nil {
		return err
	}

	if len(unrevoked) > 0 {
		slog.WarnContext(ctx, "removed user with banks still linked at Plaid", "user_id", id, "institutions", unrevoked)
	}

	return nil
}

func (s *UserService) DeleteAccount(ctx context.Context, user domain.User, confirmation string) ([]string, error) {
	if strings.TrimSpace(confirmation) != AccountDeletionPhrase {
		return nil, fmt.Errorf("%w: type %q to delete your account", domain.ErrNotConfirmed, AccountDeletionPhrase)
	}

	if user.IsAdmin {
		admins, err := s.users.CountAdmins(ctx)
		if err != nil {
			return nil, fmt.Errorf("count admins: %w", err)
		}

		if admins <= 1 {
			return nil, fmt.Errorf("%w: you are the only admin, so make someone else an admin before deleting your account", domain.ErrConflict)
		}
	}

	return s.purge(ctx, user.ID)
}

func (s *UserService) purge(ctx context.Context, id uuid.UUID) ([]string, error) {
	unrevoked, err := s.connections.RevokeAll(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("revoke connections: %w", err)
	}

	if err := s.users.Delete(ctx, id); err != nil {
		return nil, err
	}

	return unrevoked, nil
}

func (s *UserService) AcceptTerms(ctx context.Context, actor domain.User) (domain.User, error) {
	return s.users.AcceptTerms(ctx, actor.ID)
}
