package service

import (
	"context"
	"fmt"
	"slices"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
)

const unknownInstitution = "Unknown institution"

type NotificationService struct {
	connections repository.ConnectionRepository
	budgets     repository.BudgetRepository
	alerts      repository.BudgetAlertRepository
}

func NewNotificationService(
	connections repository.ConnectionRepository,
	budgets repository.BudgetRepository,
	alerts repository.BudgetAlertRepository,
) *NotificationService {
	return &NotificationService{connections: connections, budgets: budgets, alerts: alerts}
}

func (s *NotificationService) List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]domain.Notification, int, error) {
	connections, _, err := s.connections.ListByUserAndStatus(ctx, userID, domain.ConnectionStatusNeedsReauth, syncAllLimit, 0)
	if err != nil {
		return nil, 0, fmt.Errorf("list connections needing reauth: %w", err)
	}

	budgets, err := s.overBudgetNotifications(ctx, userID)
	if err != nil {
		return nil, 0, err
	}

	notifications := make([]domain.Notification, 0, len(connections)+len(budgets))

	for _, connection := range connections {
		notifications = append(notifications, reauthNotification(connection))
	}

	notifications = append(notifications, budgets...)

	slices.SortStableFunc(notifications, func(a, b domain.Notification) int {
		return b.Since.Compare(a.Since)
	})

	return pageOf(notifications, limit, offset), len(notifications), nil
}

func (s *NotificationService) overBudgetNotifications(ctx context.Context, userID uuid.UUID) ([]domain.Notification, error) {
	alerts, err := s.alerts.ListCurrent(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list budget alerts: %w", err)
	}

	if len(alerts) == 0 {
		return nil, nil
	}

	statuses, err := s.budgets.ListWithSpending(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list budgets: %w", err)
	}

	notifications := make([]domain.Notification, 0, len(alerts))

	for _, alert := range alerts {
		index := slices.IndexFunc(statuses, func(status domain.BudgetStatus) bool {
			return status.ID == alert.BudgetID && status.PeriodStart.Equal(alert.PeriodStart)
		})
		if index < 0 || !statuses[index].Over {
			continue
		}

		notifications = append(notifications, domain.Notification{
			Kind:   domain.NotificationKindBudgetExceeded,
			Since:  alert.CreatedAt,
			Budget: &statuses[index],
		})
	}

	return notifications, nil
}

func reauthNotification(connection domain.Connection) domain.Notification {
	institutionName := unknownInstitution

	if connection.InstitutionName != nil {
		institutionName = *connection.InstitutionName
	}

	return domain.Notification{
		Kind:  domain.NotificationKindReauthRequired,
		Since: connection.StatusChangedAt,
		Reauth: &domain.ReauthNotification{
			ConnectionID:    connection.ID,
			InstitutionName: institutionName,
		},
	}
}
