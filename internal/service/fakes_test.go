package service

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/identity"
	"github.com/tahminator/fin/internal/marketdata"
	"github.com/tahminator/fin/internal/metrics"
	"github.com/tahminator/fin/internal/provider"
	"github.com/tahminator/fin/internal/repository"
)

var fixedNow = time.Date(2026, time.March, 14, 9, 30, 0, 0, time.UTC)

func fixedClock() time.Time {
	return fixedNow
}

type fakeUsers struct {
	repository.UserRepository
	findByEmail  func(ctx context.Context, email string) (domain.User, error)
	findByID     func(ctx context.Context, id uuid.UUID) (domain.User, error)
	setGoogleSub func(ctx context.Context, id uuid.UUID, googleSub string, name *string) error
}

func (f *fakeUsers) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	return f.findByEmail(ctx, email)
}

func (f *fakeUsers) FindByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	return f.findByID(ctx, id)
}

func (f *fakeUsers) SetGoogleSub(ctx context.Context, id uuid.UUID, googleSub string, name *string) error {
	return f.setGoogleSub(ctx, id, googleSub, name)
}

type fakeSessions struct {
	repository.SessionRepository
	create               func(ctx context.Context, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) error
	findValidByTokenHash func(ctx context.Context, tokenHash []byte) (domain.Session, error)
	delete               func(ctx context.Context, tokenHash []byte) error
	deleteExpired        func(ctx context.Context) error
}

func (f *fakeSessions) Create(ctx context.Context, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) error {
	return f.create(ctx, userID, tokenHash, expiresAt)
}

func (f *fakeSessions) FindValidByTokenHash(ctx context.Context, tokenHash []byte) (domain.Session, error) {
	return f.findValidByTokenHash(ctx, tokenHash)
}

func (f *fakeSessions) Delete(ctx context.Context, tokenHash []byte) error {
	return f.delete(ctx, tokenHash)
}

func (f *fakeSessions) DeleteExpired(ctx context.Context) error {
	return f.deleteExpired(ctx)
}

type fakeIdentity struct {
	identity.IdentityProvider
	authCodeURL func(state, nonce, verifier string) string
	exchange    func(ctx context.Context, code, verifier, nonce string) (identity.Claims, error)
}

func (f *fakeIdentity) AuthCodeURL(state, nonce, verifier string) string {
	return f.authCodeURL(state, nonce, verifier)
}

func (f *fakeIdentity) Exchange(ctx context.Context, code, verifier, nonce string) (identity.Claims, error) {
	return f.exchange(ctx, code, verifier, nonce)
}

type fakeCredentials struct {
	repository.CredentialRepository
	find func(ctx context.Context, userID uuid.UUID, provider domain.Provider) (domain.Credential, error)
}

func (f *fakeCredentials) Find(ctx context.Context, userID uuid.UUID, provider domain.Provider) (domain.Credential, error) {
	return f.find(ctx, userID, provider)
}

type fakeConnections struct {
	repository.ConnectionRepository
	create               func(ctx context.Context, connection domain.Connection) (domain.Connection, error)
	get                  func(ctx context.Context, userID, id uuid.UUID) (domain.Connection, error)
	listByStatus         func(ctx context.Context, status domain.ConnectionStatus, termsUpdatedAt time.Time) ([]domain.Connection, error)
	listByUser           func(ctx context.Context, userID uuid.UUID, limit, offset int) ([]domain.Connection, int, error)
	listByUserAndStatus  func(ctx context.Context, userID uuid.UUID, status domain.ConnectionStatus, limit, offset int) ([]domain.Connection, int, error)
	updateSyncState      func(ctx context.Context, userID, id uuid.UUID, cursor string, syncedAt time.Time) error
	updateLastError      func(ctx context.Context, userID, id uuid.UUID, lastError string) error
	updateStatus         func(ctx context.Context, userID, id uuid.UUID, status domain.ConnectionStatus, lastError *string) error
	updateInstitutionURL func(ctx context.Context, userID, id uuid.UUID, url string) error
	delete               func(ctx context.Context, userID, id uuid.UUID) error
}

