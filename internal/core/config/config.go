package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Env  string
	Port int

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBCharset  string

	JWTIssuer      string
	JWTSecret      string
	AccessTTLMin   int
	RefreshTTLDays int
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	port, _ := strconv.Atoi(get("APP_PORT", "8080"))
	access, _ := strconv.Atoi(get("JWT_ACCESS_TTL_MIN", "30"))
	refresh, _ := strconv.Atoi(get("JWT_REFRESH_TTL_DAYS", "14"))

	return &Config{
		Env:        get("APP_ENV", "dev"),
		Port:       port,
		DBHost:     get("DB_HOST", "127.0.0.1"),
		DBPort:     get("DB_PORT", "3306"),
		DBUser:     get("DB_USER", "root"),
		DBPassword: get("DB_PASSWORD", ""),
		DBName:     get("DB_NAME", "tender_monitor"),
		DBCharset:  get("DB_CHARSET", "utf8mb4"),

		JWTIssuer:      get("JWT_ISSUER", "tenderin-api"),
		JWTSecret:      get("JWT_SECRET", "change-me"),
		AccessTTLMin:   access,
		RefreshTTLDays: refresh,
	}, nil
}

func get(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
