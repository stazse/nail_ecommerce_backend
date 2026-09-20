package config

import "os"

type Config struct {
	ServerPort      string
	DBPath          string
	JWTSecret       string
	UploadDir       string
	FrontendDistDir string
}

var AppConfig *Config

func Init() {
	AppConfig = &Config{
		ServerPort:      getEnv("SERVER_PORT", "8080"),
		DBPath:          getEnv("DB_PATH", "ecommerce.db"),
		JWTSecret:       getEnv("JWT_SECRET", "nail-ecommerce-secret-key-2026"),
		UploadDir:       getEnv("UPLOAD_DIR", "./uploads"),
		FrontendDistDir: getEnv("FRONTEND_DIST", "../web/dist"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
