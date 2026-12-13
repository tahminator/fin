package repository

import (
	"context"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
)

type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (domain.User, error)
	FindByID(ctx context.Context, id uuid.UUID) (domain.User, error)
	Upsert(ctx context.Context, email string) (domain.User, error)
	SetGoogleSub(ctx context.Context, id uuid.UUID, googleSub string, name *string) error
	Count(ctx context.Context) (int, error)
	CountAdmins(ctx context.Context) (int, error)
	List(ctx context.Context, limit, offset int) ([]domain.UserOverview, int, error)
	Create(ctx context.Context, email string, isAdmin bool) (domain.UserOverview, error)
	Update(ctx context.Context, id uuid.UUID, email string, isAdmin bool) (domain.UserOverview, error)
	Delete(ctx context.Context, id uuid.UUID) error
	AcceptTerms(ctx context.Context, id uuid.UUID) (domain.User, error)
}
