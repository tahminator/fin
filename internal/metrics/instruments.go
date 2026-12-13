package metrics

import (
	"fmt"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

var registry = newRegistry()

var (
	httpRequestsTotal = newCounterVec(
		"fin_http_requests_total",
		"HTTP requests served, by route group, method and status class.",
		[]string{"group", "method", "status_class"},
		labelValues(allRouteGroups()),
		labelValues(allMethods()),
		labelValues(allStatusClasses()),
	)

	httpRequestDuration = newHistogramVec(
		"fin_http_request_duration_seconds",
		"HTTP request latency, by route group and method.",
		[]string{"group", "method"},
		labelValues(allRouteGroups()),
		labelValues(allMethods()),
	)

	httpRouteRequestsTotal = newDynamicCounterVec(
		"fin_http_route_requests_total",
		"HTTP requests served, by matched route pattern and status class.",
		[]string{"route", "status_class"},
	)

	httpRouteDuration = newDynamicHistogramVec(
		"fin_http_route_duration_seconds",
		"HTTP request latency, by matched route pattern.",
		[]string{"route"},
	)

	dbQueriesTotal = newDynamicCounterVec(
		"fin_db_queries_total",
		"Database queries and batches, by the repository method that issued them and outcome.",
		[]string{"method", "outcome"},
	)

	dbQueryDuration = newDynamicHistogramVec(
		"fin_db_query_duration_seconds",
		"Database query and batch latency, by the repository method that issued them.",
		[]string{"method"},
	)

	loginsTotal = newCounterVec(
		"fin_logins_total",
		"Google login attempts, by outcome.",
		[]string{"outcome"},
		labelValues(allLoginOutcomes()),
	)

	providerRequestsTotal = newCounterVec(
		"fin_provider_requests_total",
		"Calls to the account aggregation provider, by provider, operation and outcome.",
		[]string{"provider", "operation", "outcome"},
		labelValues(allProviders()),
		labelValues(allProviderOperations()),
		labelValues(allCallOutcomes()),
	)

	providerRequestDuration = newHistogramVec(
		"fin_provider_request_duration_seconds",
		"Latency of calls to the account aggregation provider.",
		[]string{"provider", "operation", "outcome"},
		labelValues(allProviders()),
		labelValues(allProviderOperations()),
		labelValues(allCallOutcomes()),
	)

	syncsTotal = newCounterVec(
		"fin_syncs_total",
		"Connection syncs, by trigger and outcome.",
		[]string{"trigger", "outcome"},
		labelValues(allSyncTriggers()),
		labelValues(allSyncOutcomes()),
	)

	syncDuration = newHistogramVec(
		"fin_sync_duration_seconds",
		"Connection sync latency, by trigger.",
		[]string{"trigger"},
		labelValues(allSyncTriggers()),
	)

	scheduledRunsTotal = newCounterVec(
		"fin_scheduled_sync_runs_total",
		"Scheduled sync runs, by outcome.",
		[]string{"outcome"},
		labelValues(allScheduledRunOutcomes()),
	)

	scheduledRunDuration = newHistogram(
		"fin_scheduled_sync_duration_seconds",
		"Duration of scheduled sync runs.",
	)

	scheduledRunFailedConnections = newGauge(
		"fin_scheduled_sync_last_run_failed_connections",
		"Connections that failed during the last scheduled sync run.",
	)

	scheduledRunLastTimestamp = newGauge(
		"fin_scheduled_sync_last_run_timestamp_seconds",
		"Unix time the last scheduled sync run finished.",
	)

	oauthTokenRequestsTotal = newCounterVec(
		"fin_oauth_token_requests_total",
		"OAuth token endpoint requests, by grant type and outcome.",
		[]string{"grant_type", "outcome"},
		labelValues(allOAuthGrantTypes()),
		labelValues(allOAuthOutcomes()),
	)

	oauthClientRegistrationsTotal = newCounterVec(
		"fin_oauth_client_registrations_total",
		"OAuth client registrations and metadata document fetches, by source and outcome.",
		[]string{"source", "outcome"},
		labelValues(allClientSources()),
		labelValues(allOAuthOutcomes()),
	)

	oauthConsentsTotal = newCounterVec(
		"fin_oauth_consents_total",
		"OAuth consent decisions.",
		[]string{"decision"},
		labelValues(allConsentDecisions()),
	)

	mcpToolCallsTotal = newCounterVec(
		"fin_mcp_tool_calls_total",
		"MCP tool calls, by tool and outcome.",
		[]string{"tool", "outcome"},
		labelValues(AllMCPTools()),
		labelValues(allToolOutcomes()),
	)

	mcpToolDuration = newHistogramVec(
		"fin_mcp_tool_duration_seconds",
		"MCP tool call latency, by tool.",
		[]string{"tool"},
		labelValues(AllMCPTools()),
	)

	scheduledRunLastSuccessTimestamp = newGauge(
		"fin_scheduled_sync_last_success_timestamp_seconds",
		"Unix time the last fully successful scheduled sync run finished.",
	)

	budgetAlertsTotal = newCounter(
		"fin_budget_alerts_total",
		"Budgets that went over for the first time in their period.",
	)

	pushDeliveriesTotal = newCounterVec(
		"fin_push_deliveries_total",
		"Web Push deliveries, by outcome.",
		[]string{"outcome"},
		labelValues(allPushOutcomes()),
	)
)

func newRegistry() *prometheus.Registry {
	r := prometheus.NewRegistry()

	r.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	return r
}

func newCounterVec(name, help string, labels []string, values ...[]string) *prometheus.CounterVec {
	vec := prometheus.NewCounterVec(prometheus.CounterOpts{Name: name, Help: help}, labels)

	for _, combination := range combinations(values...) {
		vec.WithLabelValues(combination...)
	}

	registry.MustRegister(vec)

	return vec
}

func newHistogramVec(name, help string, labels []string, values ...[]string) *prometheus.HistogramVec {
	vec := prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: name, Help: help}, labels)

	for _, combination := range combinations(values...) {
		vec.WithLabelValues(combination...)
	}

	registry.MustRegister(vec)

	return vec
}

