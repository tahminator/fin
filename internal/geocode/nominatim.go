package geocode

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/tahminator/fin/internal/domain"
)

const (
	nominatimHost    = "nominatim.openstreetmap.org"
	userAgent        = "fin (+https://github.com/tahminator/fin)"
	maxResponseBytes = 1 << 20
)

type Nominatim struct {
	httpClient *http.Client
	baseURL    *url.URL
}

func NewNominatim(httpClient *http.Client) *Nominatim {
	return &Nominatim{
		httpClient: httpClient,
		baseURL:    &url.URL{Scheme: "https", Host: nominatimHost, Path: "/search"},
	}
}

type nominatimResult struct {
	Lat string `json:"lat"`
	Lon string `json:"lon"`
}

func (n *Nominatim) Geocode(ctx context.Context, place domain.Place) (*domain.Coordinates, error) {
	if place.Address != nil {
		coordinates, err := n.search(ctx, place, true)
		if err != nil || coordinates != nil {
			return coordinates, err
		}
	}

	return n.search(ctx, place, false)
}

func (n *Nominatim) search(ctx context.Context, place domain.Place, withStreet bool) (*domain.Coordinates, error) {
	query := url.Values{
		"city":   {place.City},
		"format": {"jsonv2"},
		"limit":  {"1"},
	}

	if withStreet && place.Address != nil {
		query.Set("street", *place.Address)
	}

	if place.Region != nil {
		query.Set("state", *place.Region)
	}

	if place.PostalCode != nil {
		query.Set("postalcode", *place.PostalCode)
	}

	if place.Country != nil {
		query.Set("countrycodes", strings.ToLower(*place.Country))
	}

	endpoint := *n.baseURL
	endpoint.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("build geocode request: %w", err)
	}

	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("Accept", "application/json")

	response, err := n.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("geocode request: %w", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("geocode request: status %d", response.StatusCode)
	}

	var results []nominatimResult

	if err := json.NewDecoder(io.LimitReader(response.Body, maxResponseBytes)).Decode(&results); err != nil {
		return nil, fmt.Errorf("decode geocode response: %w", err)
	}

	if len(results) == 0 {
		return nil, nil
	}

	return parseCoordinates(results[0])
}

func parseCoordinates(result nominatimResult) (*domain.Coordinates, error) {
	latitude, err := strconv.ParseFloat(result.Lat, 64)
	if err != nil {
		return nil, fmt.Errorf("parse latitude: %w", err)
	}

	longitude, err := strconv.ParseFloat(result.Lon, 64)
	if err != nil {
		return nil, fmt.Errorf("parse longitude: %w", err)
	}

	return &domain.Coordinates{Latitude: latitude, Longitude: longitude}, nil
}
