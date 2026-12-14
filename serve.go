package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/fin/internal/cardart"
	"github.com/tahminator/fin/internal/config"
	"github.com/tahminator/fin/internal/encryption"
	"github.com/tahminator/fin/internal/geocode"
	"github.com/tahminator/fin/internal/handler"
	"github.com/tahminator/fin/internal/identity"
	"github.com/tahminator/fin/internal/importer"
	"github.com/tahminator/fin/internal/marketdata"
	"github.com/tahminator/fin/internal/mcpserver"
	"github.com/tahminator/fin/internal/metrics"
	"github.com/tahminator/fin/internal/oauth"
	"github.com/tahminator/fin/internal/provider/plaid"
	"github.com/tahminator/fin/internal/push"
	"github.com/tahminator/fin/internal/repository/postgres"
	"github.com/tahminator/fin/internal/server"
	"github.com/tahminator/fin/internal/service"
)

const (
	providerTimeout   = 30 * time.Second
	cardArtTimeout    = 10 * time.Second
	geocodeTimeout    = 10 * time.Second
	marketDataTimeout = 20 * time.Second
	pushTimeout       = 10 * time.Second
	readHeaderTimeout = 10 * time.Second
	shutdownTimeout   = 15 * time.Second
)

func serve() error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg, err := config.NewFromEnv()
	if err != nil {
		return err
	}

	cipher, err := encryption.New(cfg.SecretKey)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	recorder := metrics.Prometheus{}

	poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("parse database url: %w", err)
	}

	poolConfig.ConnConfig.Tracer = metrics.NewQueryTracer(recorder)

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}

	defer pool.Close()

	users := postgres.NewUserRepository(pool)
	sessions := postgres.NewSessionRepository(pool)
	credentials := postgres.NewCredentialRepository(pool, cipher)
	connections := postgres.NewConnectionRepository(pool)
	accounts := postgres.NewAccountRepository(pool)
	transactions := postgres.NewTransactionRepository(pool)
	investments := postgres.NewInvestmentRepository(pool)
	recurringStreams := postgres.NewRecurringStreamRepository(pool)
	summary := postgres.NewSummaryRepository(pool)
	metricsRepo := postgres.NewMetricsRepository(pool)
	rateLimits := postgres.NewRateLimitRepository(pool)
	budgets := postgres.NewBudgetRepository(pool)
	budgetAlerts := postgres.NewBudgetAlertRepository(pool)
	pushSubscriptions := postgres.NewPushSubscriptionRepository(pool)
	geocodes := postgres.NewGeocodeRepository(pool)
	oauthRepos := service.OAuthRepositories{
		Clients:        postgres.NewOAuthClientRepository(pool),
		Authorizations: postgres.NewOAuthAuthorizationRepository(pool),
		Grants:         postgres.NewOAuthGrantRepository(pool),
		Tokens:         postgres.NewOAuthTokenRepository(pool),
	}
	pinger := postgres.NewPinger(pool)

	metrics.WatchDatabase(metricsRepo, pool)

	httpClient := &http.Client{Timeout: providerTimeout}
	accountProvider := plaid.New(httpClient, recorder, cfg.PlaidCountryCodes)

	google, err := identity.NewGoogle(ctx, httpClient, cfg.GoogleClientID, cfg.GoogleSecret, cfg.GoogleRedirectURL())
	if err != nil {
		return err
	}

	rateLimiter := service.NewRateLimiter(rateLimits)
	authService := service.NewAuthService(users, sessions, google, recorder, cfg.SessionTTL)
	cardArtService := service.NewCardArtService(accounts, cardart.NewOpenCard(&http.Client{Timeout: cardArtTimeout}))

	var pushSender service.PushSender = push.Disabled{}

	if cfg.Push.Enabled() {
		pushSender = push.NewWebPush(&http.Client{Timeout: pushTimeout}, cfg.Push.VAPIDPublicKey, cfg.Push.VAPIDPrivateKey, cfg.Push.VAPIDSubject)
	}

	pushService := service.NewPushService(
		pushSubscriptions,
		pushSender,
		service.PushConfig{Enabled: cfg.Push.Enabled(), PublicKey: cfg.Push.VAPIDPublicKey},
		rateLimiter,
		recorder,
	)
	geocodeService := service.NewGeocodeService(geocodes, geocode.NewNominatim(&http.Client{Timeout: geocodeTimeout}), logger)
	customCategories := postgres.NewCustomCategoryRepository(pool)
	budgetService := service.NewBudgetService(budgets, budgetAlerts, customCategories, pushService, recorder)
	customCategoryService := service.NewCustomCategoryService(customCategories, budgetService)
	connectionService := service.NewConnectionService(
		service.ConnectionRepositories{
			Credentials:  credentials,
			Connections:  connections,
			Accounts:     accounts,
			Transactions: transactions,
			Investments:  investments,
			Recurring:    recurringStreams,
		},
		accountProvider,
		cardArtService,
		cipher,
		recorder,
		service.SyncCooldown{Limiter: rateLimiter, Window: cfg.SyncCooldown},
		cfg.PlaidRedirectURI(),
		budgetService,
		geocodeService,
	)
	subscriptionService := service.NewSubscriptionService(recurringStreams, transactions)
	notificationService := service.NewNotificationService(connections, budgets, budgetAlerts)
	oauthService := service.NewOAuthService(
		service.OAuthConfig{
			Issuer:          cfg.OAuthIssuer(),
			Resource:        cfg.MCPResource(),
			AccessTokenTTL:  cfg.MCP.AccessTokenTTL,
			RefreshTokenTTL: cfg.MCP.RefreshTokenTTL,
			GrantMaxAge:     cfg.MCP.GrantMaxAge,
		},
		oauthRepos,
		oauth.NewMetadataDocumentFetcher(oauth.PublicAddressesOnly),
		recorder,
	)
	scheduler := service.NewSyncScheduler(cfg.SyncSchedule, connections, connectionService, recorder, logger)
	marketData := marketdata.NewAlpaca(&http.Client{Timeout: marketDataTimeout})
	portfolioService := service.NewPortfolioService(investments, credentials, marketData)
	credentialService := service.NewCredentialService(credentials, connections, accountProvider, marketData, cfg.PlaidRedirectURI())
	userService := service.NewUserService(users, connectionService)
	cookies := handler.CookieConfig{Domain: cfg.CookieDomain, Secure: cfg.CookieSecure}

	transactionService := service.NewTransactionService(transactions, budgetService)
	importService := service.NewTransactionImportService(
		accounts,
		connections,
		transactions,
		postgres.NewTransactionImportRepository(pool),
		importer.Default(),
	)
	mux := http.NewServeMux()
	api := server.NewAPI(mux)

	handlers := server.Handlers{
		Auth:           handler.NewAuthHandler(authService, cookies),
		Summary:        handler.NewSummaryHandler(summary),
		Connections:    handler.NewConnectionHandler(connections, connectionService),
		Accounts:       handler.NewAccountHandler(accounts),
		Imports:        handler.NewTransactionImportHandler(importService),
		CardArt:        handler.NewCardArtHandler(cardArtService),
		Transactions:   handler.NewTransactionHandler(transactions, transactionService, subscriptionService),
		Subscriptions:  handler.NewSubscriptionHandler(recurringStreams, subscriptionService),
		Investments:    handler.NewInvestmentHandler(investments, portfolioService),
		Notifications:  handler.NewNotificationHandler(notificationService),
		Budgets:        handler.NewBudgetHandler(budgetService),
		Categories:     handler.NewCustomCategoryHandler(customCategoryService),
		Push:           handler.NewPushHandler(pushService),
		Version:        handler.NewVersionHandler(cfg.Version),
		OAuthConsent:   handler.NewOAuthConsentHandler(oauthService),
		ProviderKeys:   handler.NewProviderKeysHandler(credentials, credentialService),
		Terms:          handler.NewTermsHandler(userService),
		AdminUsers:     handler.NewAdminUserHandler(users, userService),
		Deletion:       handler.NewAccountDeletionHandler(userService, cookies),
		RequireSession: server.RequireSession(api, authService),
	}

	if cfg.MCP.Enabled {
		handlers.OAuth = handler.NewOAuthHandler(oauthService, rateLimiter, handler.DefaultOAuthLimits())
		handlers.MCP = mcpserver.NewHandler(mcpserver.Deps{
			Verifier:      oauthService,
			Connections:   connections,
			Accounts:      accounts,
			Balances:      summary,
			Transactions:  postgres.NewTransactionQueryRepository(pool),
			Investments:   investments,
			Recurring:     recurringStreams,
			Portfolio:     portfolioService,
			Categories:    transactionService,
			Budgets:       budgetService,
			Subscriptions: subscriptionService,
			Syncer:        connectionService,
			Limiter:       rateLimiter,
			Recorder:      recorder,
			Config: mcpserver.Config{
				ResourceMetadataURL: cfg.PublicURL + handler.ResourceMetadataPath,
				AllowedOrigins:      cfg.MCP.AllowedOrigins,
				Version:             cfg.Version,
				CallLimit:           mcpserver.DefaultCallLimit(),
			},
		})
	}

	if cfg.StaticDir != "" {
		handlers.SPA = server.NewSPA(cfg.StaticDir)
	}

	server.RegisterRoutes(mux, api, handlers)

	go scheduler.Run(ctx)

	if cfg.SyncSchedule != nil {
		go geocodeService.Run(ctx)
	}

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           server.WithOps(server.Observe(mux, recorder, logger), handler.NewHealthHandler(pinger)),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	return runServer(ctx, logger, srv)
}

func runServer(ctx context.Context, logger *slog.Logger, srv *http.Server) error {
	errs := make(chan error, 1)

	go func() {
		logger.Info("listening", "addr", srv.Addr)

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errs <- fmt.Errorf("serve %s: %w", srv.Addr, err)
		}
	}()

	var serveErr error

	select {
	case <-ctx.Done():
	case serveErr = <-errs:
	}

	logger.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		serveErr = errors.Join(serveErr, fmt.Errorf("shutdown %s: %w", srv.Addr, err))
	}

	return serveErr
}
