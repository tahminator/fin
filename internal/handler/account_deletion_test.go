package handler_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"uuid"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/tahminator/fin/internal/handler"
	"github.com/tahminator/fin/internal/repository"
	"github.com/tahminator/fin/internal/service"
)

type deletableUsers struct {
	repository.UserRepository
	deleted []uuid.UUID
}

func (d *deletableUsers) Delete(_ context.Context, id uuid.UUID) error {
	d.deleted = append(d.deleted, id)

	return nil
}

type stubRevoker struct {
	unrevoked []string
}

func (s stubRevoker) RevokeAll(context.Context, uuid.UUID) ([]string, error) {
	return s.unrevoked, nil
}

func newDeletionAPI(t *testing.T, users *deletableUsers, unrevoked []string) (humatest.TestAPI, uuid.UUID) {
	t.Helper()

	user := newUser()
	deletion := handler.NewAccountDeletionHandler(
		service.NewUserService(users, stubRevoker{unrevoked: unrevoked}),
		handler.CookieConfig{Domain: "fin.example.com", Secure: true},
	)

	return newAPI(t, user, deletion), user.ID
}

func TestDeleteMeRemovesUserAndClearsCookie(t *testing.T) {
	users := &deletableUsers{}
	api, userID := newDeletionAPI(t, users, []string{"Chase"})

	rec := api.Delete("/api/me", map[string]any{"confirmation": service.AccountDeletionPhrase})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	if !slices.Equal(users.deleted, []uuid.UUID{userID}) {
		t.Fatalf("deleted %v, want %v", users.deleted, userID)
	}

	body := decode[map[string][]string](t, rec)
	if !slices.Equal(body["unrevokedInstitutions"], []string{"Chase"}) {
		t.Errorf("unrevokedInstitutions = %v, want [Chase]", body["unrevokedInstitutions"])
	}

	cookie, err := http.ParseSetCookie(rec.Header().Get("Set-Cookie"))
	if err != nil {
		t.Fatalf("parse Set-Cookie %q: %v", rec.Header().Get("Set-Cookie"), err)
	}

	if cookie.Name != handler.SessionCookie || cookie.Value != "" || cookie.MaxAge >= 0 {
		t.Errorf("cookie = %+v, want cleared %s", cookie, handler.SessionCookie)
	}
}

func TestDeleteMeRequiresThePhrase(t *testing.T) {
	users := &deletableUsers{}
	api, _ := newDeletionAPI(t, users, []string{})

	rec := api.Delete("/api/me", map[string]any{"confirmation": "yes"})

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, http.StatusUnprocessableEntity, rec.Body.String())
	}

	if len(users.deleted) != 0 {
		t.Fatalf("deleted %v without confirmation", users.deleted)
	}

	if rec.Header().Get("Set-Cookie") != "" {
		t.Error("session cookie cleared on a refused deletion")
	}
}
