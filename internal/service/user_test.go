package service

import (
	"context"
	"errors"
	"slices"
	"testing"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
)

type allowList struct {
	repository.UserRepository
	users   map[uuid.UUID]domain.User
	admins  int
	updated []updateCall
	deleted []uuid.UUID
}

type updateCall struct {
	id      uuid.UUID
	email   string
	isAdmin bool
	linked  int
}

func (a *allowList) CountAdmins(context.Context) (int, error) {
	return a.admins, nil
}

type fakeRevoker struct {
	revoked   []uuid.UUID
	unrevoked []string
	err       error
}

func (f *fakeRevoker) RevokeAll(_ context.Context, userID uuid.UUID) ([]string, error) {
	if f.err != nil {
		return nil, f.err
	}

	f.revoked = append(f.revoked, userID)

	return f.unrevoked, nil
}

func (a *allowList) FindByID(_ context.Context, id uuid.UUID) (domain.User, error) {
	user, ok := a.users[id]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}

	return user, nil
}

func (a *allowList) Update(_ context.Context, id uuid.UUID, input domain.UserUpdate) (domain.UserOverview, error) {
	linked := -1
	if input.ConnectionsLinked != nil {
		linked = *input.ConnectionsLinked
	}

	a.updated = append(a.updated, updateCall{id: id, email: input.Email, isAdmin: input.IsAdmin, linked: linked})

	return domain.UserOverview{User: domain.User{ID: id, Email: input.Email, IsAdmin: input.IsAdmin}}, nil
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
		name       string
		id         uuid.UUID
		email      string
		isAdmin    bool
		linked     *int
		wantEmail  string
		wantLinked int
		wantErr    error
	}{
		{name: "invited user's typo can be fixed", id: invited.ID, email: " grace@example.com ", wantEmail: "grace@example.com", wantLinked: -1},
		{name: "signed-in user can be promoted", id: signedIn.ID, email: "ada@example.com", isAdmin: true, wantEmail: "ada@example.com", wantLinked: -1},
		{name: "signed-in user's email may change case only", id: signedIn.ID, email: "Ada@Example.com", wantEmail: "Ada@Example.com", wantLinked: -1},
		{name: "linked connection count can be corrected", id: signedIn.ID, email: "ada@example.com", linked: new(3), wantEmail: "ada@example.com", wantLinked: 3},
		{name: "signed-in user's email cannot change", id: signedIn.ID, email: "eve@example.com", wantErr: domain.ErrConflict},
		{name: "admin cannot remove their own admin access", id: admin.ID, email: admin.Email, wantErr: domain.ErrConflict},
		{name: "admin can rename themselves while staying admin", id: admin.ID, email: "ADMIN@example.com", isAdmin: true, wantEmail: "ADMIN@example.com", wantLinked: -1},
		{name: "unknown user is not found", id: uuid.New(), email: "x@example.com", wantErr: domain.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := &allowList{users: map[uuid.UUID]domain.User{admin.ID: admin, signedIn.ID: signedIn, invited.ID: invited}}

			_, err := NewUserService(users, &fakeRevoker{}).Update(t.Context(), admin, tt.id, domain.UserUpdate{Email: tt.email, IsAdmin: tt.isAdmin, ConnectionsLinked: tt.linked})

			if !errors.Is(err, tt.wantErr) || (tt.wantErr == nil && err != nil) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				if len(users.updated) != 0 {
					t.Fatalf("updated %+v after error", users.updated)
				}

				return
			}

			want := updateCall{id: tt.id, email: tt.wantEmail, isAdmin: tt.isAdmin, linked: tt.wantLinked}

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

			revoker := &fakeRevoker{}

			err := NewUserService(users, revoker).Delete(t.Context(), admin, tt.id)

			if !errors.Is(err, tt.wantErr) || (tt.wantErr == nil && err != nil) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			wantDeleted := 0
			if tt.wantErr == nil {
				wantDeleted = 1
			}

			if len(users.deleted) != wantDeleted || len(revoker.revoked) != wantDeleted {
				t.Fatalf("deleted %v and revoked %v, want %d", users.deleted, revoker.revoked, wantDeleted)
			}
		})
	}
}

func TestDeleteAccount(t *testing.T) {
	admin := domain.User{ID: uuid.New(), Email: "admin@example.com", IsAdmin: true}
	member := domain.User{ID: uuid.New(), Email: "ada@example.com"}
	revokeFailed := errors.New("plaid down")

	tests := []struct {
		name          string
		user          domain.User
		confirmation  string
		admins        int
		revokeErr     error
		unrevoked     []string
		wantErr       error
		wantUnrevoked []string
	}{
		{name: "member deletes their account", user: member, confirmation: AccountDeletionPhrase, admins: 1, unrevoked: []string{}, wantUnrevoked: []string{}},
		{name: "surrounding whitespace is ignored", user: member, confirmation: "  I want to delete my account ", admins: 1, unrevoked: []string{}, wantUnrevoked: []string{}},
		{name: "banks still linked at Plaid are reported", user: member, confirmation: AccountDeletionPhrase, admins: 1, unrevoked: []string{"Chase"}, wantUnrevoked: []string{"Chase"}},
		{name: "wrong phrase is refused", user: member, confirmation: "delete", admins: 1, wantErr: domain.ErrNotConfirmed},
		{name: "phrase is case sensitive", user: member, confirmation: "i want to delete my account", admins: 1, wantErr: domain.ErrNotConfirmed},
		{name: "only admin cannot delete themselves", user: admin, confirmation: AccountDeletionPhrase, admins: 1, wantErr: domain.ErrConflict},
		{name: "admin can delete when another admin remains", user: admin, confirmation: AccountDeletionPhrase, admins: 2, unrevoked: []string{}, wantUnrevoked: []string{}},
		{name: "revocation listing failure keeps the account", user: member, confirmation: AccountDeletionPhrase, admins: 1, revokeErr: revokeFailed, wantErr: revokeFailed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := &allowList{users: map[uuid.UUID]domain.User{admin.ID: admin, member.ID: member}, admins: tt.admins}
			revoker := &fakeRevoker{unrevoked: tt.unrevoked, err: tt.revokeErr}

			unrevoked, err := NewUserService(users, revoker).DeleteAccount(t.Context(), tt.user, tt.confirmation)

			if !errors.Is(err, tt.wantErr) || (tt.wantErr == nil && err != nil) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				if len(users.deleted) != 0 {
					t.Fatalf("deleted %v after error", users.deleted)
				}

				return
			}

			if len(users.deleted) != 1 || users.deleted[0] != tt.user.ID {
				t.Fatalf("deleted %v, want %v", users.deleted, tt.user.ID)
			}

			if !slices.Equal(unrevoked, tt.wantUnrevoked) {
				t.Fatalf("unrevoked = %v, want %v", unrevoked, tt.wantUnrevoked)
			}
		})
	}
}
