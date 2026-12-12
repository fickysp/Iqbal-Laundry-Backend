package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv               string
	AppPort              string
	DBHost               string
	DBUser               string
	DBPassword           string
	DBPort               string
	DBName               string
	DBSslmode            string
	DBTz                 string
	DatabaseURL          string
	JWTSecret            string
	RefreshSecret        string
	SupabaseURL          string
	SupabaseKey          string
	SupabaseBucket       string
	FrontendURL          string
	MidtransServerKey    string
	MidtransClientKey    string
	MidtransIsProduction bool
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		slog.Warn("File .env not found, using system environment variables")
	}

	return &Config{
		AppEnv:               getEnv("APP_ENV", "development"),
		AppPort:              getEnv("APP_PORT", "8080"),
		DBHost:               getEnv("DB_HOST", "localhost"),
		DBUser:               getEnv("DB_USER", "postgres"),
		DBPassword:           getEnvOrPanic("DB_PASSWORD"),
		DBPort:               getEnv("DB_PORT", "5432"),
		DBSslmode:            getEnv("DB_SSLMODE", "disable"),
		DBName:               getEnv("DB_NAME", "db-iqbal-laundry"),
		DBTz:                 getEnv("DB_TIMEZONE", "Asia/Jakarta"),
		DatabaseURL:          getEnvOrPanic("DATABASE_URL"),
		JWTSecret:            getEnvOrPanic("JWT_SECRET"),
		RefreshSecret:        getEnvOrPanic("REFRESH_SECRET"),
		SupabaseURL:          getEnvOrPanic("SUPABASE_URL"),
		SupabaseKey:          getEnvOrPanic("SUPABASE_KEY"),
		SupabaseBucket:       getEnv("SUPABASE_BUCKET", "uploads"),
		FrontendURL:          getEnv("FRONTEND_URL", "http://localhost:3000"),
		MidtransServerKey:    getEnv("MIDTRANS_SERVER_KEY", ""),
		MidtransClientKey:    getEnv("MIDTRANS_CLIENT_KEY", ""),
		MidtransIsProduction: getEnvBool("MIDTRANS_IS_PRODUCTION", false),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvOrPanic(key string) string {
	value := os.Getenv(key)
	if value == "" {
		panic(fmt.Sprintf("Environment variable %s empty!", key))
	}
	return value
}
