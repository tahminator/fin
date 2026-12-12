package mcpserver_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"sort"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/mcpserver"
	"github.com/tahminator/fin/internal/metrics"
	"github.com/tahminator/fin/internal/repository"
)

const validToken = "fin_at_valid"

type fakeVerifier struct {
	grant domain.AccessGrant
}

func (f fakeVerifier) VerifyAccessToken(_ context.Context, token string) (domain.AccessGrant, error) {
	if token != validToken {
		return domain.AccessGrant{}, domain.ErrInvalidToken
	}

	return f.grant, nil
}

type fakeData struct {
	repository.TransactionQueryRepository
	userIDs                []uuid.UUID
	connections            []domain.Connection
	syncErrs               map[uuid.UUID]error
	synced                 []metrics.SyncTrigger
	holdings               []domain.InvestmentHolding
	investmentTransactions []domain.InvestmentTransaction
	investmentTotal        int
	investmentFilters      []repository.InvestmentFilter
	investmentLimit        int
	investmentOffset       int
	performance            domain.PortfolioPerformance
	portfolioFilters       []domain.PortfolioFilter
	budgets                []domain.BudgetStatus
	budgetInputs           []domain.BudgetInput
	deletedBudgets         []uuid.UUID
	spending               []domain.CategorySpending
	spendingDays           int
	spendingTypes          []domain.AccountType
	balanceTypes           []domain.AccountType
}

func (f *fakeData) ListByUser(_ context.Context, userID uuid.UUID, _, _ int) ([]domain.Connection, int, error) {
	f.userIDs = append(f.userIDs, userID)

	return f.connections, len(f.connections), nil
}

func (f *fakeData) Sync(_ context.Context, userID, connectionID uuid.UUID, trigger metrics.SyncTrigger) error {
	f.userIDs = append(f.userIDs, userID)
	f.synced = append(f.synced, trigger)

	return f.syncErrs[connectionID]
}

func (f *fakeData) Get(_ context.Context, userID, _ uuid.UUID) (repository.TransactionDetail, error) {
	f.userIDs = append(f.userIDs, userID)

	return repository.TransactionDetail{}, domain.ErrNotFound
}

func (f *fakeData) ListHoldingsByUser(_ context.Context, userID uuid.UUID, filter repository.InvestmentFilter) ([]domain.InvestmentHolding, error) {
	f.userIDs = append(f.userIDs, userID)
	f.investmentFilters = append(f.investmentFilters, filter)

	return f.holdings, nil
}

func (f *fakeData) ListTransactionsByUser(_ context.Context, userID uuid.UUID, filter repository.InvestmentFilter, limit, offset int) ([]domain.InvestmentTransaction, int, error) {
	f.userIDs = append(f.userIDs, userID)
	f.investmentFilters = append(f.investmentFilters, filter)
	f.investmentLimit = limit
	f.investmentOffset = offset

	return f.investmentTransactions, f.investmentTotal, nil
}

func (f *fakeData) Performance(_ context.Context, userID uuid.UUID, _ domain.PortfolioRange, filter domain.PortfolioFilter) (domain.PortfolioPerformance, error) {
	f.userIDs = append(f.userIDs, userID)
	f.portfolioFilters = append(f.portfolioFilters, filter)

	return f.performance, nil
}

func (f *fakeData) ListWithSpending(_ context.Context, userID uuid.UUID) ([]domain.BudgetStatus, error) {
	f.userIDs = append(f.userIDs, userID)

	return f.budgets, nil
}

func (f *fakeData) Create(_ context.Context, userID uuid.UUID, input domain.BudgetInput) (domain.BudgetStatus, error) {
	f.userIDs = append(f.userIDs, userID)
	f.budgetInputs = append(f.budgetInputs, input)

	return domain.BudgetStatus{Budget: domain.Budget{ID: uuid.New(), Category: input.Category, Period: input.Period, Amount: input.Amount, Currency: input.Currency}}, nil
}

func (f *fakeData) Update(_ context.Context, userID, id uuid.UUID, input domain.BudgetInput) (domain.BudgetStatus, error) {
	f.userIDs = append(f.userIDs, userID)
	f.budgetInputs = append(f.budgetInputs, input)

	return domain.BudgetStatus{Budget: domain.Budget{ID: id, Category: input.Category, Period: input.Period, Amount: input.Amount, Currency: input.Currency}}, nil
}

