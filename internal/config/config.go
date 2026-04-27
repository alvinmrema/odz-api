package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Environment string
	Server      Server
	Auth        Auth
	AdminAuth   AdminAuth
	Payments    Payments
	Database    Database
}

type Server struct {
	Address             string
	Port                int
	ReadTimeout         time.Duration
	WriteTimeout        time.Duration
	IdleTimeout         time.Duration
	ShutdownGracePeriod time.Duration
}

type Database struct {
	DSN          string
	MaxOpenConns int
	MaxIdleConns int
	MaxIdleTime  time.Duration
}

type Auth struct {
	OTPHashSecret     string
	SessionHashSecret string
	AccessTokenSecret string
	AccessTokenTTL    time.Duration
	RefreshTokenTTL   time.Duration
}

type AdminAuth struct {
	OTPHashSecret       string
	SessionHashSecret   string
	AccessTokenSecret   string
	AccessTokenTTL      time.Duration
	RefreshTokenTTL     time.Duration
	LoginChallengeTTL   time.Duration
	MaxPasswordAttempts int
}

type Payments struct {
	Provider                    string
	Currency                    string
	RequestTTL                  time.Duration
	ProviderTimeout             time.Duration
	CallbackBaseURL             string
	ReconciliationInterval      time.Duration
	ReconciliationBatchSize     int
	PlatformCommissionBPS       int
	TemboBaseURL                string
	TemboAccountID              string
	TemboSecretKey              string
	TemboWebhookVerificationKey string
}

