package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
)

const (
	geocodeBatchSize = 100
	geocodeInterval  = 5 * time.Minute
	geocodeSpacing   = 1100 * time.Millisecond
)

type Geocoder interface {
	Geocode(ctx context.Context, place domain.Place) (*domain.Coordinates, error)
}

type GeocodeService struct {
	geocodes repository.GeocodeRepository
	geocoder Geocoder
	logger   *slog.Logger
	wait     func(ctx context.Context, duration time.Duration) error
}

func NewGeocodeService(geocodes repository.GeocodeRepository, geocoder Geocoder, logger *slog.Logger) *GeocodeService {
	return &GeocodeService{
		geocodes: geocodes,
		geocoder: geocoder,
		logger:   logger,
		wait:     waitFor,
	}
}

func (s *GeocodeService) Run(ctx context.Context) {
	for {
		s.RunOnce(ctx)

		if err := s.wait(ctx, geocodeInterval); err != nil {
			return
		}
	}
}

func (s *GeocodeService) RunOnce(ctx context.Context) {
	places, err := s.geocodes.ListPendingPlaces(ctx, geocodeBatchSize)
	if err != nil {
		s.logger.ErrorContext(ctx, "geocode: list pending places", "err", err)

		return
	}

	for i, place := range places {
		if i > 0 {
			if err := s.wait(ctx, geocodeSpacing); err != nil {
				return
			}
		}

		coordinates, err := s.geocoder.Geocode(ctx, place)
		if err != nil {
			s.logger.WarnContext(ctx, "geocode: look up place", "err", err)

			return
		}

		if err := s.geocodes.Save(ctx, place.Key, coordinates); err != nil {
			s.logger.ErrorContext(ctx, "geocode: save place", "err", err)

			return
		}
	}
}

func waitFor(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