func (f *fakeConnections) Create(ctx context.Context, connection domain.Connection) (domain.Connection, error) {
	return f.create(ctx, connection)
}

func (f *fakeConnections) Get(ctx context.Context, userID, id uuid.UUID) (domain.Connection, error) {
	return f.get(ctx, userID, id)
}

func (f *fakeConnections) ListByStatusWithAcceptedTerms(ctx context.Context, status domain.ConnectionStatus, termsUpdatedAt time.Time) ([]domain.Connection, error) {
	return f.listByStatus(ctx, status, termsUpdatedAt)
}

func (f *fakeConnections) ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]domain.Connection, int, error) {
	return f.listByUser(ctx, userID, limit, offset)
}

func (f *fakeConnections) ListByUserAndStatus(ctx context.Context, userID uuid.UUID, status domain.ConnectionStatus, limit, offset int) ([]domain.Connection, int, error) {
	return f.listByUserAndStatus(ctx, userID, status, limit, offset)
}

func (f *fakeConnections) UpdateSyncState(ctx context.Context, userID, id uuid.UUID, cursor string, syncedAt time.Time) error {
	return f.updateSyncState(ctx, userID, id, cursor, syncedAt)
}

func (f *fakeConnections) UpdateLastError(ctx context.Context, userID, id uuid.UUID, lastError string) error {
	return f.updateLastError(ctx, userID, id, lastError)
}

func (f *fakeConnections) UpdateStatus(ctx context.Context, userID, id uuid.UUID, status domain.ConnectionStatus, lastError *string) error {
	return f.updateStatus(ctx, userID, id, status, lastError)
}

func (f *fakeConnections) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return f.delete(ctx, userID, id)
}

func (f *fakeConnections) UpdateInstitutionURL(ctx context.Context, userID, id uuid.UUID, url string) error {
	return f.updateInstitutionURL(ctx, userID, id, url)
}

type fakeAccounts struct {
	repository.AccountRepository
	upsert         func(ctx context.Context, userID, connectionID uuid.UUID, accounts []domain.Account) (map[string]uuid.UUID, error)
	deleteExcept   func(ctx context.Context, userID, connectionID uuid.UUID, keepIDs []uuid.UUID) error
	recordBalances func(ctx context.Context, userID, connectionID uuid.UUID) error
	listByUser     func(ctx context.Context, userID uuid.UUID, filter repository.AccountFilter, limit, offset int) ([]domain.Account, int, error)
	matchCardArt   func(ctx context.Context, userID, id uuid.UUID, art domain.CardArt) error
	selectCardArt  func(ctx context.Context, userID, id uuid.UUID, art domain.CardArt) (domain.Account, error)
}

func (f *fakeAccounts) Upsert(ctx context.Context, userID, connectionID uuid.UUID, accounts []domain.Account) (map[string]uuid.UUID, error) {
	return f.upsert(ctx, userID, connectionID, accounts)
}

func (f *fakeAccounts) DeleteExcept(ctx context.Context, userID, connectionID uuid.UUID, keepIDs []uuid.UUID) error {
	return f.deleteExcept(ctx, userID, connectionID, keepIDs)
}

func (f *fakeAccounts) RecordBalances(ctx context.Context, userID, connectionID uuid.UUID) error {
	if f.recordBalances == nil {
		return nil
	}

	return f.recordBalances(ctx, userID, connectionID)
}

func (f *fakeAccounts) ListByUser(ctx context.Context, userID uuid.UUID, filter repository.AccountFilter, limit, offset int) ([]domain.Account, int, error) {
	return f.listByUser(ctx, userID, filter, limit, offset)
}

func (f *fakeAccounts) MatchCardArt(ctx context.Context, userID, id uuid.UUID, art domain.CardArt) error {
	return f.matchCardArt(ctx, userID, id, art)
}

func (f *fakeAccounts) SelectCardArt(ctx context.Context, userID, id uuid.UUID, art domain.CardArt) (domain.Account, error) {
	return f.selectCardArt(ctx, userID, id, art)
}