func newDynamicCounterVec(name, help string, labels []string) *prometheus.CounterVec {
	vec := prometheus.NewCounterVec(prometheus.CounterOpts{Name: name, Help: help}, labels)

	registry.MustRegister(vec)

	return vec
}

func newDynamicHistogramVec(name, help string, labels []string) *prometheus.HistogramVec {
	vec := prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: name, Help: help}, labels)

	registry.MustRegister(vec)

	return vec
}

func newHistogram(name, help string) prometheus.Histogram {
	histogram := prometheus.NewHistogram(prometheus.HistogramOpts{
		Name:    name,
		Help:    help,
		Buckets: prometheus.ExponentialBuckets(1, 2, 12),
	})

	registry.MustRegister(histogram)

	return histogram
}

func newCounter(name, help string) prometheus.Counter {
	counter := prometheus.NewCounter(prometheus.CounterOpts{Name: name, Help: help})

	registry.MustRegister(counter)

	return counter
}

func newGauge(name, help string) prometheus.Gauge {
	gauge := prometheus.NewGauge(prometheus.GaugeOpts{Name: name, Help: help})

	registry.MustRegister(gauge)

	return gauge
}

func labelValues[T fmt.Stringer](values []T) []string {
	labels := make([]string, len(values))

	for i, value := range values {
		labels[i] = value.String()
	}

	return labels
}

func combinations(sets ...[]string) [][]string {
	result := [][]string{{}}

	for _, set := range sets {
		var next [][]string

		for _, prefix := range result {
			for _, value := range set {
				next = append(next, append(append([]string{}, prefix...), value))
			}
		}

		result = next
	}

	return result
}
