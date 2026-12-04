package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/maxxpixels/go-monolith/pkg/fieldcrypto"
)

// AppConfig mirrors services/api/crates/core/src/config.rs 1:1 so existing .env files work unchanged.
type AppConfig struct {
	Env                string
	Host               string
	Port               int
	PublicBaseURL      string
	CORSAllowedOrigins []string

	// PostgreSQL (Primary + Optional Read Replica)
	DatabaseURL        string
	DatabaseReplicaURL string
	DBMaxConnections   int
	DBMinConnections   int
	DBConnectTimeout   time.Duration
	DBIdleTimeout      time.Duration

	// Redis
	RedisURL string

	// Portal authentication
	PortalTOTPEncryptionKey string
	DataFieldKeys           *fieldcrypto.Ring

	// JWT & Security
	JWTSecret            string
	JWTExpiration        time.Duration
	JWTRefreshExpiration time.Duration

	// Bunny.net
	BunnyStreamLibraryID    string
	BunnyStreamAPIKey       string
	BunnyStreamCDNHostname  string
	BunnyStreamTokenAuthKey string
	BunnyStorageZoneName    string
	BunnyStorageZonePass    string
	BunnyPullZoneDomain     string

	// Razorpay
	RazorpayKeyID         string
	RazorpayKeySecret     string
	RazorpayWebhookSecret string

	// Firebase / FCM
	FirebaseCredentialsPath string

	// SMTP / Email
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPass     string
	SMTPFrom     string
	SMTPFromName string

	// SMS / OTP
	SMSProvider     string
	MSG91AuthKey    string
	MSG91TemplateID string

	// Rate Limiting (from .env)
	DisableRateLimit          bool
	RateLimitGeneralPerMinute int64
	RateLimitAuthPerMinute    int64
	RateLimitPaymentPerMinute int64

	// Microservice upstream URLs (used by api-gateway)
	IdentityServiceURL     string
	CatalogServiceURL      string
	StreamingServiceURL    string
	CommerceServiceURL     string
	MonetizationServiceURL string
	PlatformServiceURL     string
	GamesServiceURL        string

	// Sentry / GlitchTip Error Tracking
	SentryDSN              string
	SentryEnvironment      string
	SentryRelease          string
	SentryTracesSampleRate float64
}

var current *AppConfig