func (f *fakeData) Delete(_ context.Context, userID, id uuid.UUID) error {
	f.userIDs = append(f.userIDs, userID)
	f.deletedBudgets = append(f.deletedBudgets, id)

	return nil
}

func (f *fakeData) SpendingByCategory(_ context.Context, userID uuid.UUID, days int, _ []uuid.UUID, excludeTypes []domain.AccountType) ([]domain.CategorySpending, error) {
	f.userIDs = append(f.userIDs, userID)
	f.spendingDays = days
	f.spendingTypes = excludeTypes

	return f.spending, nil
}

func (f *fakeData) Balances(_ context.Context, userID uuid.UUID, _ []uuid.UUID, excludeTypes []domain.AccountType) ([]domain.CurrencyBalance, error) {
	f.userIDs = append(f.userIDs, userID)
	f.balanceTypes = excludeTypes

	return nil, nil
}

type fakeAccounts struct{}

func (fakeAccounts) ListByUser(context.Context, uuid.UUID, repository.AccountFilter, int, int) ([]domain.Account, int, error) {
	return nil, 0, nil
}

type refusingLimiter struct{ refuse bool }

func (l refusingLimiter) Allow(context.Context, domain.RateLimit, string) (domain.RateLimitDecision, error) {
	return domain.RateLimitDecision{Allowed: !l.refuse, RetryAfter: 30 * time.Second}, nil
}

func newServer(t *testing.T, scopes []domain.Scope, data *fakeData, limiter refusingLimiter) (*httptest.Server, domain.AccessGrant) {
	t.Helper()

	grant := domain.AccessGrant{User: domain.User{ID: uuid.New()}, GrantID: uuid.New(), Scopes: scopes, ExpiresAt: time.Now().Add(time.Hour)}

	handler := mcpserver.NewHandler(mcpserver.Deps{
		Verifier:     fakeVerifier{grant: grant},
		Connections:  data,
		Accounts:     fakeAccounts{},
		Balances:     data,
		Transactions: data,
		Investments:  data,
		Portfolio:    data,
		Budgets:      data,
		Spending:     data,
		BudgetWriter: data,
		Syncer:       data,
		Limiter:      limiter,
		Recorder:     metrics.Noop{},
		Config: mcpserver.Config{
			ResourceMetadataURL: "https://fin.example.test/.well-known/oauth-protected-resource/mcp",
			AllowedOrigins:      []string{"https://allowed.example.test"},
			CallLimit:           mcpserver.DefaultCallLimit(),
		},
	})

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return server, grant
}

type reply struct {
	status int
	header http.Header
}

func post(t *testing.T, server *httptest.Server, headers map[string]string, method string, params any) (reply, map[string]any) {
	t.Helper()

	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})

	req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, server.URL, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST: %v", err)
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	var decoded map[string]any

	_ = json.NewDecoder(resp.Body).Decode(&decoded)

	return reply{status: resp.StatusCode, header: resp.Header}, decoded
}

var bearer = map[string]string{"Authorization": "Bearer " + validToken}

func toolNames(t *testing.T, server *httptest.Server) []string {
	t.Helper()

	_, body := post(t, server, bearer, "tools/list", map[string]any{})

	result, ok := body["result"].(map[string]any)
	if !ok {
		t.Fatalf("tools/list = %v", body)
	}

	var names []string

	for _, tool := range result["tools"].([]any) {
		names = append(names, tool.(map[string]any)["name"].(string))
	}

	sort.Strings(names)

	return names
}

func callTool(t *testing.T, server *httptest.Server, name string, args map[string]any) map[string]any {
	t.Helper()

	_, body := post(t, server, bearer, "tools/call", map[string]any{"name": name, "arguments": args})

	result, ok := body["result"].(map[string]any)
	if !ok {
		t.Fatalf("tools/call %s = %v", name, body)
	}

	return result
}

