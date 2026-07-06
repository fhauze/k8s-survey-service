package config

import "os"

type Config struct {
	DBHost           string
	DBPort           string
	DBDatabase       string
	DBUsername       string
	DBPassword       string
	JWTSecret        string
	JWTRefreshSecret string
}

func LoadConfig() *Config {

	return &Config{
		DBHost:           getEnv("DB_HOST", "localhost"),
		DBPort:           getEnv("DB_PORT", "5432"),
		DBDatabase:       getEnv("DB_DATABASE", "agrodev"),
		DBUsername:       getEnv("DB_USERNAME", "fauzgabriel"),
		DBPassword:       getEnv("DB_PASSWORD", "asalada123"),
		JWTSecret:        getEnv("JWT_SECRET", "default_secret_key"),
		JWTRefreshSecret: getEnv("JWT_REFRESH_SECRET", "default_refresh_secret_key"),
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
