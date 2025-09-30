package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv   string
	AppPort  string
	DatabaseURL string

	JWTSecret string
	JWTIssuer string
	JWTTTLMin int
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func Load() (*Config, error) {
	_ = godotenv.Load(".env")

	ttl, _ := strconv.Atoi(getenv("JWT_TTL_MIN", "60"))

	return &Config{
		AppEnv:     getenv("APP_ENV", "development"),
		AppPort:    getenv("APP_PORT", "8080"),
		DatabaseURL: getenv("DATABASE_URL", ""),
		JWTSecret:  getenv("JWT_SECRET", "dev"),
		JWTIssuer:  getenv("JWT_ISSUER", "ecom-api"),
		JWTTTLMin:  ttl,
	}, nil
}
