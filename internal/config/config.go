package config

import (
	"os"
	"strconv"
)

type Config struct {
	ServerAddress string
	DatabaseURL   string
	SessionSecret string
	AdminEmail    string
	AdminPassword string
	UploadDir     string
	MaxUploadSize int64
	CookieSecure  bool
	OpenAIAPIKey  string
	OpenAIModel   string
}

func Load() Config {
	port := os.Getenv("PORT")
	serverAddress := env("SERVER_ADDRESS", ":8080")
	if port != "" {
		serverAddress = ":" + port
	}

	return Config{
		ServerAddress: serverAddress,
		DatabaseURL:   env("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/buildlab?sslmode=disable"),
		SessionSecret: env("SESSION_SECRET", "buildlab-dev-session-secret"),
		AdminEmail:    env("ADMIN_EMAIL", "admin@buildlab.local"),
		AdminPassword: env("ADMIN_PASSWORD", "ChangeMe123!"),
		UploadDir:     env("UPLOAD_DIR", "uploads"),
		MaxUploadSize: envInt64("MAX_UPLOAD_SIZE", 50<<20),
		CookieSecure:  env("COOKIE_SECURE", "false") == "true",
		OpenAIAPIKey:  env("OPENAI_API_KEY", ""),
		OpenAIModel:   env("OPENAI_MODEL", "gpt-4.1-mini"),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envInt64(key string, fallback int64) int64 {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return fallback
	}

	return parsed
}