func Load() (*Config, error) {
	if err := loadDotEnv(); err != nil {
		return nil, err
	}

	env, err := getString("ENVIRONMENT", "development")
	if err != nil {
		return nil, err
	}

	port, err := getInt("PORT", 4000)
	if err != nil {
		return nil, err
	}

	addr, err := getString("ADDRESS", "0.0.0.0")
	if err != nil {
		return nil, err
	}

	readTimeout, err := getDuration("SERVER_READ_TIMEOUT", 10*time.Second)
	if err != nil {
		return nil, err
	}

	writeTimeout, err := getDuration("SERVER_WRITE_TIMEOUT", 30*time.Second)
	if err != nil {
		return nil, err
	}

	idleTimeout, err := getDuration("SERVER_IDLE_TIMEOUT", time.Minute)
	if err != nil {
		return nil, err
	}

	shutdownGracePeriod, err := getDuration("SERVER_SHUTDOWN_GRACE_PERIOD", 5*time.Second)
	if err != nil {
		return nil, err
	}

	otpHashSecret, err := getString("OTP_HASH_SECRET", "")
	if err != nil {
		return nil, err
	}

	if otpHashSecret == "" && (env == "development" || env == "test") {
		otpHashSecret = "dev-otp-secret"
	}

	sessionHashSecret, err := getString("SESSION_HASH_SECRET", "")
	if err != nil {
		return nil, err
	}

	if sessionHashSecret == "" && (env == "development" || env == "test") {
		sessionHashSecret = "dev-session-secret"
	}

	accessTokenSecret, err := getString("ACCESS_TOKEN_SECRET", "")
	if err != nil {
		return nil, err
	}

	if accessTokenSecret == "" && (env == "development" || env == "test") {
		accessTokenSecret = "dev-access-token-secret"
	}

	accessTokenTTL, err := getDuration("ACCESS_TOKEN_TTL", 10*time.Minute)
	if err != nil {
		return nil, err
	}

	refreshTokenTTL, err := getDuration("REFRESH_TOKEN_TTL", 24*time.Hour)
	if err != nil {
		return nil, err
	}

	adminOTPHashSecret, err := getString("ADMIN_OTP_HASH_SECRET", "")
	if err != nil {
		return nil, err
	}
	if adminOTPHashSecret == "" && (env == "development" || env == "test") {
		adminOTPHashSecret = "dev-admin-otp-secret"
	}

	adminSessionHashSecret, err := getString("ADMIN_SESSION_HASH_SECRET", "")
	if err != nil {
		return nil, err
	}
	if adminSessionHashSecret == "" && (env == "development" || env == "test") {
		adminSessionHashSecret = "dev-admin-session-secret"
	}

	adminAccessTokenSecret, err := getString("ADMIN_ACCESS_TOKEN_SECRET", "")
	if err != nil {
		return nil, err
	}
	if adminAccessTokenSecret == "" && (env == "development" || env == "test") {
		adminAccessTokenSecret = "dev-admin-access-token-secret"
	}

	adminAccessTokenTTL, err := getDuration("ADMIN_ACCESS_TOKEN_TTL", 5*time.Minute)
	if err != nil {
		return nil, err
	}

	adminRefreshTokenTTL, err := getDuration("ADMIN_REFRESH_TOKEN_TTL", 12*time.Hour)
	if err != nil {
		return nil, err
	}

	adminLoginChallengeTTL, err := getDuration("ADMIN_LOGIN_CHALLENGE_TTL", 10*time.Minute)
	if err != nil {
		return nil, err
	}

	adminMaxPasswordAttempts, err := getInt("ADMIN_MAX_PASSWORD_ATTEMPTS", 5)
	if err != nil {
		return nil, err
	}

	paymentsProvider, err := getString("PAYMENTS_PROVIDER", "temboplus")
	if err != nil {
		return nil, err
	}

	paymentsCurrency, err := getString("PAYMENTS_CURRENCY", "TZS")
	if err != nil {
		return nil, err
	}

	paymentRequestTTL, err := getDuration("PAYMENT_REQUEST_TTL", 10*time.Minute)
	if err != nil {
		return nil, err
	}

	paymentProviderTimeout, err := getDuration("PAYMENT_PROVIDER_TIMEOUT", 15*time.Second)
	if err != nil {
		return nil, err
	}

	paymentCallbackBaseURL, err := getString("PAYMENT_CALLBACK_BASE_URL", "http://localhost:4000")
	if err != nil {
		return nil, err
	}

	paymentReconciliationInterval, err := getDuration("PAYMENT_RECONCILIATION_INTERVAL", 2*time.Minute)
	if err != nil {
		return nil, err
	}

	paymentReconciliationBatchSize, err := getInt("PAYMENT_RECONCILIATION_BATCH_SIZE", 50)
	if err != nil {
		return nil, err
	}

	paymentPlatformCommissionBPS, err := getInt("PAYMENT_PLATFORM_COMMISSION_BPS", 2000)
	if err != nil {
		return nil, err
	}

	temboBaseURL, err := getString("TEMBO_BASE_URL", "")
	if err != nil {
		return nil, err
	}

	temboAccountID, err := getString("TEMBO_ACCOUNT_ID", "")
	if err != nil {
		return nil, err
	}

	temboSecretKey, err := getString("TEMBO_SECRET_KEY", "")
	if err != nil {
		return nil, err
	}

	temboWebhookVerificationKey, err := getString("TEMBO_WEBHOOK_VERIFICATION_KEY", "")
	if err != nil {
		return nil, err
	}

	dsn, err := getRequiredString("DATABASE_URL")
	if err != nil {
		return nil, err
	}

	maxOpenConns, err := getInt("DATABASE_MAX_OPEN_CONNECTIONS", 25)
	if err != nil {
		return nil, err
	}

	maxIdleConns, err := getInt("DATABASE_MAX_IDLE_CONNECTIONS", 25)
	if err != nil {
		return nil, err
	}

	maxIdleTime, err := getDuration("DATABASE_MAX_IDLE_TIME", 15*time.Minute)
	if err != nil {
		return nil, err
	}

	config := &Config{
		Environment: env,
		Server: Server{
			Address:             addr,
			Port:                port,
			ReadTimeout:         readTimeout,
			WriteTimeout:        writeTimeout,
			IdleTimeout:         idleTimeout,
			ShutdownGracePeriod: shutdownGracePeriod,
		},
		Auth: Auth{
			OTPHashSecret:     otpHashSecret,
			SessionHashSecret: sessionHashSecret,
			AccessTokenSecret: accessTokenSecret,
			AccessTokenTTL:    accessTokenTTL,
			RefreshTokenTTL:   refreshTokenTTL,
		},
		AdminAuth: AdminAuth{
			OTPHashSecret:       adminOTPHashSecret,
			SessionHashSecret:   adminSessionHashSecret,
			AccessTokenSecret:   adminAccessTokenSecret,
			AccessTokenTTL:      adminAccessTokenTTL,
			RefreshTokenTTL:     adminRefreshTokenTTL,
			LoginChallengeTTL:   adminLoginChallengeTTL,
			MaxPasswordAttempts: adminMaxPasswordAttempts,
		},
		Payments: Payments{
			Provider:                    paymentsProvider,
			Currency:                    paymentsCurrency,
			RequestTTL:                  paymentRequestTTL,
			ProviderTimeout:             paymentProviderTimeout,
			CallbackBaseURL:             paymentCallbackBaseURL,
			ReconciliationInterval:      paymentReconciliationInterval,
			ReconciliationBatchSize:     paymentReconciliationBatchSize,
			PlatformCommissionBPS:       paymentPlatformCommissionBPS,
			TemboBaseURL:                temboBaseURL,
			TemboAccountID:              temboAccountID,
			TemboSecretKey:              temboSecretKey,
			TemboWebhookVerificationKey: temboWebhookVerificationKey,
		},
		Database: Database{
			DSN:          dsn,
			MaxOpenConns: maxOpenConns,
			MaxIdleConns: maxIdleConns,
			MaxIdleTime:  maxIdleTime,
		},
	}

	if err := config.Validate(); err != nil {
		return nil, err
	}

	return config, nil
}