func TestBearerChecks(t *testing.T) {
	server, _ := newServer(t, []domain.Scope{domain.ScopeRead}, &fakeData{}, refusingLimiter{})

	tests := []struct {
		name    string
		headers map[string]string
		status  int
		error   string
	}{
		{name: "no token", headers: nil, status: http.StatusUnauthorized},
		{name: "bad token", headers: map[string]string{"Authorization": "Bearer nope"}, status: http.StatusUnauthorized, error: `error="invalid_token"`},
		{name: "session cookie only", headers: map[string]string{"Cookie": "fin_session=abc"}, status: http.StatusUnauthorized},
		{name: "foreign origin", headers: map[string]string{"Authorization": "Bearer " + validToken, "Origin": "https://evil.example.test"}, status: http.StatusForbidden},
		{name: "allowed origin", headers: map[string]string{"Authorization": "Bearer " + validToken, "Origin": "https://allowed.example.test"}, status: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, _ := post(t, server, tt.headers, "tools/list", map[string]any{})

			if resp.status != tt.status {
				t.Fatalf("status = %d, want %d", resp.status, tt.status)
			}

			challenge := resp.header.Get("WWW-Authenticate")
			if tt.status == http.StatusUnauthorized && !bytes.Contains([]byte(challenge), []byte(`resource_metadata="https://fin.example.test/.well-known/oauth-protected-resource/mcp", scope="fin:read fin:sync fin:budgets"`)) {
				t.Errorf("WWW-Authenticate = %q", challenge)
			}

			if tt.error != "" && !bytes.Contains([]byte(challenge), []byte(tt.error)) {
				t.Errorf("WWW-Authenticate = %q, want %s", challenge, tt.error)
			}
		})
	}
}

func TestQueryStringTokensAreRejected(t *testing.T) {
	server, _ := newServer(t, []domain.Scope{domain.ScopeRead}, &fakeData{}, refusingLimiter{})

	req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, server.URL+"?access_token="+validToken, bytes.NewReader([]byte(`{}`)))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}

	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

func TestRateLimitedGrantGets429(t *testing.T) {
	server, _ := newServer(t, []domain.Scope{domain.ScopeRead}, &fakeData{}, refusingLimiter{refuse: true})

	resp, _ := post(t, server, bearer, "tools/list", map[string]any{})

	if resp.status != http.StatusTooManyRequests || resp.header.Get("Retry-After") != "30" {
		t.Errorf("status = %d Retry-After = %q", resp.status, resp.header.Get("Retry-After"))
	}
}

func TestRefreshDataNeedsTheSyncScope(t *testing.T) {
	readOnly, _ := newServer(t, []domain.Scope{domain.ScopeRead}, &fakeData{}, refusingLimiter{})
	withSync, _ := newServer(t, []domain.Scope{domain.ScopeRead, domain.ScopeSync}, &fakeData{}, refusingLimiter{})

	if slices.Contains(toolNames(t, readOnly), "refresh_data") {
		t.Error("refresh_data listed without fin:sync")
	}

	if !slices.Contains(toolNames(t, withSync), "refresh_data") {
		t.Error("refresh_data missing with fin:sync")
	}

	_, body := post(t, readOnly, bearer, "tools/call", map[string]any{"name": "refresh_data", "arguments": map[string]any{}})
	if _, ok := body["error"]; !ok {
		t.Errorf("refresh_data without fin:sync = %v, want a JSON-RPC error", body)
	}
}

func TestNoToolCanManageBankConnections(t *testing.T) {
	server, _ := newServer(t, []domain.Scope{domain.ScopeRead, domain.ScopeSync}, &fakeData{}, refusingLimiter{})

	for _, name := range toolNames(t, server) {
		for _, forbidden := range []string{"link", "reauth", "reconnect", "remove", "delete", "exchange"} {
			if bytes.Contains([]byte(name), []byte(forbidden)) {
				t.Errorf("tool %s looks like it manages connections", name)
			}
		}
	}
}

