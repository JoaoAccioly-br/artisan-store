package config

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

const defaultDevJWTSecret = "change-me-access-secret-min-32-chars-dev-only"
const defaultDevPixWebhookSecret = "change-me-pix-webhook-secret"

// StorageDriver identifica o backend de armazenamento de arquivos configurado.
const (
	StorageDriverLocal = "local"
	StorageDriverS3    = "s3"
)

// PaymentProvider identifica o provedor de pagamentos Pix configurado.
const (
	PaymentProviderFake = "fake"
	PaymentProviderPix  = "pix"
)

const defaultLocalStoragePublicURL = "http://localhost:8080/uploads"

// Config agrupa todas as configurações da aplicação carregadas via variáveis de ambiente.
type Config struct {
	AppEnv                        string        `env:"APP_ENV" envDefault:"development"`
	Host                          string        `env:"API_HOST" envDefault:"0.0.0.0"`
	Port                          int           `env:"API_PORT" envDefault:"8080"`
	LogLevel                      string        `env:"LOG_LEVEL" envDefault:"info"`
	DatabaseURL                   string        `env:"DATABASE_URL,required"`
	AutoMigrate                   bool          `env:"AUTO_MIGRATE" envDefault:"true"`
	AllowedOrigins                []string      `env:"CORS_ALLOWED_ORIGINS" envSeparator:"," envDefault:"http://localhost:3000,http://localhost:5173,wails://wails"`
	TrustedProxies                []string      `env:"TRUSTED_PROXIES" envSeparator:","`
	RateLimitRPM                  int           `env:"RATE_LIMIT_RPM" envDefault:"120"`
	AuthRateLimitRPM              int           `env:"AUTH_RATE_LIMIT_RPM" envDefault:"15"`
	PublicOrderRateLimitRPM       int           `env:"PUBLIC_ORDER_RATE_LIMIT_RPM" envDefault:"20"`
	ReadTimeout                   time.Duration `env:"HTTP_READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout                  time.Duration `env:"HTTP_WRITE_TIMEOUT" envDefault:"30s"`
	IdleTimeout                   time.Duration `env:"HTTP_IDLE_TIMEOUT" envDefault:"60s"`
	JWTAccessSecret               string        `env:"JWT_ACCESS_SECRET" envDefault:"change-me-access-secret-min-32-chars-dev-only"`
	JWTAccessTTL                  time.Duration `env:"JWT_ACCESS_TTL" envDefault:"15m"`
	JWTRefreshTTL                 time.Duration `env:"JWT_REFRESH_TTL" envDefault:"168h"`
	SeedAdminName                 string        `env:"SEED_ADMIN_NAME" envDefault:"Administrador"`
	SeedAdminEmail                string        `env:"SEED_ADMIN_EMAIL" envDefault:""`
	SeedAdminPassword             string        `env:"SEED_ADMIN_PASSWORD" envDefault:""`
	StorageDriver                 string        `env:"STORAGE_DRIVER" envDefault:"local"`
	StorageLocalDir               string        `env:"STORAGE_LOCAL_DIR" envDefault:"./uploads"`
	StoragePublicURL              string        `env:"STORAGE_PUBLIC_URL" envDefault:""`
	StorageMaxUploadBytes         int64         `env:"STORAGE_MAX_UPLOAD_BYTES" envDefault:"5242880"`
	StorageS3Endpoint             string        `env:"STORAGE_S3_ENDPOINT" envDefault:""`
	StorageS3Region               string        `env:"STORAGE_S3_REGION" envDefault:"us-east-1"`
	StorageS3Bucket               string        `env:"STORAGE_S3_BUCKET" envDefault:""`
	StorageS3AccessKey            string        `env:"STORAGE_S3_ACCESS_KEY" envDefault:""`
	StorageS3SecretKey            string        `env:"STORAGE_S3_SECRET_KEY" envDefault:""`
	StorageS3UsePathStyle         bool          `env:"STORAGE_S3_USE_PATH_STYLE" envDefault:"false"`
	PixReservationTTL             time.Duration `env:"PIX_RESERVATION_TTL" envDefault:"15m"`
	ReservationExpirationInterval time.Duration `env:"RESERVATION_EXPIRATION_INTERVAL" envDefault:"30s"`
	PaymentProvider               string        `env:"PAYMENT_PROVIDER" envDefault:"fake"`
	PixWebhookSecret              string        `env:"PIX_WEBHOOK_SECRET" envDefault:""`
	PixKey                        string        `env:"PIX_KEY" envDefault:""`
	PixMerchantName               string        `env:"PIX_MERCHANT_NAME" envDefault:"Artisan Store"`
	PixMerchantCity               string        `env:"PIX_MERCHANT_CITY" envDefault:"Sao Paulo"`
	PixGatewayBaseURL             string        `env:"PIX_GATEWAY_BASE_URL" envDefault:""`
	PixGatewayAPIKey              string        `env:"PIX_GATEWAY_API_KEY" envDefault:""`
	PixGatewayTimeout             time.Duration `env:"PIX_GATEWAY_TIMEOUT" envDefault:"10s"`
	SSEHeartbeatInterval          time.Duration `env:"SSE_HEARTBEAT_INTERVAL" envDefault:"15s"`
	SSEClientBufferSize           int           `env:"SSE_CLIENT_BUFFER_SIZE" envDefault:"64"`
	MetricsEnabled                bool          `env:"METRICS_ENABLED" envDefault:"true"`
	MetricsAuthToken              string        `env:"METRICS_AUTH_TOKEN" envDefault:""`
}

// Address retorna o endereço host:port no formato aceito por http.Server.
func (c Config) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// IsProduction indica se a aplicação está rodando em ambiente produtivo.
func (c Config) IsProduction() bool {
	return strings.EqualFold(c.AppEnv, "production") || strings.EqualFold(c.AppEnv, "prod")
}

// IsDevelopmentOrTest indica se o ambiente atual é de desenvolvimento local ou testes automatizados.
func (c Config) IsDevelopmentOrTest() bool {
	return strings.EqualFold(c.AppEnv, "development") || strings.EqualFold(c.AppEnv, "test")
}

// LogValue redige campos sensíveis para evitar vazamento acidental em logs estruturados.
func (c Config) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("app_env", c.AppEnv),
		slog.String("addr", c.Address()),
		slog.String("log_level", c.LogLevel),
		slog.String("database_url", "[REDACTED]"),
		slog.Bool("auto_migrate", c.AutoMigrate),
		slog.Int("rate_limit_rpm", c.RateLimitRPM),
		slog.Int("auth_rate_limit_rpm", c.AuthRateLimitRPM),
		slog.Int("public_order_rate_limit_rpm", c.PublicOrderRateLimitRPM),
		slog.String("jwt_access_secret", "[REDACTED]"),
		slog.String("seed_admin_password", "[REDACTED]"),
		slog.String("storage_driver", c.StorageDriver),
		slog.String("storage_s3_access_key", "[REDACTED]"),
		slog.String("storage_s3_secret_key", "[REDACTED]"),
		slog.Duration("pix_reservation_ttl", c.PixReservationTTL),
		slog.Duration("reservation_expiration_interval", c.ReservationExpirationInterval),
		slog.String("payment_provider", c.PaymentProvider),
		slog.String("pix_webhook_secret", "[REDACTED]"),
		slog.String("pix_key", "[REDACTED]"),
		slog.String("pix_gateway_api_key", "[REDACTED]"),
		slog.Duration("pix_gateway_timeout", c.PixGatewayTimeout),
		slog.Duration("sse_heartbeat_interval", c.SSEHeartbeatInterval),
		slog.Int("sse_client_buffer_size", c.SSEClientBufferSize),
		slog.Bool("metrics_enabled", c.MetricsEnabled),
		slog.String("metrics_auth_token", "[REDACTED]"),
	)
}

// Load lê arquivos .env locais (fora de produção) e faz o parse/validação das variáveis de ambiente.
func Load() (*Config, error) {
	rawEnv := strings.TrimSpace(os.Getenv("APP_ENV"))
	if !strings.EqualFold(rawEnv, "production") && !strings.EqualFold(rawEnv, "prod") {
		// Em desenvolvimento o .env pode estar na raiz do monorepo ou dentro de api/.
		for _, path := range []string{".env", "../.env"} {
			if err := godotenv.Load(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return nil, fmt.Errorf("load %s: %w", path, err)
			}
		}
	}

	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return nil, fmt.Errorf("parse environment config: %w", err)
	}

	cfg.AppEnv = strings.TrimSpace(cfg.AppEnv)
	cfg.JWTAccessSecret = strings.TrimSpace(cfg.JWTAccessSecret)
	cfg.StoragePublicURL = strings.TrimSpace(cfg.StoragePublicURL)
	cfg.MetricsAuthToken = strings.TrimSpace(cfg.MetricsAuthToken)

	if cfg.Port <= 0 || cfg.Port > 65535 {
		return nil, fmt.Errorf("invalid API_PORT: %d", cfg.Port)
	}

	if cfg.RateLimitRPM <= 0 {
		return nil, fmt.Errorf("invalid RATE_LIMIT_RPM: %d", cfg.RateLimitRPM)
	}
	if cfg.AuthRateLimitRPM <= 0 {
		return nil, fmt.Errorf("invalid AUTH_RATE_LIMIT_RPM: %d", cfg.AuthRateLimitRPM)
	}
	if cfg.PublicOrderRateLimitRPM <= 0 {
		return nil, fmt.Errorf("invalid PUBLIC_ORDER_RATE_LIMIT_RPM: %d", cfg.PublicOrderRateLimitRPM)
	}
	if cfg.ReadTimeout <= 0 {
		return nil, fmt.Errorf("invalid HTTP_READ_TIMEOUT: %s", cfg.ReadTimeout)
	}
	if cfg.WriteTimeout <= 0 {
		return nil, fmt.Errorf("invalid HTTP_WRITE_TIMEOUT: %s", cfg.WriteTimeout)
	}
	if cfg.IdleTimeout <= 0 {
		return nil, fmt.Errorf("invalid HTTP_IDLE_TIMEOUT: %s", cfg.IdleTimeout)
	}

	if len(cfg.JWTAccessSecret) < 32 {
		return nil, fmt.Errorf("invalid JWT_ACCESS_SECRET: must be at least 32 characters")
	}
	if !cfg.IsDevelopmentOrTest() && cfg.JWTAccessSecret == defaultDevJWTSecret {
		return nil, fmt.Errorf("invalid JWT_ACCESS_SECRET: default development secret cannot be used outside development/test")
	}

	if cfg.JWTAccessTTL <= 0 {
		return nil, fmt.Errorf("invalid JWT_ACCESS_TTL: %s", cfg.JWTAccessTTL)
	}
	if cfg.JWTRefreshTTL <= 0 {
		return nil, fmt.Errorf("invalid JWT_REFRESH_TTL: %s", cfg.JWTRefreshTTL)
	}

	cleanOrigins, err := validateAllowedOrigins(cfg.AllowedOrigins, cfg.IsProduction())
	if err != nil {
		return nil, err
	}
	cfg.AllowedOrigins = cleanOrigins

	cleanProxies, err := validateTrustedProxies(cfg.TrustedProxies)
	if err != nil {
		return nil, err
	}
	cfg.TrustedProxies = cleanProxies

	if cfg.IsProduction() {
		if err := validateProductionDatabaseURL(cfg.DatabaseURL); err != nil {
			return nil, err
		}
	}

	if cfg.StorageMaxUploadBytes <= 0 {
		return nil, fmt.Errorf("invalid STORAGE_MAX_UPLOAD_BYTES: %d", cfg.StorageMaxUploadBytes)
	}

	cfg.StorageDriver = strings.ToLower(strings.TrimSpace(cfg.StorageDriver))
	switch cfg.StorageDriver {
	case StorageDriverLocal:
		if strings.TrimSpace(cfg.StorageLocalDir) == "" {
			return nil, fmt.Errorf("invalid STORAGE_LOCAL_DIR: must not be empty")
		}
		if cfg.StoragePublicURL == "" {
			cfg.StoragePublicURL = defaultLocalStoragePublicURL
		}
		if cfg.IsProduction() && isLocalhostURL(cfg.StoragePublicURL) {
			return nil, fmt.Errorf("invalid STORAGE_PUBLIC_URL: localhost URL cannot be used in production")
		}
	case StorageDriverS3:
		if strings.TrimSpace(cfg.StorageS3Bucket) == "" {
			return nil, fmt.Errorf("invalid STORAGE_S3_BUCKET: required when STORAGE_DRIVER=s3")
		}
		if strings.TrimSpace(cfg.StorageS3Region) == "" {
			return nil, fmt.Errorf("invalid STORAGE_S3_REGION: required when STORAGE_DRIVER=s3")
		}
		hasAccess := strings.TrimSpace(cfg.StorageS3AccessKey) != ""
		hasSecret := strings.TrimSpace(cfg.StorageS3SecretKey) != ""
		if hasAccess != hasSecret {
			return nil, fmt.Errorf("invalid STORAGE_S3 credentials: provide both access key and secret key, or omit both to use the default IAM credential chain")
		}
		if cfg.IsProduction() {
			if ep := strings.TrimSpace(cfg.StorageS3Endpoint); ep != "" && strings.HasPrefix(strings.ToLower(ep), "http://") {
				return nil, fmt.Errorf("invalid STORAGE_S3_ENDPOINT: plaintext http:// endpoint is not allowed in production")
			}
			if cfg.StoragePublicURL != "" && isLocalhostURL(cfg.StoragePublicURL) {
				return nil, fmt.Errorf("invalid STORAGE_PUBLIC_URL: localhost URL cannot be used in production")
			}
		}
	default:
		return nil, fmt.Errorf("invalid STORAGE_DRIVER %q: must be local or s3", cfg.StorageDriver)
	}

	if cfg.PixReservationTTL <= 0 {
		return nil, fmt.Errorf("invalid PIX_RESERVATION_TTL: %s", cfg.PixReservationTTL)
	}
	if cfg.ReservationExpirationInterval <= 0 {
		return nil, fmt.Errorf("invalid RESERVATION_EXPIRATION_INTERVAL: %s", cfg.ReservationExpirationInterval)
	}

	cfg.PaymentProvider = strings.ToLower(strings.TrimSpace(cfg.PaymentProvider))
	cfg.PixWebhookSecret = strings.TrimSpace(cfg.PixWebhookSecret)
	cfg.PixKey = strings.TrimSpace(cfg.PixKey)
	cfg.PixMerchantName = strings.TrimSpace(cfg.PixMerchantName)
	cfg.PixMerchantCity = strings.TrimSpace(cfg.PixMerchantCity)
	cfg.PixGatewayBaseURL = strings.TrimSpace(cfg.PixGatewayBaseURL)
	cfg.PixGatewayAPIKey = strings.TrimSpace(cfg.PixGatewayAPIKey)

	if cfg.PixGatewayTimeout <= 0 {
		return nil, fmt.Errorf("invalid PIX_GATEWAY_TIMEOUT: %s", cfg.PixGatewayTimeout)
	}
	if !cfg.IsDevelopmentOrTest() && cfg.PixWebhookSecret == defaultDevPixWebhookSecret {
		return nil, fmt.Errorf("invalid PIX_WEBHOOK_SECRET: default development secret cannot be used outside development/test")
	}

	switch cfg.PaymentProvider {
	case PaymentProviderFake:
	case PaymentProviderPix:
		if cfg.PixWebhookSecret == "" {
			return nil, fmt.Errorf("invalid PIX_WEBHOOK_SECRET: required when PAYMENT_PROVIDER=pix")
		}
		if cfg.PixKey == "" {
			return nil, fmt.Errorf("invalid PIX_KEY: required when PAYMENT_PROVIDER=pix")
		}
		if cfg.PixMerchantName == "" {
			return nil, fmt.Errorf("invalid PIX_MERCHANT_NAME: required when PAYMENT_PROVIDER=pix")
		}
		if cfg.PixMerchantCity == "" {
			return nil, fmt.Errorf("invalid PIX_MERCHANT_CITY: required when PAYMENT_PROVIDER=pix")
		}
		if cfg.PixGatewayBaseURL == "" {
			return nil, fmt.Errorf("invalid PIX_GATEWAY_BASE_URL: required when PAYMENT_PROVIDER=pix")
		}
		if cfg.PixGatewayAPIKey == "" {
			return nil, fmt.Errorf("invalid PIX_GATEWAY_API_KEY: required when PAYMENT_PROVIDER=pix")
		}
		if cfg.IsProduction() {
			if strings.HasPrefix(strings.ToLower(cfg.PixGatewayBaseURL), "http://") {
				return nil, fmt.Errorf("invalid PIX_GATEWAY_BASE_URL: plaintext http:// URL is not allowed in production")
			}
			if isLocalhostURL(cfg.PixGatewayBaseURL) {
				return nil, fmt.Errorf("invalid PIX_GATEWAY_BASE_URL: localhost URL cannot be used in production")
			}
		}
	default:
		return nil, fmt.Errorf("invalid PAYMENT_PROVIDER %q: must be fake or pix", cfg.PaymentProvider)
	}

	if cfg.SSEHeartbeatInterval <= 0 {
		return nil, fmt.Errorf("invalid SSE_HEARTBEAT_INTERVAL: %s", cfg.SSEHeartbeatInterval)
	}
	if cfg.SSEClientBufferSize <= 0 {
		return nil, fmt.Errorf("invalid SSE_CLIENT_BUFFER_SIZE: %d", cfg.SSEClientBufferSize)
	}

	return &cfg, nil
}

func validateAllowedOrigins(raw []string, isProduction bool) ([]string, error) {
	cleaned := make([]string, 0, len(raw))
	for _, entry := range raw {
		origin := strings.TrimSpace(entry)
		if origin == "" {
			continue
		}
		if origin == "*" {
			return nil, fmt.Errorf("invalid CORS_ALLOWED_ORIGINS: wildcard '*' is not allowed")
		}
		if isProduction && isLocalhostURL(origin) {
			return nil, fmt.Errorf("invalid CORS_ALLOWED_ORIGINS: localhost origin %q is not allowed in production", origin)
		}
		cleaned = append(cleaned, origin)
	}
	if len(cleaned) == 0 {
		return nil, fmt.Errorf("invalid CORS_ALLOWED_ORIGINS: at least one allowed origin is required")
	}
	return cleaned, nil
}

func validateTrustedProxies(raw []string) ([]string, error) {
	cleaned := make([]string, 0, len(raw))
	for _, entry := range raw {
		val := strings.TrimSpace(entry)
		if val == "" {
			continue
		}
		if strings.Contains(val, "/") {
			if _, err := netip.ParsePrefix(val); err != nil {
				return nil, fmt.Errorf("invalid TRUSTED_PROXIES entry %q: %w", val, err)
			}
		} else {
			if _, err := netip.ParseAddr(val); err != nil {
				return nil, fmt.Errorf("invalid TRUSTED_PROXIES entry %q: %w", val, err)
			}
		}
		cleaned = append(cleaned, val)
	}
	return cleaned, nil
}

func validateProductionDatabaseURL(rawURL string) error {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return fmt.Errorf("invalid DATABASE_URL: %w", err)
	}
	sslMode := strings.ToLower(strings.TrimSpace(parsed.Query().Get("sslmode")))
	if sslMode == "disable" {
		return fmt.Errorf("invalid DATABASE_URL: sslmode=disable is not allowed in production")
	}
	return nil
}

func isLocalhostURL(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}
