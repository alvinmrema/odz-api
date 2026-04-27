package main

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"

	"github.com/alvinmrema/odz-api/internal/config"
	"github.com/alvinmrema/odz-api/internal/database"
	adminauth "github.com/alvinmrema/odz-api/internal/features/admin/auth"
	adminbetslips "github.com/alvinmrema/odz-api/internal/features/admin/betslips"
	adminbookmakers "github.com/alvinmrema/odz-api/internal/features/admin/bookmakers"
	adminfinance "github.com/alvinmrema/odz-api/internal/features/admin/finance"
	adminpayments "github.com/alvinmrema/odz-api/internal/features/admin/payments"
	admintipsters "github.com/alvinmrema/odz-api/internal/features/admin/tipsters"
	adminusers "github.com/alvinmrema/odz-api/internal/features/admin/users"
	"github.com/alvinmrema/odz-api/internal/features/auth"
	"github.com/alvinmrema/odz-api/internal/features/betslips"
	"github.com/alvinmrema/odz-api/internal/features/bookmakers"
	"github.com/alvinmrema/odz-api/internal/features/health"
	"github.com/alvinmrema/odz-api/internal/features/purchases"
	"github.com/alvinmrema/odz-api/internal/features/social"
	"github.com/alvinmrema/odz-api/internal/features/tipsters"
	"github.com/alvinmrema/odz-api/internal/features/users"
	"github.com/alvinmrema/odz-api/internal/httpbase"
	"github.com/alvinmrema/odz-api/internal/routes"
	"go.uber.org/zap"
)

const version = "1.0.0"

//	@title			ODZ API
//	@description	API for Odz, a betting marketplace
//	@termsOfService	http://swagger.io/terms/

//	@contact.name	API Support
//	@contact.url	http://www.swagger.io/support
//	@contact.email	support@swagger.io

//	@license.name	Apache 2.0
//	@license.url	http://www.apache.org/licenses/LICENSE-2.0.html