func TestRefreshDataMapsSyncResults(t *testing.T) {
	synced, throttled, failing, broken := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	data := &fakeData{
		connections: []domain.Connection{
			{ID: synced, Status: domain.ConnectionStatusActive},
			{ID: throttled, Status: domain.ConnectionStatusActive},
			{ID: failing, Status: domain.ConnectionStatusActive},
			{ID: broken, Status: domain.ConnectionStatusNeedsReauth},
		},
		syncErrs: map[uuid.UUID]error{
			throttled: &domain.ThrottledError{RetryAfter: 90 * time.Second},
			failing:   errors.New("plaid down"),
		},
	}

	server, grant := newServer(t, []domain.Scope{domain.ScopeRead, domain.ScopeSync}, data, refusingLimiter{})

	output := callTool(t, server, "refresh_data", map[string]any{})["structuredContent"].(map[string]any)

	results := map[string]map[string]any{}
	for _, raw := range output["results"].([]any) {
		result := raw.(map[string]any)
		results[result["connection_id"].(string)] = result
	}

	want := map[uuid.UUID]string{synced: "synced", throttled: "throttled", failing: "failed", broken: "needs_reauth"}
	for id, expected := range want {
		if got := results[id.String()]["result"]; got != expected {
			t.Errorf("%s result = %v, want %s", id, got, expected)
		}
	}

	if results[throttled.String()]["retry_after_seconds"] != float64(90) {
		t.Errorf("retry_after_seconds = %v", results[throttled.String()]["retry_after_seconds"])
	}

	if len(data.synced) != 3 || slices.ContainsFunc(data.synced, func(trigger metrics.SyncTrigger) bool { return trigger != metrics.SyncTriggerMCP }) {
		t.Errorf("sync triggers = %v, want three mcp syncs and none for needs_reauth", data.synced)
	}

	for _, id := range data.userIDs {
		if id != grant.User.ID {
			t.Errorf("repository called for user %s, want %s", id, grant.User.ID)
		}
	}
}

func TestToolsPassTheTokenUserAndHideInternalErrors(t *testing.T) {
	data := &fakeData{}
	server, grant := newServer(t, []domain.Scope{domain.ScopeRead}, data, refusingLimiter{})

	result := callTool(t, server, "get_transaction", map[string]any{"transaction_id": uuid.New().String()})

	if result["isError"] != true {
		t.Fatalf("result = %v, want error", result)
	}

	if !slices.Equal(data.userIDs, []uuid.UUID{grant.User.ID}) {
		t.Errorf("user ids = %v", data.userIDs)
	}

	invalid := callTool(t, server, "search_transactions", map[string]any{"from": "2020-01-01", "to": "2026-01-01"})
	if invalid["isError"] != true {
		t.Errorf("a 6-year range was accepted: %v", invalid)
	}
}

