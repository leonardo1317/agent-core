package config

import "os"

type AppConfig struct {
	DatabaseURL string
	DBMaxConns  int
}

func Load() AppConfig {
	return AppConfig{
		DatabaseURL: mustGetEnv("DATABASE_URL"),
	}
}

func mustGetEnv(key string) string {
	value, ok := os.LookupEnv(key)
	println("DATABASE_URL =", os.Getenv("DATABASE_URL"))
	if !ok || value == "" {
		panic("missing required environment variable: " + key)
	}
	return value
}
