package config

import (
	"os"
)

type Config struct {
	AppMode     string // "mock" 或 "real"
	Port        string
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	RedisHost   string
	JWTSecret   string
	AESKey      string
}

func LoadConfig() *Config {
	return &Config{
		AppMode:    getEnv("APP_MODE", "mock"),
		Port:       getEnv("PORT", "1314"),
		DBHost:     getEnv("DB_HOST", "127.0.0.1"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", "RootPassword123!"),
		DBName:     getEnv("DB_NAME", "idc_console"),
		RedisHost:  getEnv("REDIS_HOST", "127.0.0.1:6379"),
		JWTSecret:  getEnv("JWT_SECRET", "idc_console_jwt_secure_key_2026"),
		AESKey:     getEnv("AES_KEY", "12345678901234567890123456789012"), // 32 bytes for AES-256
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