func TestInvestmentToolsQueryTokenUsersData(t *testing.T) {
	accountID := uuid.New()
	securityID := uuid.New()
	holdingID := uuid.New()
	transactionID := uuid.New()
	currency := "USD"
	ticker := "AAPL"
	now := time.Date(2026, time.November, 23, 15, 0, 0, 0, time.UTC)
	data := &fakeData{
		holdings: []domain.InvestmentHolding{{
			ID:               holdingID,
			AccountID:        accountID,
			AccountName:      "Brokerage",
			SecurityID:       securityID,
			Ticker:           &ticker,
			InstitutionPrice: "100",
			InstitutionValue: "200",
			Quantity:         "2",
			Currency:         &currency,
		}},
		investmentTransactions: []domain.InvestmentTransaction{{
			ID:          transactionID,
			AccountID:   accountID,
			AccountName: "Brokerage",
			SecurityID:  &securityID,
			Ticker:      &ticker,
			PostedOn:    now,
			Name:        "Buy AAPL",
			Amount:      "-200",
			Type:        "buy",
			Subtype:     "buy",
			Currency:    &currency,
		}},
		investmentTotal: 3,
		performance: domain.PortfolioPerformance{
			Range:      domain.PortfolioRangeYear,
			Currency:   currency,
			Start:      now.AddDate(-1, 0, 0),
			Points:     []domain.PortfolioPoint{{Time: now, Value: "200"}},
			StartValue: "150",
			EndValue:   "200",
			Change:     "50",
			Positions: []domain.PositionPerformance{{
				SecurityID:               securityID,
				Ticker:                   &ticker,
				Quantity:                 "2",
				Price:                    "100",
				Value:                    "200",
				MarketPriceChange:        new("4.50"),
				MarketPriceChangePercent: new("4.71"),
				MarketPricePoints:        []domain.PortfolioPoint{{Time: now, Value: "100"}},
			}},
			Accounts:   []domain.AccountPerformance{{AccountID: accountID, Name: "Brokerage", Value: "200"}},
			MarketData: domain.MarketDataLive,
		},
	}
	server, grant := newServer(t, []domain.Scope{domain.ScopeRead}, data, refusingLimiter{})

	holdings := callTool(t, server, "list_investment_holdings", map[string]any{
		"account_id": accountID.String(),
	})["structuredContent"].(map[string]any)
	holding := holdings["holdings"].([]any)[0].(map[string]any)
	if holding["id"] != holdingID.String() || holding["security_id"] != securityID.String() {
		t.Errorf("holding = %v", holding)
	}

	transactions := callTool(t, server, "search_investment_transactions", map[string]any{
		"account_id":  accountID.String(),
		"security_id": securityID.String(),
		"page":        2,
		"page_size":   1,
	})["structuredContent"].(map[string]any)
	transaction := transactions["transactions"].([]any)[0].(map[string]any)
	if transaction["id"] != transactionID.String() || transactions["has_next"] != true {
		t.Errorf("transactions = %v", transactions)
	}

	performance := callTool(t, server, "get_investment_performance", map[string]any{
		"range":       "1y",
		"account_id":  accountID.String(),
		"security_id": securityID.String(),
	})["structuredContent"].(map[string]any)
	if performance["range"] != "1y" || performance["market_data"] != "live" {
		t.Errorf("performance = %v", performance)
	}

	position := performance["positions"].([]any)[0].(map[string]any)
	if position["market_price_change"] != "4.50" || position["market_price_change_percent"] != "4.71" || len(position["market_price_points"].([]any)) != 1 {
		t.Errorf("position = %v", position)
	}

	if len(data.investmentFilters) != 2 || len(data.portfolioFilters) != 1 || data.investmentLimit != 1 || data.investmentOffset != 1 {
		t.Fatalf("investment queries = filters %v, portfolio filters %v, limit %d, offset %d", data.investmentFilters, data.portfolioFilters, data.investmentLimit, data.investmentOffset)
	}

	if filter := data.investmentFilters[0]; filter.AccountID == nil || *filter.AccountID != accountID || filter.SecurityID != nil {
		t.Errorf("holdings filter = %+v", filter)
	}

	for name, filter := range map[string]repository.InvestmentFilter{
		"transactions": data.investmentFilters[1],
		"performance": {
			AccountID:  data.portfolioFilters[0].AccountID,
			SecurityID: data.portfolioFilters[0].SecurityID,
		},
	} {
		if filter.AccountID == nil || *filter.AccountID != accountID || filter.SecurityID == nil || *filter.SecurityID != securityID {
			t.Errorf("%s filter = %+v", name, filter)
		}
	}

	for _, id := range data.userIDs {
		if id != grant.User.ID {
			t.Errorf("repository called for user %s, want %s", id, grant.User.ID)
		}
	}
}

func TestOpenAPIToolsMatchToolsList(t *testing.T) {
	server, _ := newServer(t, domain.AllScopes(), &fakeData{}, refusingLimiter{})

	var documented []string

	for _, document := range mcpserver.ToolDocuments() {
		documented = append(documented, document.Name)

		if document.InputSchema == nil || document.OutputSchema == nil {
			t.Errorf("%s has no schema", document.Name)
		}

		budgetWrite := slices.Contains([]string{"create_budget", "update_budget", "delete_budget"}, document.Name)

		if (document.Name == "refresh_data") != (document.Scope == string(domain.ScopeSync)) || budgetWrite != (document.Scope == string(domain.ScopeBudgets)) || (document.Scope == string(domain.ScopeRead)) != document.ReadOnly {
			t.Errorf("%s scope %s readOnly %v", document.Name, document.Scope, document.ReadOnly)
		}
	}

	sort.Strings(documented)

	if listed := toolNames(t, server); !slices.Equal(documented, listed) {
		t.Errorf("documented %v, listed %v", documented, listed)
	}
}

