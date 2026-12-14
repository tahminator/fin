package domain

import (
	"time"
	"uuid"
)

type User struct {
	ID              uuid.UUID  `db:"id"`
	Email           string     `db:"email"`
	GoogleSub       *string    `db:"google_sub"`
	Name            *string    `db:"name"`
	IsAdmin         bool       `db:"is_admin"`
	TermsAcceptedAt *time.Time `db:"terms_accepted_at"`
	CreatedAt       time.Time  `db:"created_at"`
}

func (u User) AcceptedTerms() bool {
	return u.TermsAcceptedAt != nil && !u.TermsAcceptedAt.Before(TermsUpdatedAt)
}

type UserOverview struct {
	User

	ConnectionsLinked int  `db:"connections_linked"`
	PlaidConfigured   bool `db:"plaid_configured"`
	AlpacaConfigured  bool `db:"alpaca_configured"`
}

type UserUpdate struct {
	Email             string
	IsAdmin           bool
	ConnectionsLinked *int
}
