package service

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
)

type allowList struct {
	repository.UserRepository
	users   map[uuid.UUID]domain.User
	updated []domain.User
	deleted []uuid.UUID
}

func (a *allowList) FindByID(_ context.Context, id uuid.UUID) (domain.User, error) {
	user, ok := a.users[id]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}

	return user, nil
}

func (a *allowList) Update(_ context.Context, id uuid.UUID, email string, isAdmin bool) (domain.UserOverview, error) {
	user := domain.User{ID: id, Email: email, IsAdmin: isAdmin}
	a.updated = append(a.updated, user)

	return domain.UserOverview{User: user}, nil
}

func (a *allowList) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := a.users[id]; !ok {
		return domain.ErrNotFound
	}

	a.deleted = append(a.deleted, id)

	return nil
}

func TestUpdateAllowedUser(t *testing.T) {
	admin := domain.User{ID: uuid.New(), Email: "admin@example.com", GoogleSub: new("admin-sub"), IsAdmin: true}
	signedIn := domain.User{ID: uuid.New(), Email: "ada@example.com", GoogleSub: new("ada-sub")}
	invited := domain.User{ID: uuid.New(), Email: "grace@exmaple.com"}

	tests := []struct {
		name      string
		id        uuid.UUID
		email     string
		isAdmin   bool
		wantEmail string
		wantErr   error
	}{
		{name: "invited user's typo can be fixed", id: invited.ID, email: " grace@example.com ", wantEmail: "grace@example.com"},
		{name: "signed-in user can be promoted", id: signedIn.ID, email: "ada@example.com", isAdmin: true, wantEmail: "ada@example.com"},
		{name: "signed-in user's email may change case only", id: signedIn.ID, email: "Ada@Example.com", wantEmail: "Ada@Example.com"},
		{name: "signed-in user's email cannot change", id: signedIn.ID, email: "eve@example.com", wantErr: domain.ErrConflict},
		{name: "admin cannot remove their own admin access", id: admin.ID, email: admin.Email, wantErr: domain.ErrConflict},
		{name: "admin can rename themselves while staying admin", id: admin.ID, email: "ADMIN@example.com", isAdmin: true, wantEmail: "ADMIN@example.com"},
		{name: "unknown user is not found", id: uuid.New(), email: "x@example.com", wantErr: domain.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := &allowList{users: map[uuid.UUID]domain.User{admin.ID: admin, signedIn.ID: signedIn, invited.ID: invited}}

			_, err := NewUserService(users).Update(t.Context(), admin, tt.id, tt.email, tt.isAdmin)

			if !errors.Is(err, tt.wantErr) || (tt.wantErr == nil && err != nil) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				if len(users.updated) != 0 {
					t.Fatalf("updated %+v after error", users.updated)
				}

				return
			}

			want := domain.User{ID: tt.id, Email: tt.wantEmail, IsAdmin: tt.isAdmin}

			if len(users.updated) != 1 || users.updated[0] != want {
				t.Fatalf("updated %+v, want %+v", users.updated, want)
			}
		})
	}
}

func TestDeleteAllowedUser(t *testing.T) {
	admin := domain.User{ID: uuid.New(), Email: "admin@example.com", IsAdmin: true}
	other := domain.User{ID: uuid.New(), Email: "ada@example.com"}

	tests := []struct {
		name    string
		id      uuid.UUID
		wantErr error
	}{
		{name: "other user is removed", id: other.ID},
		{name: "admin cannot remove themselves", id: admin.ID, wantErr: domain.ErrConflict},
		{name: "unknown user is not found", id: uuid.New(), wantErr: domain.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := &allowList{users: map[uuid.UUID]domain.User{admin.ID: admin, other.ID: other}}

			err := NewUserService(users).Delete(t.Context(), admin, tt.id)

			if !errors.Is(err, tt.wantErr) || (tt.wantErr == nil && err != nil) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			wantDeleted := 0
			if tt.wantErr == nil {
				wantDeleted = 1
			}

			if len(users.deleted) != wantDeleted {
				t.Fatalf("deleted %v, want %d", users.deleted, wantDeleted)
			}
		})
	}
}