func TestListBudgetsReportsThisPeriodsSpending(t *testing.T) {
	budgetID := uuid.New()
	category := domain.SpendingCategoryFoodAndDrink
	data := &fakeData{budgets: []domain.BudgetStatus{
		{
			Budget: domain.Budget{
				ID:       budgetID,
				Category: &category,
				Period:   domain.BudgetPeriodMonthly,
				Amount:   "400.0000",
				Currency: "USD",
			},
			PeriodStart: time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC),
			PeriodEnd:   time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC),
			Spent:       "423.4000",
			Remaining:   "-23.4000",
			Over:        true,
		},
		{
			Budget: domain.Budget{
				ID:       uuid.New(),
				Period:   domain.BudgetPeriodWeekly,
				Amount:   "500.0000",
				Currency: "USD",
			},
			PeriodStart: time.Date(2026, time.December, 7, 0, 0, 0, 0, time.UTC),
			PeriodEnd:   time.Date(2026, time.December, 14, 0, 0, 0, 0, time.UTC),
			Spent:       "120.0000",
			Remaining:   "380.0000",
		},
	}}
	server, grant := newServer(t, []domain.Scope{domain.ScopeRead}, data, refusingLimiter{})

	result := callTool(t, server, "list_budgets", map[string]any{})["structuredContent"].(map[string]any)
	budgets := result["budgets"].([]any)

	if len(budgets) != 2 {
		t.Fatalf("budgets = %v, want two", budgets)
	}

	tests := []struct {
		name   string
		budget map[string]any
		want   map[string]any
	}{
		{
			name:   "category budget over its amount",
			budget: budgets[0].(map[string]any),
			want: map[string]any{
				"id":           budgetID.String(),
				"category":     "FOOD_AND_DRINK",
				"period":       "monthly",
				"period_start": "2026-12-01",
				"period_end":   "2026-12-31",
				"spent":        "423.4000",
				"remaining":    "-23.4000",
				"over":         true,
			},
		},
		{
			name:   "all-spending budget under its amount",
			budget: budgets[1].(map[string]any),
			want: map[string]any{
				"category":     nil,
				"period":       "weekly",
				"period_start": "2026-12-07",
				"period_end":   "2026-12-13",
				"over":         false,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for key, want := range tc.want {
				if got := tc.budget[key]; got != want {
					t.Errorf("%s = %v, want %v", key, got, want)
				}
			}
		})
	}

	if !slices.Equal(data.userIDs, []uuid.UUID{grant.User.ID}) {
		t.Errorf("user ids = %v, want the token user", data.userIDs)
	}
}

func TestBudgetWriteToolsNeedTheBudgetsScope(t *testing.T) {
	writes := []string{"create_budget", "delete_budget", "update_budget"}

	readOnly, _ := newServer(t, []domain.Scope{domain.ScopeRead}, &fakeData{}, refusingLimiter{})
	withBudgets, _ := newServer(t, []domain.Scope{domain.ScopeRead, domain.ScopeBudgets}, &fakeData{}, refusingLimiter{})

	for _, name := range writes {
		if slices.Contains(toolNames(t, readOnly), name) {
			t.Errorf("%s listed without fin:budgets", name)
		}

		if !slices.Contains(toolNames(t, withBudgets), name) {
			t.Errorf("%s missing with fin:budgets", name)
		}
	}
}

