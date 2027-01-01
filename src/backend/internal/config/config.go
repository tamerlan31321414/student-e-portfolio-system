package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port               string
	GinMode            string
	DatabaseURL        string
	JWTSecret          string
	JWTExpiration      time.Duration
	CORSAllowedOrigins []string
	MinIOEndpoint      string
	MinIOAccessKey     string
	MinIOSecretKey     string
	MinIOBucket        string
	MinIOUseSSL        bool
}

func Load() Config {
	port := getEnv("PORT", "8080")
	ginMode := getEnv("GIN_MODE", "debug")
	dbURL := getEnv("DATABASE_URL", "postgres://eportfolio:eportfolio_secret@localhost:5432/eportfolio_db?sslmode=disable")
	jwtSecret := getEnv("JWT_SECRET", "dev-secret-change-in-production")

	expHours := 24
	if rawHours := os.Getenv("JWT_EXPIRES_IN_HOURS"); rawHours != "" {
		if parsed, err := strconv.Atoi(rawHours); err == nil && parsed > 0 {
			expHours = parsed
		}
	}

	rawOrigins := getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173")
	var origins []string
	for _, o := range strings.Split(rawOrigins, ",") {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	if len(origins) == 0 {
		origins = []string{"http://localhost:5173"}
	}

	minioEndpoint := getEnv("MINIO_ENDPOINT", "localhost:9000")
	minioAccessKey := getEnv("MINIO_ROOT_USER", "minioadmin")
	minioSecretKey := getEnv("MINIO_ROOT_PASSWORD", "minioadmin123")
	minioBucket := getEnv("MINIO_BUCKET", "eportfolio-files")
	minioUseSSL := strings.EqualFold(getEnv("MINIO_USE_SSL", "false"), "true")

	return Config{
		Port:               port,
		GinMode:            ginMode,
		DatabaseURL:        dbURL,
		JWTSecret:          jwtSecret,
		JWTExpiration:      time.Duration(expHours) * time.Hour,
		CORSAllowedOrigins: origins,
		MinIOEndpoint:      minioEndpoint,
		MinIOAccessKey:     minioAccessKey,
		MinIOSecretKey:     minioSecretKey,
		MinIOBucket:        minioBucket,
		MinIOUseSSL:        minioUseSSL,
	}
}

func getEnv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
