package config

import (
	"os"
	"strconv"
)

type Config struct {
	Env                   string
	Port                  string
	PostgresURL           string
	RedisAddr             string
	RedisPassword         string
	RedisDB               int
	ClickHouseAddr        string
	ClickHouseUser        string
	ClickHousePassword    string
	ClickHouseDB          string
	JWTSecret             string
	TokenSecret           string
	RedpandaBrokers       string // Kafka/Redpanda broker list (comma-separated)
	BaseTrackURL          string
	S3Bucket              string
	S3Region              string
	S3AccessKey           string
	S3SecretKey           string
	S3Endpoint            string
}

func Load() *Config {
	port := getEnv("PORT", "8080")
	return &Config{
		Env:                   getEnv("APP_ENV", "development"),
		Port:                  port,
		PostgresURL:           getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/adserver?sslmode=disable"),
		RedisAddr:             getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:         getEnv("REDIS_PASSWORD", ""),
		RedisDB:               getEnvAsInt("REDIS_DB", 0),
		ClickHouseAddr:        getEnv("CLICKHOUSE_ADDR", "localhost:9000"),
		ClickHouseUser:        getEnv("CLICKHOUSE_USER", "default"),
		ClickHousePassword:    getEnv("CLICKHOUSE_PASSWORD", ""),
		ClickHouseDB:          getEnv("CLICKHOUSE_DB", "default"),
		JWTSecret:             getEnv("JWT_SECRET", "super-secret-jwt-key"),
		TokenSecret:           getEnv("TOKEN_SECRET", "super-secret-token-key-32bytes!!"), // Must be 32 bytes for AES-256
		RedpandaBrokers:       getEnv("REDPANDA_BROKERS", "localhost:9092"),
		BaseTrackURL:          getEnv("BASE_TRACK_URL", "http://localhost:"+port),
		S3Bucket:              getEnv("AWS_S3_BUCKET", "adserver-creatives"),
		S3Region:              getEnv("AWS_REGION", "us-east-1"),
		S3AccessKey:           getEnv("AWS_ACCESS_KEY_ID", ""),
		S3SecretKey:           getEnv("AWS_SECRET_ACCESS_KEY", ""),
		S3Endpoint:            getEnv("AWS_S3_ENDPOINT", ""),
	}
}

func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

func getEnvAsInt(name string, defaultVal int) int {
	valueStr := getEnv(name, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultVal
}
