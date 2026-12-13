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
	wake     chan struct{}
	wait     func(ctx context.Context, duration time.Duration) error
}

func NewGeocodeService(geocodes repository.GeocodeRepository, geocoder Geocoder, logger *slog.Logger) *GeocodeService {
	return &GeocodeService{
		geocodes: geocodes,
		geocoder: geocoder,
		logger:   logger,
		wake:     make(chan struct{}, 1),
		wait:     waitFor,
	}
}

func (s *GeocodeService) Run(ctx context.Context) {
	for {
		if s.RunOnce(ctx) {
			continue
		}

		timer := time.NewTimer(geocodeInterval)

		select {
		case <-ctx.Done():
			timer.Stop()

			return
		case <-s.wake:
			timer.Stop()
		case <-timer.C:
		}
	}
}

func (s *GeocodeService) Wake() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *GeocodeService) RunOnce(ctx context.Context) bool {
	places, err := s.geocodes.ListPendingPlaces(ctx, geocodeBatchSize)
	if err != nil {
		s.logger.ErrorContext(ctx, "geocode: list pending places", "err", err)

		return false
	}

	for i, place := range places {
		if i > 0 {
			if err := s.wait(ctx, geocodeSpacing); err != nil {
				return false
			}
		}

		coordinates, err := s.geocoder.Geocode(ctx, place)
		if err != nil {
			s.logger.WarnContext(ctx, "geocode: look up place", "err", err)

			return false
		}

		if err := s.geocodes.Save(ctx, place.Key, coordinates); err != nil {
			s.logger.ErrorContext(ctx, "geocode: save place", "err", err)

			return false
		}
	}

	if len(places) > 0 {
		s.logger.InfoContext(ctx, "geocode: looked up places", "count", len(places))
	}

	return len(places) == geocodeBatchSize && s.wait(ctx, geocodeSpacing) == nil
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
