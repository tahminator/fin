package domain

import (
	"time"
	"uuid"
)

type PushSubscription struct {
	ID            uuid.UUID  `db:"id"`
	UserID        uuid.UUID  `db:"user_id"`
	Endpoint      string     `db:"endpoint"`
	P256DH        string     `db:"p256dh"`
	Auth          string     `db:"auth"`
	CreatedAt     time.Time  `db:"created_at"`
	LastSuccessAt *time.Time `db:"last_success_at"`
}

type PushMessage struct {
	Title string
	Body  string
	Tag   string
	URL   string
}