func (c Config) Validate() error {
	validEnvironments := map[string]struct{}{
		"development": {},
		"staging":     {},
		"production":  {},
		"test":        {},
	}

	if _, ok := validEnvironments[c.Environment]; !ok {
		return fmt.Errorf("invalid ENVIRONMENT %q", c.Environment)
	}

	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("PORT must be between 1 and 65535")
	}

	if c.Server.ReadTimeout <= 0 {
		return fmt.Errorf("SERVER_READ_TIMEOUT must be greater than zero")
	}

	if c.Server.WriteTimeout <= 0 {
		return fmt.Errorf("SERVER_WRITE_TIMEOUT must be greater than zero")
	}

	if c.Server.IdleTimeout <= 0 {
		return fmt.Errorf("SERVER_IDLE_TIMEOUT must be greater than zero")
	}

	if c.Server.ShutdownGracePeriod <= 0 {
		return fmt.Errorf("SERVER_SHUTDOWN_GRACE_PERIOD must be greater than zero")
	}

	if c.Database.DSN == "" {
		return fmt.Errorf("DATABASE_URL must not be empty")
	}

	if c.Database.MaxOpenConns <= 0 {
		return fmt.Errorf("DATABASE_MAX_OPEN_CONNECTIONS must be greater than zero")
	}

	if c.Database.MaxIdleConns < 0 {
		return fmt.Errorf("DATABASE_MAX_IDLE_CONNECTIONS must be zero or greater")
	}

	if c.Database.MaxIdleTime <= 0 {
		return fmt.Errorf("DATABASE_MAX_IDLE_TIME must be greater than zero")
	}

	if c.Environment != "development" && c.Environment != "test" && c.Auth.OTPHashSecret == "" {
		return fmt.Errorf("OTP_HASH_SECRET must not be empty outside development/test")
	}

	if c.Environment != "development" && c.Environment != "test" && c.Auth.SessionHashSecret == "" {
		return fmt.Errorf("SESSION_HASH_SECRET must not be empty outside development/test")
	}

	if c.Environment != "development" && c.Environment != "test" && c.Auth.AccessTokenSecret == "" {
		return fmt.Errorf("ACCESS_TOKEN_SECRET must not be empty outside development/test")
	}

	if c.Environment != "development" && c.Environment != "test" && c.AdminAuth.OTPHashSecret == "" {
		return fmt.Errorf("ADMIN_OTP_HASH_SECRET must not be empty outside development/test")
	}

	if c.Environment != "development" && c.Environment != "test" && c.AdminAuth.SessionHashSecret == "" {
		return fmt.Errorf("ADMIN_SESSION_HASH_SECRET must not be empty outside development/test")
	}

	if c.Environment != "development" && c.Environment != "test" && c.AdminAuth.AccessTokenSecret == "" {
		return fmt.Errorf("ADMIN_ACCESS_TOKEN_SECRET must not be empty outside development/test")
	}

	if c.Auth.AccessTokenTTL <= 0 {
		return fmt.Errorf("ACCESS_TOKEN_TTL must be greater than zero")
	}

	if c.Auth.RefreshTokenTTL <= 0 {
		return fmt.Errorf("REFRESH_TOKEN_TTL must be greater than zero")
	}

	if c.AdminAuth.AccessTokenTTL <= 0 {
		return fmt.Errorf("ADMIN_ACCESS_TOKEN_TTL must be greater than zero")
	}

	if c.AdminAuth.RefreshTokenTTL <= 0 {
		return fmt.Errorf("ADMIN_REFRESH_TOKEN_TTL must be greater than zero")
	}

	if c.AdminAuth.LoginChallengeTTL <= 0 {
		return fmt.Errorf("ADMIN_LOGIN_CHALLENGE_TTL must be greater than zero")
	}

	if c.AdminAuth.MaxPasswordAttempts <= 0 {
		return fmt.Errorf("ADMIN_MAX_PASSWORD_ATTEMPTS must be greater than zero")
	}

	if c.Payments.Provider == "" {
		return fmt.Errorf("PAYMENTS_PROVIDER must not be empty")
	}

	if c.Payments.Currency == "" {
		return fmt.Errorf("PAYMENTS_CURRENCY must not be empty")
	}

	if c.Payments.RequestTTL <= 0 {
		return fmt.Errorf("PAYMENT_REQUEST_TTL must be greater than zero")
	}

	if c.Payments.ProviderTimeout <= 0 {
		return fmt.Errorf("PAYMENT_PROVIDER_TIMEOUT must be greater than zero")
	}

	if c.Payments.ReconciliationInterval <= 0 {
		return fmt.Errorf("PAYMENT_RECONCILIATION_INTERVAL must be greater than zero")
	}

	if c.Payments.ReconciliationBatchSize <= 0 {
		return fmt.Errorf("PAYMENT_RECONCILIATION_BATCH_SIZE must be greater than zero")
	}

	if c.Payments.PlatformCommissionBPS < 0 || c.Payments.PlatformCommissionBPS > 10000 {
		return fmt.Errorf("PAYMENT_PLATFORM_COMMISSION_BPS must be between 0 and 10000")
	}

	return nil
}

