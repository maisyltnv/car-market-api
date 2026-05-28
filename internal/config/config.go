package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds application configuration loaded from environment.
type Config struct {
	Port         string
	GinMode      string
	DatabaseURL  string
	JWTSecret    string
	JWTExpiry    time.Duration
	UploadDir    string
	MaxUploadMB  int64
}

// Load reads .env and environment variables.
func Load() (*Config, error) {
	_ = godotenv.Load()

	expiryH, _ := strconv.Atoi(getEnv("JWT_EXPIRY_HOURS", "72"))
	maxMB, _ := strconv.Atoi(getEnv("MAX_UPLOAD_MB", "10"))

	cfg := &Config{
		Port:        getEnv("PORT", "8080"),
		GinMode:     getEnv("GIN_MODE", "debug"),
		JWTSecret:   getEnv("JWT_SECRET", "dev-secret-change-in-production"),
		JWTExpiry:   time.Duration(expiryH) * time.Hour,
		UploadDir:   getEnv("UPLOAD_DIR", "./uploads"),
		MaxUploadMB: int64(maxMB),
	}

	cfg.DatabaseURL = buildDSN()
	return cfg, nil
}

func buildDSN() string {
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		return dsn
	}
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "carmarket")
	pass := getEnv("DB_PASSWORD", "carmarket_secret")
	name := getEnv("DB_NAME", "carmarket")
	ssl := getEnv("DB_SSLMODE", "disable")
	return "host=" + host + " user=" + user + " password=" + pass +
		" dbname=" + name + " port=" + port + " sslmode=" + ssl + " TimeZone=UTC"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