type fakeCatalog struct {
	search func(ctx context.Context, query string) ([]domain.CatalogCard, error)
	card   func(ctx context.Context, id string) (domain.CatalogCard, error)
}

func (f *fakeCatalog) Search(ctx context.Context, query string) ([]domain.CatalogCard, error) {
	return f.search(ctx, query)
}

func (f *fakeCatalog) Card(ctx context.Context, id string) (domain.CatalogCard, error) {
	return f.card(ctx, id)
}

type fakeTransactions struct {
	repository.TransactionRepository
	upsert              func(ctx context.Context, userID uuid.UUID, transactions []domain.Transaction) error
	deleteByExternalIDs func(ctx context.Context, userID uuid.UUID, externalIDs []string) error
}

func (f *fakeTransactions) Upsert(ctx context.Context, userID uuid.UUID, transactions []domain.Transaction) error {
	return f.upsert(ctx, userID, transactions)
}

func (f *fakeTransactions) DeleteByExternalIDs(ctx context.Context, userID uuid.UUID, externalIDs []string) error {
	return f.deleteByExternalIDs(ctx, userID, externalIDs)
}

type fakeProvider struct {
	provider.Provider
	createLinkToken                 func(ctx context.Context, creds domain.Credential, userID, redirectURI string) (string, error)
	createUpdateLinkToken           func(ctx context.Context, creds domain.Credential, userID, accessToken, redirectURI string, consentInvestments bool) (string, error)
	createAccountSelectionLinkToken func(ctx context.Context, creds domain.Credential, userID, accessToken, redirectURI string) (string, error)
	exchange                        func(ctx context.Context, creds domain.Credential, publicToken string) (provider.LinkedItem, error)
	accounts                        func(ctx context.Context, creds domain.Credential, accessToken string) ([]provider.Account, error)
	syncTransactions                func(ctx context.Context, creds domain.Credential, accessToken, cursor string) (provider.SyncResult, error)
	remove                          func(ctx context.Context, creds domain.Credential, accessToken string) error
	institution                     func(ctx context.Context, creds domain.Credential, institutionID string) (provider.InstitutionInfo, error)
	investmentHoldings              func(ctx context.Context, creds domain.Credential, accessToken string) (provider.InvestmentHoldingsResult, error)
	investmentTransactions          func(ctx context.Context, creds domain.Credential, accessToken string) (provider.InvestmentTransactionsResult, error)
	recurringStreams                func(ctx context.Context, creds domain.Credential, accessToken string) ([]provider.RecurringStream, error)
}

func (f *fakeProvider) RecurringStreams(ctx context.Context, creds domain.Credential, accessToken string) ([]provider.RecurringStream, error) {
	return f.recurringStreams(ctx, creds, accessToken)
}

type fakeRecurringStreams struct {
	repository.RecurringStreamRepository
	replaceForConnection func(ctx context.Context, userID, connectionID uuid.UUID, streams []domain.ProviderRecurringStream) error
}

func (f *fakeRecurringStreams) ReplaceForConnection(ctx context.Context, userID, connectionID uuid.UUID, streams []domain.ProviderRecurringStream) error {
	return f.replaceForConnection(ctx, userID, connectionID, streams)
}

func (f *fakeProvider) InvestmentHoldings(ctx context.Context, creds domain.Credential, accessToken string) (provider.InvestmentHoldingsResult, error) {
	return f.investmentHoldings(ctx, creds, accessToken)
}

func (f *fakeProvider) InvestmentTransactions(ctx context.Context, creds domain.Credential, accessToken string) (provider.InvestmentTransactionsResult, error) {
	return f.investmentTransactions(ctx, creds, accessToken)
}

type fakeInvestments struct {
	repository.InvestmentRepository
	replaceHoldings       func(ctx context.Context, userID uuid.UUID, accountIDs map[string]uuid.UUID, securities []domain.InvestmentSecurity, holdings []domain.InvestmentHolding) error
	upsertTransactions    func(ctx context.Context, userID uuid.UUID, accountIDs map[string]uuid.UUID, securities []domain.InvestmentSecurity, transactions []domain.InvestmentTransaction) error
	listHoldingsByUser    func(ctx context.Context, userID uuid.UUID, filter repository.InvestmentFilter) ([]domain.InvestmentHolding, error)
	listTransactionsSince func(ctx context.Context, userID uuid.UUID, since time.Time) ([]domain.InvestmentTransaction, error)
}

