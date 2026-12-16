package domain

import (
	"errors"
	"time"
	"uuid"
)

var ErrInvalidTransactionNote = errors.New("invalid transaction note")

type Transaction struct {
	ID           uuid.UUID  `db:"id"`
	AccountID    uuid.UUID  `db:"account_id"`
	AccountName  string     `db:"account_name"`
	ExternalID   string     `db:"external_id"`
	Amount       string     `db:"amount"`
	Currency     *string    `db:"currency"`
	PostedOn     time.Time  `db:"posted_on"`
	AuthorizedOn *time.Time `db:"authorized_on"`
	Name         string     `db:"name"`
	MerchantName *string    `db:"merchant_name"`
	Category     *string    `db:"category"`
	Pending      bool       `db:"pending"`

	CategoryEdited       bool                 `db:"category_edited"`
	CustomCategoryID     *uuid.UUID           `db:"custom_category_id"`
	CustomCategoryManual bool                 `db:"custom_category_manual"`
	Excluded             bool                 `db:"excluded"`
	Note                 *string              `db:"note"`
	PendingExternalID    *string              `db:"-"`
	Location             *TransactionLocation `db:"-"`
}

type TransactionLocation struct {
	Latitude   *float64
	Longitude  *float64
	Address    *string
	City       *string
	Region     *string
	PostalCode *string
	Country    *string
}

type LocatedTransaction struct {
	Transaction

	Latitude  float64 `db:"latitude"`
	Longitude float64 `db:"longitude"`
	Address   *string `db:"address"`
	City      *string `db:"city"`
	Region    *string `db:"region"`
	Country   *string `db:"country"`
}

type Place struct {
	Key        string  `db:"place_key"`
	Address    *string `db:"address"`
	City       string  `db:"city"`
	Region     *string `db:"region"`
	PostalCode *string `db:"postal_code"`
	Country    *string `db:"country"`
}

type Coordinates struct {
	Latitude  float64
	Longitude float64
}