// Load reads .env files and returns the application configuration.
func Load(defaultPort int) (*AppConfig, error) {
	_ = godotenv.Load()
	_ = godotenv.Load("../api/.env")
	_ = godotenv.Load("../../.env")

	var fieldKeys *fieldcrypto.Ring
	if file := strings.TrimSpace(os.Getenv("DB_FIELD_KEYRING_FILE")); file != "" {
		var err error
		fieldKeys, err = fieldcrypto.Load(file)
		if err != nil {
			return nil, fmt.Errorf("load database field keyring: %w", err)
		}
	}
	envMode := getEnv("GO_ENV", getEnv("RUST_ENV", "development"))
	host := getEnv("HOST", "0.0.0.0")
	port := getEnvInt("PORT", defaultPort)

	corsRaw := getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000,http://localhost:4200,http://localhost:5173,http://localhost:8080")
	var origins []string
	for _, o := range strings.Split(corsRaw, ",") {
		if t := strings.TrimSpace(o); t != "" {
			origins = append(origins, t)
		}
	}

	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))

	jwtSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if envMode != "test" && (len(jwtSecret) < 32 || strings.HasPrefix(jwtSecret, "CHANGE_ME_")) {
		return nil, fmt.Errorf("JWT_SECRET must contain at least 32 bytes")
	}

	cfg := &AppConfig{
		Env:                envMode,
		Host:               host,
		Port:               port,
		PublicBaseURL:      getEnv("PUBLIC_BASE_URL", "https://api.maxxpixels.com"),
		CORSAllowedOrigins: origins,

		DatabaseURL:        dbURL,
		DatabaseReplicaURL: os.Getenv("DATABASE_REPLICA_URL"),
		DBMaxConnections:   getEnvInt("DATABASE_MAX_CONNECTIONS", 50),
		DBMinConnections:   getEnvInt("DATABASE_MIN_CONNECTIONS", 10),
		DBConnectTimeout:   time.Duration(getEnvInt("DATABASE_CONNECT_TIMEOUT_SEC", 10)) * time.Second,
		DBIdleTimeout:      time.Duration(getEnvInt("DATABASE_IDLE_TIMEOUT_SEC", 300)) * time.Second,

		RedisURL: getEnv("REDIS_URL", "redis://localhost:6379/0"),

		PortalTOTPEncryptionKey: os.Getenv("PORTAL_TOTP_ENCRYPTION_KEY"),
		DataFieldKeys:           fieldKeys,

		JWTSecret:            jwtSecret,
		JWTExpiration:        time.Duration(getEnvInt("JWT_EXPIRATION_SECONDS", 86400)) * time.Second,
		JWTRefreshExpiration: time.Duration(getEnvInt("JWT_REFRESH_EXPIRATION_SECONDS", 2592000)) * time.Second,

		BunnyStreamLibraryID:    os.Getenv("BUNNY_STREAM_LIBRARY_ID"),
		BunnyStreamAPIKey:       os.Getenv("BUNNY_STREAM_API_KEY"),
		BunnyStreamCDNHostname:  os.Getenv("BUNNY_STREAM_CDN_HOSTNAME"),
		BunnyStreamTokenAuthKey: os.Getenv("BUNNY_STREAM_TOKEN_AUTH_KEY"),
		BunnyStorageZoneName:    os.Getenv("BUNNY_STORAGE_ZONE_NAME"),
		BunnyStorageZonePass:    os.Getenv("BUNNY_STORAGE_ZONE_PASSWORD"),
		BunnyPullZoneDomain:     os.Getenv("BUNNY_PULL_ZONE_DOMAIN"),

		RazorpayKeyID:         os.Getenv("RAZORPAY_KEY_ID"),
		RazorpayKeySecret:     os.Getenv("RAZORPAY_KEY_SECRET"),
		RazorpayWebhookSecret: os.Getenv("RAZORPAY_WEBHOOK_SECRET"),
		FirebaseCredentialsPath: func() string {
			for _, k := range []string{"FIREBASE_CREDENTIALS_PATH", "FCM_SERVICE_ACCOUNT_PATH", "GOOGLE_APPLICATION_CREDENTIALS"} {
				if v := os.Getenv(k); v != "" {
					return v
				}
			}
			return ""
		}(),

		SMTPHost:     getEnv("SMTP_HOST", os.Getenv("MAIL_HOST")),
		SMTPPort:     getEnvInt("SMTP_PORT", getEnvInt("MAIL_PORT", 587)),
		SMTPUser:     getEnv("SMTP_USER", os.Getenv("MAIL_USERNAME")),
		SMTPPass:     getEnv("SMTP_PASS", os.Getenv("MAIL_PASSWORD")),
		SMTPFrom:     getEnv("SMTP_FROM", getEnv("EMAIL_FROM", getEnv("MAIL_FROM_ADDRESS", os.Getenv("SMTP_USER")))),
		SMTPFromName: getEnv("SMTP_FROM_NAME", getEnv("MAIL_FROM_NAME", "MaxxPixels")),

		SMSProvider:     getEnv("SMS_PROVIDER", "MSG91"),
		MSG91AuthKey:    os.Getenv("MSG91_AUTH_KEY"),
		MSG91TemplateID: os.Getenv("MSG91_TEMPLATE_ID"),

		DisableRateLimit:          (envMode == "development" || envMode == "test") && strings.EqualFold(getEnv("DISABLE_RATE_LIMIT", "false"), "true"),
		RateLimitGeneralPerMinute: int64(getEnvInt("RATE_LIMIT_GENERAL_PER_MINUTE", 600)),
		RateLimitAuthPerMinute:    int64(getEnvInt("RATE_LIMIT_AUTH_PER_MINUTE", 30)),
		RateLimitPaymentPerMinute: int64(getEnvInt("RATE_LIMIT_PAYMENT_PER_MINUTE", 30)),

		IdentityServiceURL:     getEnv("IDENTITY_SERVICE_URL", "http://localhost:8081"),
		CatalogServiceURL:      getEnv("CATALOG_SERVICE_URL", "http://localhost:8082"),
		StreamingServiceURL:    getEnv("STREAMING_SERVICE_URL", "http://localhost:8083"),
		CommerceServiceURL:     getEnv("COMMERCE_SERVICE_URL", "http://localhost:8084"),
		MonetizationServiceURL: getEnv("MONETIZATION_SERVICE_URL", "http://localhost:8085"),
		PlatformServiceURL:     getEnv("PLATFORM_SERVICE_URL", "http://localhost:8086"),
		GamesServiceURL:        getEnv("GAMES_SERVICE_URL", "http://localhost:8090"),

		SentryDSN:         strings.TrimSpace(os.Getenv("SENTRY_DSN")),
		SentryEnvironment: getEnv("SENTRY_ENVIRONMENT", envMode),
		SentryRelease:     getEnv("SENTRY_RELEASE", "maxx-api@1.0.0"),
		SentryTracesSampleRate: func() float64 {
			if raw := strings.TrimSpace(os.Getenv("SENTRY_TRACES_SAMPLE_RATE")); raw != "" {
				if parsed, err := strconv.ParseFloat(raw, 64); err == nil && parsed >= 0 && parsed <= 1 {
					return parsed
				}
			}
			return 0.1
		}(),
	}

	current = cfg
	return cfg, nil
}

// GetConfig returns the loaded configuration.
func GetConfig() *AppConfig {
	if current == nil {
		panic("config not loaded")
	}
	return current
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			return parsed
		}
	}
	return fallback
}