func (f *fakeInvestments) ListHoldingsByUser(ctx context.Context, userID uuid.UUID, filter repository.InvestmentFilter) ([]domain.InvestmentHolding, error) {
	return f.listHoldingsByUser(ctx, userID, filter)
}

func (f *fakeInvestments) ListTransactionsSince(ctx context.Context, userID uuid.UUID, since time.Time) ([]domain.InvestmentTransaction, error) {
	return f.listTransactionsSince(ctx, userID, since)
}

type fakeMarket struct {
	bars         func(ctx context.Context, creds domain.Credential, symbols []string, timeframe marketdata.Timeframe, start, end time.Time) (map[string][]marketdata.Bar, error)
	latestTrades func(ctx context.Context, creds domain.Credential, symbols []string) (map[string]marketdata.Trade, error)
	verifyKeys   func(ctx context.Context, creds domain.Credential) error
}

func (f *fakeMarket) Bars(ctx context.Context, creds domain.Credential, symbols []string, timeframe marketdata.Timeframe, start, end time.Time) (map[string][]marketdata.Bar, error) {
	return f.bars(ctx, creds, symbols, timeframe, start, end)
}

func (f *fakeMarket) LatestTrades(ctx context.Context, creds domain.Credential, symbols []string) (map[string]marketdata.Trade, error) {
	return f.latestTrades(ctx, creds, symbols)
}

func (f *fakeMarket) VerifyKeys(ctx context.Context, creds domain.Credential) error {
	return f.verifyKeys(ctx, creds)
}

func (f *fakeInvestments) ReplaceHoldings(ctx context.Context, userID uuid.UUID, accountIDs map[string]uuid.UUID, securities []domain.InvestmentSecurity, holdings []domain.InvestmentHolding) error {
	return f.replaceHoldings(ctx, userID, accountIDs, securities, holdings)
}

func (f *fakeInvestments) UpsertTransactions(ctx context.Context, userID uuid.UUID, accountIDs map[string]uuid.UUID, securities []domain.InvestmentSecurity, transactions []domain.InvestmentTransaction) error {
	return f.upsertTransactions(ctx, userID, accountIDs, securities, transactions)
}

func (f *fakeProvider) CreateLinkToken(ctx context.Context, creds domain.Credential, userID, redirectURI string) (string, error) {
	return f.createLinkToken(ctx, creds, userID, redirectURI)
}

func (f *fakeProvider) CreateUpdateLinkToken(ctx context.Context, creds domain.Credential, userID, accessToken, redirectURI string, consentInvestments bool) (string, error) {
	return f.createUpdateLinkToken(ctx, creds, userID, accessToken, redirectURI, consentInvestments)
}

func (f *fakeProvider) CreateAccountSelectionLinkToken(ctx context.Context, creds domain.Credential, userID, accessToken, redirectURI string) (string, error) {
	return f.createAccountSelectionLinkToken(ctx, creds, userID, accessToken, redirectURI)
}

func (f *fakeProvider) Exchange(ctx context.Context, creds domain.Credential, publicToken string) (provider.LinkedItem, error) {
	return f.exchange(ctx, creds, publicToken)
}

func (f *fakeProvider) Accounts(ctx context.Context, creds domain.Credential, accessToken string) ([]provider.Account, error) {
	return f.accounts(ctx, creds, accessToken)
}

func (f *fakeProvider) SyncTransactions(ctx context.Context, creds domain.Credential, accessToken, cursor string) (provider.SyncResult, error) {
	return f.syncTransactions(ctx, creds, accessToken, cursor)
}

func (f *fakeProvider) Remove(ctx context.Context, creds domain.Credential, accessToken string) error {
	return f.remove(ctx, creds, accessToken)
}

