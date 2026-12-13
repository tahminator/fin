package metrics

import "time"

type ScheduledRun struct {
	Outcome           ScheduledRunOutcome
	FailedConnections int
	Elapsed           time.Duration
	FinishedAt        time.Time
}

type Recorder interface {
	HTTPRequestServed(group RouteGroup, method Method, status int, elapsed time.Duration)
	RouteServed(route Route, status int, elapsed time.Duration)
	QueryExecuted(method RepositoryMethod, outcome CallOutcome, elapsed time.Duration)
	LoginAttempted(outcome LoginOutcome)
	ProviderCalled(provider Provider, operation ProviderOperation, outcome CallOutcome, elapsed time.Duration)
	ConnectionSynced(trigger SyncTrigger, outcome SyncOutcome, elapsed time.Duration)
	ScheduledRunFinished(run ScheduledRun)
	OAuthTokenRequested(grantType OAuthGrantType, outcome OAuthOutcome)
	OAuthClientRegistered(source ClientSource, outcome OAuthOutcome)
	OAuthConsentDecided(decision ConsentDecision)
	MCPToolCalled(tool MCPTool, outcome ToolOutcome, elapsed time.Duration)
	BudgetAlerted()
	PushSent(outcome PushOutcome)
}

type Prometheus struct{}

func (Prometheus) HTTPRequestServed(group RouteGroup, method Method, status int, elapsed time.Duration) {
	httpRequestsTotal.WithLabelValues(group.String(), method.String(), statusClassOf(status).String()).Inc()
	httpRequestDuration.WithLabelValues(group.String(), method.String()).Observe(elapsed.Seconds())
}

func (Prometheus) RouteServed(route Route, status int, elapsed time.Duration) {
	httpRouteRequestsTotal.WithLabelValues(route.String(), statusClassOf(status).String()).Inc()
	httpRouteDuration.WithLabelValues(route.String()).Observe(elapsed.Seconds())
}

func (Prometheus) QueryExecuted(method RepositoryMethod, outcome CallOutcome, elapsed time.Duration) {
	dbQueriesTotal.WithLabelValues(method.String(), outcome.String()).Inc()
	dbQueryDuration.WithLabelValues(method.String()).Observe(elapsed.Seconds())
}

func (Prometheus) LoginAttempted(outcome LoginOutcome) {
	loginsTotal.WithLabelValues(outcome.String()).Inc()
}

func (Prometheus) ProviderCalled(provider Provider, operation ProviderOperation, outcome CallOutcome, elapsed time.Duration) {
	providerRequestsTotal.WithLabelValues(provider.String(), operation.String(), outcome.String()).Inc()
	providerRequestDuration.WithLabelValues(provider.String(), operation.String(), outcome.String()).Observe(elapsed.Seconds())
}

func (Prometheus) ConnectionSynced(trigger SyncTrigger, outcome SyncOutcome, elapsed time.Duration) {
	syncsTotal.WithLabelValues(trigger.String(), outcome.String()).Inc()
	syncDuration.WithLabelValues(trigger.String()).Observe(elapsed.Seconds())
}

func (Prometheus) ScheduledRunFinished(run ScheduledRun) {
	scheduledRunsTotal.WithLabelValues(run.Outcome.String()).Inc()
	scheduledRunDuration.Observe(run.Elapsed.Seconds())
	scheduledRunFailedConnections.Set(float64(run.FailedConnections))
	scheduledRunLastTimestamp.Set(unixSeconds(run.FinishedAt))

	if run.Outcome == ScheduledRunSuccess {
		scheduledRunLastSuccessTimestamp.Set(unixSeconds(run.FinishedAt))
	}
}

func (Prometheus) OAuthTokenRequested(grantType OAuthGrantType, outcome OAuthOutcome) {
	oauthTokenRequestsTotal.WithLabelValues(grantType.String(), outcome.String()).Inc()
}

func (Prometheus) OAuthClientRegistered(source ClientSource, outcome OAuthOutcome) {
	oauthClientRegistrationsTotal.WithLabelValues(source.String(), outcome.String()).Inc()
}

func (Prometheus) OAuthConsentDecided(decision ConsentDecision) {
	oauthConsentsTotal.WithLabelValues(decision.String()).Inc()
}

func (Prometheus) MCPToolCalled(tool MCPTool, outcome ToolOutcome, elapsed time.Duration) {
	mcpToolCallsTotal.WithLabelValues(tool.String(), outcome.String()).Inc()
	mcpToolDuration.WithLabelValues(tool.String()).Observe(elapsed.Seconds())
}

func (Prometheus) BudgetAlerted() {
	budgetAlertsTotal.Inc()
}

func (Prometheus) PushSent(outcome PushOutcome) {
	pushDeliveriesTotal.WithLabelValues(outcome.String()).Inc()
}

type Noop struct{}

func (Noop) HTTPRequestServed(RouteGroup, Method, int, time.Duration) {}

func (Noop) RouteServed(Route, int, time.Duration) {}

func (Noop) QueryExecuted(RepositoryMethod, CallOutcome, time.Duration) {}

func (Noop) LoginAttempted(LoginOutcome) {}

func (Noop) ProviderCalled(Provider, ProviderOperation, CallOutcome, time.Duration) {}

func (Noop) ConnectionSynced(SyncTrigger, SyncOutcome, time.Duration) {}

func (Noop) ScheduledRunFinished(ScheduledRun) {}

func (Noop) OAuthTokenRequested(OAuthGrantType, OAuthOutcome) {}

func (Noop) OAuthClientRegistered(ClientSource, OAuthOutcome) {}

func (Noop) OAuthConsentDecided(ConsentDecision) {}

func (Noop) MCPToolCalled(MCPTool, ToolOutcome, time.Duration) {}

func (Noop) BudgetAlerted() {}

func (Noop) PushSent(PushOutcome) {}

func unixSeconds(t time.Time) float64 {
	return float64(t.UnixNano()) / float64(time.Second)
}
