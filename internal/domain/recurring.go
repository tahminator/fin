package domain

import "time"

type RecurringDirection string

const (
	RecurringDirectionInflow  RecurringDirection = "inflow"
	RecurringDirectionOutflow RecurringDirection = "outflow"
)

func (d RecurringDirection) Valid() bool {
	return d == RecurringDirectionInflow || d == RecurringDirectionOutflow
}

type RecurringCadence string

const (
	RecurringCadenceWeekly    RecurringCadence = "weekly"
	RecurringCadenceBiweekly  RecurringCadence = "biweekly"
	RecurringCadenceMonthly   RecurringCadence = "monthly"
	RecurringCadenceQuarterly RecurringCadence = "quarterly"
	RecurringCadenceYearly    RecurringCadence = "yearly"
)

func (c RecurringCadence) Valid() bool {
	switch c {
	case RecurringCadenceWeekly,
		RecurringCadenceBiweekly,
		RecurringCadenceMonthly,
		RecurringCadenceQuarterly,
		RecurringCadenceYearly:
		return true
	}

	return false
}

type RecurringSeries struct {
	Merchant      string
	Direction     RecurringDirection
	Currency      string
	TypicalAmount string
	Cadence       RecurringCadence
	Occurrences   int
	FirstSeen     time.Time
	LastSeen      time.Time
	NextExpected  time.Time
}
