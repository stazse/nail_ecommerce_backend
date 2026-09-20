package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	AppEnv          string
	ServerPort      string
	DBPath          string
	JWTSecret       string
	UploadDir       string
	FrontendDistDir string
	AllowedOrigins  []string
	AdminUsername   string
	AdminPassword   string
}

var AppConfig *Config

func Init() {
	AppConfig = &Config{
		AppEnv:          getEnv("APP_ENV", "development"),
		ServerPort:      getEnv("SERVER_PORT", "8080"),
		DBPath:          getEnv("DB_PATH", "ecommerce.db"),
		JWTSecret:       getEnv("JWT_SECRET", "nail-ecommerce-secret-key-2026"),
		UploadDir:       getEnv("UPLOAD_DIR", "./uploads"),
		FrontendDistDir: getEnv("FRONTEND_DIST", "../web/dist"),
		AllowedOrigins:  splitCSV(getEnv("ALLOWED_ORIGINS", "http://localhost:3000")),
		AdminUsername:   getEnv("ADMIN_USERNAME", "admin"),
		AdminPassword:   getEnv("ADMIN_PASSWORD", "123456"),
	}

	if strings.EqualFold(AppConfig.AppEnv, "production") {
		if AppConfig.JWTSecret == "nail-ecommerce-secret-key-2026" {
			panic("JWT_SECRET must be configured in production")
		}
		if AppConfig.AdminPassword == "123456" {
			panic("ADMIN_PASSWORD must be configured in production")
		}
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	if len(result) == 0 {
		panic(fmt.Sprintf("configuration value must not be empty: %q", value))
	}
	return result
}
