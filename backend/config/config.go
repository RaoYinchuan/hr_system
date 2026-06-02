package config

import "os"

var (
	ServerPort string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string

	DingAppKey    string
	DingAppSecret string

	YuqueToken string
)

func Load() {
	ServerPort = getEnv("SERVER_PORT", "8080")
	DBHost = getEnv("DB_HOST", "127.0.0.1")
	DBPort = getEnv("DB_PORT", "3306")
	DBUser = getEnv("DB_USER", "root")
	DBPassword = getEnv("DB_PASSWORD", "123456")
	DBName = getEnv("DB_NAME", "hr_system")
	JWTSecret = getEnv("JWT_SECRET", "hr-system-jwt-secret-2024")

	DingAppKey = getEnv("DING_APP_KEY", "")
	DingAppSecret = getEnv("DING_APP_SECRET", "")

	YuqueToken = getEnv("YUQUE_TOKEN", "")
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
