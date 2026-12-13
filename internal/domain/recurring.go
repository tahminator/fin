package domain

import (
	"time"
	"uuid"
)

type RecurringOrigin string

const (
	RecurringOriginProvider RecurringOrigin = "provider"
	RecurringOriginUser     RecurringOrigin = "user"
)

func (o RecurringOrigin) Valid() bool {
	switch o {
	case RecurringOriginProvider, RecurringOriginUser:
		return true
	}

	return false
}

type RecurringDirection string

const (
	RecurringDirectionOutflow RecurringDirection = "outflow"
	RecurringDirectionInflow  RecurringDirection = "inflow"
)

func (d RecurringDirection) Valid() bool {
	switch d {
	case RecurringDirectionOutflow, RecurringDirectionInflow:
		return true
	}

	return false
}

type RecurringFrequency string

const (
	RecurringFrequencyWeekly      RecurringFrequency = "WEEKLY"
	RecurringFrequencyBiweekly    RecurringFrequency = "BIWEEKLY"
	RecurringFrequencySemiMonthly RecurringFrequency = "SEMI_MONTHLY"
	RecurringFrequencyMonthly     RecurringFrequency = "MONTHLY"
	RecurringFrequencyAnnually    RecurringFrequency = "ANNUALLY"
	RecurringFrequencyUnknown     RecurringFrequency = "UNKNOWN"
)

func (f RecurringFrequency) Valid() bool {
	switch f {
	case RecurringFrequencyWeekly, RecurringFrequencyBiweekly, RecurringFrequencySemiMonthly,
		RecurringFrequencyMonthly, RecurringFrequencyAnnually, RecurringFrequencyUnknown:
		return true
	}

	return false
}

type RecurringStatus string

const (
	RecurringStatusMature         RecurringStatus = "MATURE"
	RecurringStatusEarlyDetection RecurringStatus = "EARLY_DETECTION"
	RecurringStatusTombstoned     RecurringStatus = "TOMBSTONED"
	RecurringStatusUnknown        RecurringStatus = "UNKNOWN"
)

func (s RecurringStatus) Valid() bool {
	switch s {
	case RecurringStatusMature, RecurringStatusEarlyDetection, RecurringStatusTombstoned, RecurringStatusUnknown:
		return true
	}

	return false
}

type ProviderRecurringStream struct {
	AccountID              uuid.UUID
	ExternalID             string
	Direction              RecurringDirection
	Name                   string
	Frequency              RecurringFrequency
	LastAmount             string
	AverageAmount          string
	Currency               *string
	FirstOn                time.Time
	LastOn                 time.Time
	NextOn                 *time.Time
	Status                 RecurringStatus
	Active                 bool
	Category               *string
	CategoryDetailed       *string
	TransactionExternalIDs []string
}

type RecurringStream struct {
	ID            uuid.UUID          `db:"id"`
	AccountID     uuid.UUID          `db:"account_id"`
	Origin        RecurringOrigin    `db:"origin"`
	Direction     RecurringDirection `db:"direction"`
	Name          string             `db:"name"`
	Frequency     RecurringFrequency `db:"frequency"`
	LastAmount    string             `db:"last_amount"`
	AverageAmount string             `db:"average_amount"`
	MonthlyAmount string             `db:"monthly_amount"`
	Currency      string             `db:"currency"`
	FirstOn       time.Time          `db:"first_on"`
	LastOn        time.Time          `db:"last_on"`
	NextOn        *time.Time         `db:"next_on"`
	Active        bool               `db:"active"`
	Category      *string            `db:"category"`
	Subscription  bool               `db:"subscription"`
}

type TransactionStream struct {
	ID           uuid.UUID       `db:"id"`
	Origin       RecurringOrigin `db:"origin"`
	Dismissed    bool            `db:"dismissed"`
	Subscription bool            `db:"subscription"`
}

type CurrencyMonthlyTotal struct {
	Currency     string `db:"currency"`
	MonthlyTotal string `db:"monthly_total"`
}