func (c Config) ServerAddress() string {
	return fmt.Sprintf("%s:%d", c.Server.Address, c.Server.Port)
}

func loadDotEnv() error {
	err := godotenv.Load()
	if err == nil || os.IsNotExist(err) {
		return nil
	}

	return err
}

func getRequiredString(key string) (string, error) {
	val, ok := os.LookupEnv(key)
	if !ok {
		return "", fmt.Errorf("required environment variable %s is not set", key)
	}

	val = strings.TrimSpace(val)
	if val == "" {
		return "", fmt.Errorf("required environment variable %s is empty", key)
	}

	return val, nil
}

func getString(key, fallback string) (string, error) {
	val, ok := os.LookupEnv(key)
	if !ok {
		return fallback, nil
	}

	val = strings.TrimSpace(val)
	if val == "" {
		return fallback, nil
	}

	return val, nil
}

func getInt(key string, fallback int) (int, error) {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(strings.TrimSpace(val))
	if err != nil {
		return 0, fmt.Errorf("invalid integer value for %s: %w", key, err)
	}

	return parsed, nil
}

func getDuration(key string, fallback time.Duration) (time.Duration, error) {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback, nil
	}

	parsed, err := time.ParseDuration(strings.TrimSpace(val))
	if err != nil {
		return 0, fmt.Errorf("invalid duration value for %s: %w", key, err)
	}

	return parsed, nil
}
