package config

import (
	"os"
	"strings"
)

const DefaultAdminToken = "change-me"

type Config struct {
	Port             string
	DatabasePath     string
	AdminToken       string
	CORSAllowOrigins []string
	GinMode          string
}

func Load() Config {
	return Config{
		Port:             getEnv("PORT", "8080"),
		DatabasePath:     getEnv("DATABASE_PATH", "./data/blog.db"),
		AdminToken:       getEnv("ADMIN_TOKEN", DefaultAdminToken),
		CORSAllowOrigins: splitCSV(getEnv("CORS_ALLOW_ORIGINS", "*")),
		GinMode:          getEnv("GIN_MODE", "release"),
	}
}

func getEnv(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item == "" {
			continue
		}
		result = append(result, item)
	}
	if len(result) == 0 {
		return []string{"*"}
	}
	return result
}
