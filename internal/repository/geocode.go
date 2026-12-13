package repository

import (
	"context"

	"github.com/tahminator/fin/internal/domain"
)

type GeocodeRepository interface {
	ListPendingPlaces(ctx context.Context, limit int) ([]domain.Place, error)
	Save(ctx context.Context, placeKey string, coordinates *domain.Coordinates) error
}
