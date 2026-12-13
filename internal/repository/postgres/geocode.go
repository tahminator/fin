package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/fin/internal/domain"
)

type GeocodeRepository struct {
	pool *pgxpool.Pool
}

func NewGeocodeRepository(pool *pgxpool.Pool) *GeocodeRepository {
	return &GeocodeRepository{pool: pool}
}

const listPendingPlaces = `
SELECT DISTINCT ON (t.place_key)
    t.place_key,
    t.address,
    t.city,
    t.region,
    t.postal_code,
    t.country
FROM transactions AS t
WHERE t.place_key IS NOT NULL
  AND NOT EXISTS (
      SELECT 1
      FROM geocodes AS g
      WHERE g.place_key = t.place_key
  )
ORDER BY t.place_key, t.posted_on DESC
LIMIT $1;
`

func (r *GeocodeRepository) ListPendingPlaces(ctx context.Context, limit int) ([]domain.Place, error) {
	rows, err := r.pool.Query(ctx, listPendingPlaces, limit)
	if err != nil {
		return nil, fmt.Errorf("query pending places: %w", err)
	}

	places, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Place])
	if err != nil {
		return nil, fmt.Errorf("collect pending places: %w", err)
	}

	return places, nil
}

const saveGeocode = `
INSERT INTO geocodes (
    place_key,
    latitude,
    longitude
)
VALUES ($1, $2, $3)
ON CONFLICT (place_key) DO UPDATE
SET latitude     = EXCLUDED.latitude,
    longitude    = EXCLUDED.longitude,
    looked_up_at = now();
`

func (r *GeocodeRepository) Save(ctx context.Context, placeKey string, coordinates *domain.Coordinates) error {
	var latitude, longitude *float64

	if coordinates != nil {
		latitude, longitude = &coordinates.Latitude, &coordinates.Longitude
	}

	if _, err := r.pool.Exec(ctx, saveGeocode, placeKey, latitude, longitude); err != nil {
		return fmt.Errorf("save geocode: %w", err)
	}

	return nil
}
