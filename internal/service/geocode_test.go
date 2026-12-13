package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/tahminator/fin/internal/domain"
)

type fakeGeocodes struct {
	pending []domain.Place
	listErr error
	saved   map[string]*domain.Coordinates
}

func (f *fakeGeocodes) ListPendingPlaces(context.Context, int) ([]domain.Place, error) {
	return f.pending, f.listErr
}

func (f *fakeGeocodes) Save(_ context.Context, placeKey string, coordinates *domain.Coordinates) error {
	if f.saved == nil {
		f.saved = map[string]*domain.Coordinates{}
	}

	f.saved[placeKey] = coordinates

	return nil
}

type fakeGeocoder struct {
	results map[string]*domain.Coordinates
	errs    map[string]error
	calls   []string
}

func (f *fakeGeocoder) Geocode(_ context.Context, place domain.Place) (*domain.Coordinates, error) {
	f.calls = append(f.calls, place.Key)

	return f.results[place.Key], f.errs[place.Key]
}

func newTestGeocodeService(geocodes *fakeGeocodes, geocoder *fakeGeocoder, waits *[]time.Duration) *GeocodeService {
	service := NewGeocodeService(geocodes, geocoder, slog.New(slog.NewTextHandler(io.Discard, nil)))
	service.wait = func(_ context.Context, duration time.Duration) error {
		*waits = append(*waits, duration)

		return nil
	}

	return service
}

func TestGeocodeRunOnceSavesFoundAndMissingPlaces(t *testing.T) {
	geocodes := &fakeGeocodes{pending: []domain.Place{{Key: "found", City: "Austin"}, {Key: "missing", City: "Nowhere"}}}
	geocoder := &fakeGeocoder{results: map[string]*domain.Coordinates{"found": {Latitude: 30.27, Longitude: -97.74}}}

	var waits []time.Duration

	more := newTestGeocodeService(geocodes, geocoder, &waits).RunOnce(t.Context())

	if more {
		t.Error("RunOnce = true, want false after a partial batch")
	}

	if got := geocodes.saved["found"]; got == nil || got.Latitude != 30.27 || got.Longitude != -97.74 {
		t.Errorf("found = %+v, want 30.27, -97.74", got)
	}

	if got, ok := geocodes.saved["missing"]; !ok || got != nil {
		t.Errorf("missing saved = %v, %+v, want a saved miss", ok, got)
	}

	if len(waits) != 1 || waits[0] != geocodeSpacing {
		t.Errorf("waits = %v, want one %v pause between lookups", waits, geocodeSpacing)
	}
}

func TestGeocodeRunOnceStopsOnLookupError(t *testing.T) {
	geocodes := &fakeGeocodes{pending: []domain.Place{{Key: "first", City: "A"}, {Key: "second", City: "B"}}}
	geocoder := &fakeGeocoder{errs: map[string]error{"first": errors.New("rate limited")}}

	var waits []time.Duration

	newTestGeocodeService(geocodes, geocoder, &waits).RunOnce(t.Context())

	if len(geocodes.saved) != 0 {
		t.Errorf("saved = %+v, want nothing saved after a failed lookup", geocodes.saved)
	}

	if len(geocoder.calls) != 1 {
		t.Errorf("calls = %v, want the run to stop after the first error", geocoder.calls)
	}
}

func TestGeocodeRunOnceSkipsWhenListFails(t *testing.T) {
	geocodes := &fakeGeocodes{listErr: errors.New("db down")}
	geocoder := &fakeGeocoder{}

	var waits []time.Duration

	newTestGeocodeService(geocodes, geocoder, &waits).RunOnce(t.Context())

	if len(geocoder.calls) != 0 {
		t.Errorf("calls = %v, want none", geocoder.calls)
	}
}

func TestGeocodeWakeNeverBlocks(t *testing.T) {
	var waits []time.Duration

	service := newTestGeocodeService(&fakeGeocodes{}, &fakeGeocoder{}, &waits)

	service.Wake()
	service.Wake()

	if len(service.wake) != 1 {
		t.Errorf("pending wakes = %d, want one coalesced wake", len(service.wake))
	}
}

func TestGeocodeRunOnceReportsAFullBatch(t *testing.T) {
	pending := make([]domain.Place, geocodeBatchSize)

	for i := range pending {
		pending[i] = domain.Place{Key: string(rune('a' + i%26)), City: "Austin"}
	}

	var waits []time.Duration

	if !newTestGeocodeService(&fakeGeocodes{pending: pending}, &fakeGeocoder{}, &waits).RunOnce(t.Context()) {
		t.Error("RunOnce = false, want true so a full batch is followed by another run")
	}
}
