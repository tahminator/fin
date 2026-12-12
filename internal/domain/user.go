package domain

import (
	"time"
	"uuid"
)

type User struct {
	ID        uuid.UUID `db:"id"`
	Email     string    `db:"email"`
	GoogleSub *string   `db:"google_sub"`
	Name      *string   `db:"name"`
	IsAdmin   bool      `db:"is_admin"`
	CreatedAt time.Time `db:"created_at"`
}

type UserOverview struct {
	User

	PlaidConfigured  bool `db:"plaid_configured"`
	AlpacaConfigured bool `db:"alpaca_configured"`
}
