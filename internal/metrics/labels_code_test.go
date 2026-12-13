package metrics

import "testing"

func TestRouteOf(t *testing.T) {
	tests := []struct {
		pattern string
		want    Route
	}{
		{pattern: "GET /api/accounts/{id}", want: "GET /api/accounts/{id}"},
		{pattern: "/", want: "/"},
		{pattern: "", want: RouteUnmatched},
	}

	for _, tc := range tests {
		t.Run(tc.pattern, func(t *testing.T) {
			if got := RouteOf(tc.pattern); got != tc.want {
				t.Errorf("RouteOf(%q) = %q, want %q", tc.pattern, got, tc.want)
			}
		})
	}
}

func TestRepositoryMethodOf(t *testing.T) {
	tests := []struct {
		function string
		want     RepositoryMethod
		ok       bool
	}{
		{function: repositoryPackage + "(*AccountRepository).ListByUser", want: "AccountRepository.ListByUser", ok: true},
		{function: repositoryPackage + "(*AccountRepository).Upsert.func1", want: "AccountRepository.Upsert", ok: true},
		{function: repositoryPackage + "Pinger.Ping", want: "Pinger.Ping", ok: true},
		{function: repositoryPackage + "count", ok: false},
		{function: repositoryPackage + "count.func1", ok: false},
		{function: "github.com/tahminator/fin/internal/service.(*AuthService).Login", ok: false},
		{function: "github.com/jackc/pgx/v5/pgxpool.(*Pool).Query", ok: false},
	}

	for _, tc := range tests {
		t.Run(tc.function, func(t *testing.T) {
			got, ok := repositoryMethodOf(tc.function)
			if ok != tc.ok || got != tc.want {
				t.Errorf("repositoryMethodOf(%q) = %q, %v, want %q, %v", tc.function, got, ok, tc.want, tc.ok)
			}
		})
	}
}