func (f *fakeProvider) Institution(ctx context.Context, creds domain.Credential, institutionID string) (provider.InstitutionInfo, error) {
	return f.institution(ctx, creds, institutionID)
}

type loginRecorder struct {
	metrics.Noop
	outcomes []metrics.LoginOutcome
}

func (r *loginRecorder) LoginAttempted(outcome metrics.LoginOutcome) {
	r.outcomes = append(r.outcomes, outcome)
}

type syncedCall struct {
	trigger metrics.SyncTrigger
	outcome metrics.SyncOutcome
}

type syncRecorder struct {
	metrics.Noop
	calls []syncedCall
}

func (r *syncRecorder) ConnectionSynced(trigger metrics.SyncTrigger, outcome metrics.SyncOutcome, _ time.Duration) {
	r.calls = append(r.calls, syncedCall{trigger: trigger, outcome: outcome})
}

type scheduledRunRecorder struct {
	metrics.Noop
	runs []metrics.ScheduledRun
}

func (r *scheduledRunRecorder) ScheduledRunFinished(run metrics.ScheduledRun) {
	r.runs = append(r.runs, run)
}

type fakeBudgets struct {
	repository.BudgetRepository
	listWithSpending func(ctx context.Context, userID uuid.UUID) ([]domain.BudgetStatus, error)
	get              func(ctx context.Context, userID, id uuid.UUID) (domain.Budget, error)
	create           func(ctx context.Context, userID uuid.UUID, input domain.BudgetInput) (domain.Budget, error)
	update           func(ctx context.Context, userID, id uuid.UUID, input domain.BudgetInput) (domain.Budget, error)
	count            func(ctx context.Context, userID uuid.UUID) (int, error)
}

func (f *fakeBudgets) ListWithSpending(ctx context.Context, userID uuid.UUID) ([]domain.BudgetStatus, error) {
	return f.listWithSpending(ctx, userID)
}

func (f *fakeBudgets) Get(ctx context.Context, userID, id uuid.UUID) (domain.Budget, error) {
	return f.get(ctx, userID, id)
}

func (f *fakeBudgets) Create(ctx context.Context, userID uuid.UUID, input domain.BudgetInput) (domain.Budget, error) {
	return f.create(ctx, userID, input)
}

func (f *fakeBudgets) Update(ctx context.Context, userID, id uuid.UUID, input domain.BudgetInput) (domain.Budget, error) {
	return f.update(ctx, userID, id, input)
}

func (f *fakeBudgets) Count(ctx context.Context, userID uuid.UUID) (int, error) {
	return f.count(ctx, userID)
}

type fakeBudgetAlerts struct {
	repository.BudgetAlertRepository
	record         func(ctx context.Context, userID, budgetID uuid.UUID, periodStart time.Time, spent string) (bool, error)
	listCurrent    func(ctx context.Context, userID uuid.UUID) ([]domain.BudgetAlert, error)
	deleteByBudget func(ctx context.Context, userID, budgetID uuid.UUID) error
}

func (f *fakeBudgetAlerts) Record(ctx context.Context, userID, budgetID uuid.UUID, periodStart time.Time, spent string) (bool, error) {
	return f.record(ctx, userID, budgetID, periodStart, spent)
}

func (f *fakeBudgetAlerts) ListCurrent(ctx context.Context, userID uuid.UUID) ([]domain.BudgetAlert, error) {
	return f.listCurrent(ctx, userID)
}

func (f *fakeBudgetAlerts) DeleteByBudget(ctx context.Context, userID, budgetID uuid.UUID) error {
	return f.deleteByBudget(ctx, userID, budgetID)
}

type fakeBudgetPusher struct {
	err      error
	users    []uuid.UUID
	messages []domain.PushMessage
}

func (p *fakeBudgetPusher) SendToUser(_ context.Context, userID uuid.UUID, message domain.PushMessage) error {
	p.users = append(p.users, userID)
	p.messages = append(p.messages, message)

	return p.err
}

type budgetAlertRecorder struct {
	metrics.Noop
	alerted int
}

func (r *budgetAlertRecorder) BudgetAlerted() {
	r.alerted++
}
