package domain

import (
	"errors"
	"time"
	"uuid"
)

var ErrInvalidCustomCategory = errors.New("invalid custom category")

type CustomCategoryInput struct {
	Name     string
	Parent   SpendingCategory
	Keywords []string
}

type CustomCategory struct {
	ID        uuid.UUID        `db:"id"`
	UserID    uuid.UUID        `db:"user_id"`
	Name      string           `db:"name"`
	Parent    SpendingCategory `db:"parent"`
	Keywords  []string         `db:"keywords"`
	CreatedAt time.Time        `db:"created_at"`
	UpdatedAt time.Time        `db:"updated_at"`
}