func TestBudgetWriteTools(t *testing.T) {
	budgetID := uuid.New()
	category := domain.SpendingCategoryTravel
	data := &fakeData{budgets: []domain.BudgetStatus{{
		Budget: domain.Budget{ID: budgetID, Category: &category, Period: domain.BudgetPeriodMonthly, Amount: "300.0000", Currency: "USD"},
	}}}
	server, grant := newServer(t, []domain.Scope{domain.ScopeRead, domain.ScopeBudgets}, data, refusingLimiter{})

	created := callTool(t, server, "create_budget", map[string]any{"period": "weekly", "amount": "150", "currency": "USD"})
	if created["isError"] == true {
		t.Fatalf("create_budget = %v", created)
	}

	updated := callTool(t, server, "update_budget", map[string]any{"budget_id": budgetID.String(), "amount": "450.50"})
	if updated["isError"] == true {
		t.Fatalf("update_budget = %v", updated)
	}

	deleted := callTool(t, server, "delete_budget", map[string]any{"budget_id": budgetID.String()})
	if deleted["structuredContent"].(map[string]any)["deleted"] != budgetID.String() {
		t.Errorf("delete_budget = %v", deleted)
	}

	want := []domain.BudgetInput{
		{Period: domain.BudgetPeriodWeekly, Amount: "150", Currency: "USD"},
		{Category: &category, Period: domain.BudgetPeriodMonthly, Amount: "450.50", Currency: "USD"},
	}

	if len(data.budgetInputs) != len(want) {
		t.Fatalf("budget inputs = %+v, want %+v", data.budgetInputs, want)
	}

	for i, input := range data.budgetInputs {
		if input.Period != want[i].Period || input.Amount != want[i].Amount || input.Currency != want[i].Currency || (input.Category == nil) != (want[i].Category == nil) {
			t.Errorf("budget input %d = %+v, want %+v", i, input, want[i])
		}
	}

	if !slices.Equal(data.deletedBudgets, []uuid.UUID{budgetID}) {
		t.Errorf("deleted = %v, want %s", data.deletedBudgets, budgetID)
	}

	for _, id := range data.userIDs {
		if id != grant.User.ID {
			t.Errorf("repository called for user %s, want %s", id, grant.User.ID)
		}
	}

	tests := []struct {
		name string
		tool string
		args map[string]any
	}{
		{name: "unknown category", tool: "create_budget", args: map[string]any{"category": "PETS", "period": "monthly", "amount": "10", "currency": "USD"}},
		{name: "zero amount", tool: "create_budget", args: map[string]any{"period": "monthly", "amount": "0", "currency": "USD"}},
		{name: "lowercase currency", tool: "create_budget", args: map[string]any{"period": "monthly", "amount": "10", "currency": "usd"}},
		{name: "unknown budget", tool: "update_budget", args: map[string]any{"budget_id": uuid.New().String(), "amount": "10"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if result := callTool(t, server, tc.tool, tc.args); result["isError"] != true {
				t.Errorf("%s accepted %v: %v", tc.tool, tc.args, result)
			}
		})
	}
}

func TestSpendingByCategoryMatchesTheHomeScreen(t *testing.T) {
	data := &fakeData{spending: []domain.CategorySpending{
		{Currency: "USD", Category: new("FOOD_AND_DRINK"), Spent: "120.5000"},
		{Currency: "USD", Category: nil, Spent: "9.9900"},
	}}
	server, _ := newServer(t, []domain.Scope{domain.ScopeRead}, data, refusingLimiter{})

	output := callTool(t, server, "spending_by_category", map[string]any{})["structuredContent"].(map[string]any)
	categories := output["currencies"].([]any)[0].(map[string]any)["categories"].([]any)

	if categories[0].(map[string]any)["category"] != "FOOD_AND_DRINK" || categories[1].(map[string]any)["category"] != "UNCATEGORIZED" {
		t.Errorf("categories = %v", categories)
	}

	if data.spendingDays != 30 || !slices.Equal(data.spendingTypes, []domain.AccountType{domain.AccountTypeInvestment}) {
		t.Errorf("days = %d, excluded types = %v; want 30 days without investment accounts", data.spendingDays, data.spendingTypes)
	}

	if result := callTool(t, server, "spending_by_category", map[string]any{"days": 400}); result["isError"] != true {
		t.Errorf("400 days accepted: %v", result)
	}
}

func TestBalancesAndConnectionsReportWhatTheAppShows(t *testing.T) {
	lastError := "ITEM_LOGIN_REQUIRED"
	changed := time.Date(2026, time.December, 1, 9, 30, 0, 0, time.UTC)
	data := &fakeData{connections: []domain.Connection{{
		ID:              uuid.New(),
		Status:          domain.ConnectionStatusNeedsReauth,
		StatusChangedAt: changed,
		LastError:       &lastError,
	}}}
	server, _ := newServer(t, []domain.Scope{domain.ScopeRead}, data, refusingLimiter{})

	callTool(t, server, "get_balances", map[string]any{"exclude_account_types": []string{"investment"}})

	if !slices.Equal(data.balanceTypes, []domain.AccountType{domain.AccountTypeInvestment}) {
		t.Errorf("excluded types = %v, want investment", data.balanceTypes)
	}

	connections := callTool(t, server, "list_connections", map[string]any{})["structuredContent"].(map[string]any)["connections"].([]any)
	connection := connections[0].(map[string]any)

	if connection["last_error"] != lastError || connection["status_changed_at"] != "2026-12-01T09:30:00Z" || connection["status"] != "needs_reauth" {
		t.Errorf("connection = %v", connection)
	}
}