// @BasePath					/api/v1
//
// @securityDefinitions.apikey	ApiKeyAuth
// @in							header
// @name						Authorization
// @description				Enter `Bearer <access_token>`. Obtain the access token from `/auth/otp/verify`, `/auth/register`, or `/auth/refresh`.
func main() {
	// Logger
	logger := zap.Must(zap.NewProduction()).Sugar()
	defer logger.Sync()

	// Load Config variables
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal(err)
	}

	validate := validator.New(validator.WithRequiredStructEnabled())
	base := httpbase.New(logger, validate)

	db, err := database.OpenPostgresDB(cfg.Database)
	if err != nil {
		logger.Fatal(err)
	}
	defer db.Close()

	healthService := health.NewService(version, cfg.Environment)
	healthHandler := health.NewHandler(base, healthService)

	bookmakersStore := bookmakers.NewPostgresStore(db)
	bookmakersService := bookmakers.NewService(bookmakersStore)
	bookmakersHandler := bookmakers.NewHandler(base, bookmakersService)

	authStore := auth.NewPostgresStore(db)
	authDispatcher := auth.NewLogOTPDispatcher(logger)
	emailVerificationSender := auth.NewLogEmailVerificationSender(logger)
	authService := auth.NewService(
		authStore,
		authDispatcher,
		emailVerificationSender,
		cfg.Auth.OTPHashSecret,
		cfg.Auth.SessionHashSecret,
		cfg.Auth.AccessTokenSecret,
		cfg.Auth.AccessTokenTTL,
		cfg.Auth.RefreshTokenTTL,
	)
	authHandler := auth.NewHandler(base, authService)

	usersStore := users.NewPostgresStore(db)
	usersService := users.NewService(usersStore)
	usersHandler := users.NewHandler(base, usersService, auth.RequireAccessToken(base, authService))

	tipstersStore := tipsters.NewPostgresStore(db)
	tipstersService := tipsters.NewService(tipstersStore)
	tipstersHandler := tipsters.NewHandler(base, tipstersService, auth.RequireAccessToken(base, authService))

	requireActiveTipster := func(next http.Handler) http.Handler {
		return auth.RequireAccessToken(base, authService)(tipsters.RequireActiveTipster(base, tipstersService)(next))
	}

	betslipsStore := betslips.NewPostgresStore(db)
	betslipsService := betslips.NewService(betslipsStore)
	betslipsHandler := betslips.NewHandler(base, betslipsService, requireActiveTipster, authService.AuthenticateAccessToken)

	purchasesStore := purchases.NewPostgresStore(db)
	purchasesProvider := purchases.NewTemboProvider(
		logger.Desugar().Sugar(),
		cfg.Payments.TemboBaseURL,
		cfg.Payments.TemboAccountID,
		cfg.Payments.TemboSecretKey,
		cfg.Payments.ProviderTimeout,
	)
	purchasesService := purchases.NewService(
		purchasesStore,
		purchasesProvider,
		cfg.Payments.Provider,
		cfg.Payments.Currency,
		cfg.Payments.RequestTTL,
		cfg.Payments.CallbackBaseURL,
		cfg.Payments.TemboWebhookVerificationKey,
		cfg.Payments.PlatformCommissionBPS,
	)
	purchasesReconciler := purchases.NewReconciler(
		logger,
		purchasesService,
		cfg.Payments.ReconciliationInterval,
		cfg.Payments.ReconciliationBatchSize,
	)
	purchasesHandler := purchases.NewHandler(base, purchasesService, auth.RequireAccessToken(base, authService))

	socialStore := social.NewPostgresStore(db)
	socialService := social.NewService(socialStore)
	socialHandler := social.NewHandler(
		base,
		socialService,
		auth.RequireAccessToken(base, authService),
		requireActiveTipster,
		authService.AuthenticateAccessToken,
	)

	adminAuthStore := adminauth.NewPostgresStore(db)
	adminAuthDispatcher := adminauth.NewLogLoginOTPDispatcher(logger)
	adminAuthService := adminauth.NewService(
		adminAuthStore,
		adminAuthDispatcher,
		cfg.AdminAuth.OTPHashSecret,
		cfg.AdminAuth.SessionHashSecret,
		cfg.AdminAuth.AccessTokenSecret,
		cfg.AdminAuth.AccessTokenTTL,
		cfg.AdminAuth.RefreshTokenTTL,
		cfg.AdminAuth.LoginChallengeTTL,
		cfg.AdminAuth.MaxPasswordAttempts,
	)
	adminAuthHandler := adminauth.NewHandler(base, adminAuthService)

	adminTipstersStore := admintipsters.NewPostgresStore(db)
	adminTipstersService := admintipsters.NewService(adminTipstersStore)
	adminTipstersHandler := admintipsters.NewHandler(base, adminTipstersService, adminauth.RequireAccessToken(base, adminAuthService))

	adminUsersStore := adminusers.NewPostgresStore(db)
	adminUsersService := adminusers.NewService(adminUsersStore)
	adminUsersHandler := adminusers.NewHandler(base, adminUsersService, adminauth.RequireAccessToken(base, adminAuthService))

	adminBookmakersStore := adminbookmakers.NewPostgresStore(db)
	adminBookmakersService := adminbookmakers.NewService(adminBookmakersStore)
	adminBookmakersHandler := adminbookmakers.NewHandler(base, adminBookmakersService, adminauth.RequireAccessToken(base, adminAuthService))

	adminBetslipsStore := adminbetslips.NewPostgresStore(db)
	adminBetslipsService := adminbetslips.NewService(adminBetslipsStore)
	adminBetslipsHandler := adminbetslips.NewHandler(base, adminBetslipsService, adminauth.RequireAccessToken(base, adminAuthService))

	adminPaymentsStore := adminpayments.NewPostgresStore(db)
	adminPaymentsService := adminpayments.NewService(adminPaymentsStore, purchasesService)
	adminPaymentsHandler := adminpayments.NewHandler(base, adminPaymentsService, adminauth.RequireAccessToken(base, adminAuthService))

	adminFinanceStore := adminfinance.NewPostgresStore(db)
	adminFinanceService := adminfinance.NewService(adminFinanceStore)
	adminFinanceHandler := adminfinance.NewHandler(base, adminFinanceService, adminauth.RequireAccessToken(base, adminAuthService))

	app := &application{
		config: *cfg,
		logger: logger,
		backgroundTasks: []func(ctx context.Context){
			purchasesReconciler.Start,
		},
		handler: routes.Mount(
			routes.Options{
				Version:     version,
				Environment: cfg.Environment,
				AdminRegistrars: []routes.Registrar{
					func(r chi.Router) { adminauth.RegisterRoutes(r, adminAuthHandler) },
					func(r chi.Router) { adminbetslips.RegisterRoutes(r, adminBetslipsHandler) },
					func(r chi.Router) { adminbookmakers.RegisterRoutes(r, adminBookmakersHandler) },
					func(r chi.Router) { adminfinance.RegisterRoutes(r, adminFinanceHandler) },
					func(r chi.Router) { adminpayments.RegisterRoutes(r, adminPaymentsHandler) },
					func(r chi.Router) { admintipsters.RegisterRoutes(r, adminTipstersHandler) },
					func(r chi.Router) { adminusers.RegisterRoutes(r, adminUsersHandler) },
				},
			},
			func(r chi.Router) { bookmakers.RegisterRoutes(r, bookmakersHandler) },
			func(r chi.Router) { betslips.RegisterRoutes(r, betslipsHandler) },
			func(r chi.Router) { health.RegisterRoutes(r, healthHandler) },
			func(r chi.Router) { auth.RegisterRoutes(r, authHandler) },
			func(r chi.Router) { purchases.RegisterRoutes(r, purchasesHandler) },
			func(r chi.Router) { social.RegisterRoutes(r, socialHandler) },
			func(r chi.Router) { tipsters.RegisterRoutes(r, tipstersHandler) },
			func(r chi.Router) { users.RegisterRoutes(r, usersHandler) },
		),
	}

	// Call app.serve() to start the server.
	err = app.serve()
	if err != nil {
		app.logger.Fatal(err)
	}
}
