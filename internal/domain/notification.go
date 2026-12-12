package domain

import (
	"time"
	"uuid"
)

type NotificationKind string

const (
	NotificationKindReauthRequired NotificationKind = "reauth_required"
	NotificationKindBudgetExceeded NotificationKind = "budget_exceeded"
)

type Notification struct {
	Kind   NotificationKind
	Since  time.Time
	Reauth *ReauthNotification
	Budget *BudgetStatus
}

type ReauthNotification struct {
	ConnectionID    uuid.UUID
	InstitutionName string
}
