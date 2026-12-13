package geocode

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/tahminator/fin/internal/domain"
)

func newTestNominatim(t *testing.T, handler http.HandlerFunc) *Nominatim {
	t.Helper()

	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)

	baseURL, err := url.Parse(server.URL + "/search")
	if err != nil {
		t.Fatalf("parse server url: %v", err)
	}

	return &Nominatim{httpClient: server.Client(), baseURL: baseURL}
}

func TestGeocodeSendsStructuredQuery(t *testing.T) {
	var got url.Values

	var agent string

	nominatim := newTestNominatim(t, func(w http.ResponseWriter, r *http.Request) {
		got, agent = r.URL.Query(), r.Header.Get("User-Agent")

		_, _ = w.Write([]byte(`[{"lat":"40.7128","lon":"-74.0060"}]`))
	})

	place := domain.Place{Address: new("1 Main St"), City: "New York", Region: new("NY"), PostalCode: new("10001"), Country: new("US")}

	coordinates, err := nominatim.Geocode(t.Context(), place)
	if err != nil {
		t.Fatalf("Geocode: %v", err)
	}

	if coordinates == nil || coordinates.Latitude != 40.7128 || coordinates.Longitude != -74.006 {
		t.Errorf("coordinates = %+v, want 40.7128, -74.006", coordinates)
	}

	if got.Get("street") != "1 Main St" || got.Get("city") != "New York" || got.Get("state") != "NY" ||
		got.Get("postalcode") != "10001" || got.Get("countrycodes") != "us" || got.Get("limit") != "1" {
		t.Errorf("query = %v, want structured fields", got)
	}

	if agent != userAgent {
		t.Errorf("User-Agent = %q, want %q", agent, userAgent)
	}
}

func TestGeocodeFallsBackToCityWithoutStreet(t *testing.T) {
	var streets []string

	nominatim := newTestNominatim(t, func(w http.ResponseWriter, r *http.Request) {
		streets = append(streets, r.URL.Query().Get("street"))

		if r.URL.Query().Has("street") {
			_, _ = w.Write([]byte(`[]`))

			return
		}

		_, _ = w.Write([]byte(`[{"lat":"30.27","lon":"-97.74"}]`))
	})

	coordinates, err := nominatim.Geocode(t.Context(), domain.Place{Address: new("Unknown Rd"), City: "Austin"})
	if err != nil {
		t.Fatalf("Geocode: %v", err)
	}

	if coordinates == nil || coordinates.Latitude != 30.27 {
		t.Errorf("coordinates = %+v, want the city match", coordinates)
	}

	if len(streets) != 2 || streets[0] != "Unknown Rd" || streets[1] != "" {
		t.Errorf("streets = %q, want street then city only", streets)
	}
}

func TestGeocodeReturnsNilWhenNothingMatches(t *testing.T) {
	nominatim := newTestNominatim(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[]`))
	})

	coordinates, err := nominatim.Geocode(t.Context(), domain.Place{City: "Nowhere"})
	if err != nil || coordinates != nil {
		t.Errorf("Geocode = %+v, %v, want nil, nil", coordinates, err)
	}
}

func TestGeocodeFailsOnErrorStatus(t *testing.T) {
	nominatim := newTestNominatim(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	})

	if _, err := nominatim.Geocode(t.Context(), domain.Place{City: "Austin"}); err == nil {
		t.Error("Geocode error = nil, want an error for 429")
	}
}
