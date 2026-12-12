package service

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
)

type notificationFixture struct {
	userID      uuid.UUID
	connections *fakeConnections
	budgets     *fakeBudgets
	alerts      *fakeBudgetAlerts
}

func newNotificationFixture(t *testing.T, connections []domain.Connection, statuses []domain.BudgetStatus, alerts []domain.BudgetAlert) *notificationFixture {
	t.Helper()

	f := &notificationFixture{userID: uuid.New()}

	f.connections = &fakeConnections{
		listByUserAndStatus: func(_ context.Context, userID uuid.UUID, status domain.ConnectionStatus, limit, offset int) ([]domain.Connection, int, error) {
			if userID != f.userID || status != domain.ConnectionStatusNeedsReauth || limit != syncAllLimit || offset != 0 {
				t.Errorf("ListByUserAndStatus(%v, %q, %d, %d), want (%v, %q, %d, 0)", userID, status, limit, offset, f.userID, domain.ConnectionStatusNeedsReauth, syncAllLimit)
			}

			return connections, len(connections), nil
		},
	}

	f.budgets = &fakeBudgets{
		listWithSpending: func(_ context.Context, userID uuid.UUID) ([]domain.BudgetStatus, error) {
			if userID != f.userID {
				t.Errorf("ListWithSpending user = %v, want %v", userID, f.userID)
			}

			return statuses, nil
		},
	}

	f.alerts = &fakeBudgetAlerts{
		listCurrent: func(_ context.Context, userID uuid.UUID) ([]domain.BudgetAlert, error) {
			if userID != f.userID {
				t.Errorf("ListCurrent user = %v, want %v", userID, f.userID)
			}

			return alerts, nil
		},
	}

	return f
}

func (f *notificationFixture) list(t *testing.T, limit, offset int) ([]domain.Notification, int, error) {
	t.Helper()

	return NewNotificationService(f.connections, f.budgets, f.alerts).List(t.Context(), f.userID, limit, offset)
}

func reauthConnection(name *string, since time.Time) domain.Connection {
	return domain.Connection{
		ID:              uuid.New(),
		InstitutionName: name,
		Status:          domain.ConnectionStatusNeedsReauth,
		StatusChangedAt: since,
	}
}

func alertFor(status domain.BudgetStatus, since time.Time) domain.BudgetAlert {
	return domain.BudgetAlert{BudgetID: status.ID, PeriodStart: status.PeriodStart, CreatedAt: since}
}

func TestNotificationListMergesNewestFirstAndPagesAcrossKinds(t *testing.T) {
	newestBank := reauthConnection(new("First Bank"), fixedNow.Add(-time.Hour))
	unnamedBank := reauthConnection(nil, fixedNow.Add(-5*time.Hour))

	food := budgetStatus(new(domain.SpendingCategoryFoodAndDrink), true)
	overall := budgetStatus(nil, true)
	recovered := budgetStatus(new(domain.SpendingCategoryTravel), false)
	deleted := budgetStatus(new(domain.SpendingCategoryMedical), true)

	alerts := []domain.BudgetAlert{
		alertFor(food, fixedNow.Add(-2*time.Hour)),
		alertFor(recovered, fixedNow.Add(-3*time.Hour)),
		alertFor(overall, fixedNow.Add(-4*time.Hour)),
		alertFor(deleted, fixedNow.Add(-6*time.Hour)),
	}

	f := newNotificationFixture(
		t,
		[]domain.Connection{newestBank, unnamedBank},
		[]domain.BudgetStatus{overall, food, recovered},
		alerts,
	)

	all := []domain.Notification{
		{
			Kind:   domain.NotificationKindReauthRequired,
			Since:  newestBank.StatusChangedAt,
			Reauth: &domain.ReauthNotification{ConnectionID: newestBank.ID, InstitutionName: "First Bank"},
		},
		{Kind: domain.NotificationKindBudgetExceeded, Since: alerts[0].CreatedAt, Budget: &food},
		{Kind: domain.NotificationKindBudgetExceeded, Since: alerts[2].CreatedAt, Budget: &overall},
		{
			Kind:   domain.NotificationKindReauthRequired,
			Since:  unnamedBank.StatusChangedAt,
			Reauth: &domain.ReauthNotification{ConnectionID: unnamedBank.ID, InstitutionName: "Unknown institution"},
		},
	}

	tests := []struct {
		name   string
		limit  int
		offset int
		want   []domain.Notification
	}{
		{name: "everything", limit: 25, offset: 0, want: all},
		{name: "first page", limit: 2, offset: 0, want: all[:2]},
		{name: "second page", limit: 2, offset: 2, want: all[2:]},
		{name: "middle", limit: 2, offset: 1, want: all[1:3]},
		{name: "past the end", limit: 2, offset: 4, want: []domain.Notification{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notifications, total, err := f.list(t, tt.limit, tt.offset)
			if err != nil {
				t.Fatalf("List: %v", err)
			}

			if total != len(all) {
				t.Errorf("total = %d, want %d", total, len(all))
			}

			if !reflect.DeepEqual(notifications, tt.want) {
				t.Errorf("notifications = %+v, want %+v", notifications, tt.want)
			}
		})
	}
}

func TestNotificationListWithoutNotificationsReturnsEmptySlice(t *testing.T) {
	notifications, total, err := newNotificationFixture(t, nil, nil, nil).list(t, 20, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if notifications == nil || len(notifications) != 0 || total != 0 {
		t.Errorf("List = (%v, %d), want non-nil empty slice and 0", notifications, total)
	}
}

func TestNotificationListPropagatesRepositoryErrors(t *testing.T) {
	errDatabase := errors.New("database unavailable")
	status := budgetStatus(nil, true)

	tests := []struct {
		name string
		fail func(f *notificationFixture)
	}{
		{
			name: "connections",
			fail: func(f *notificationFixture) {
				f.connections.listByUserAndStatus = func(context.Context, uuid.UUID, domain.ConnectionStatus, int, int) ([]domain.Connection, int, error) {
					return nil, 0, errDatabase
				}
			},
		},
		{
			name: "budget alerts",
			fail: func(f *notificationFixture) {
				f.alerts.listCurrent = func(context.Context, uuid.UUID) ([]domain.BudgetAlert, error) {
					return nil, errDatabase
				}
			},
		},
		{
			name: "budgets",
			fail: func(f *notificationFixture) {
				f.budgets.listWithSpending = func(context.Context, uuid.UUID) ([]domain.BudgetStatus, error) {
					return nil, errDatabase
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newNotificationFixture(t, nil, []domain.BudgetStatus{status}, []domain.BudgetAlert{alertFor(status, fixedNow)})
			tt.fail(f)

			notifications, _, err := f.list(t, 20, 0)
			if !errors.Is(err, errDatabase) {
				t.Fatalf("List error = %v, want %v", err, errDatabase)
			}

			if notifications != nil {
				t.Errorf("notifications = %v, want nil", notifications)
			}
		})
	}
}
