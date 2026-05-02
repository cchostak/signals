package main

import (
	"os"
	"strings"
)

// Config holds all application configuration sourced from environment variables.
type Config struct {
	Port          string
	Env           string
	DatabaseURL   string
	KafkaBrokers  []string
	EtcdEndpoints []string
	JWTSecret     string
	CORSOrigins       []string
	SlackWebhookURL   string
	DiscordWebhookURL string
}

func loadConfig() Config {
	return Config{
		Port:          getEnv("SERVER_PORT", "8088"),
		Env:           getEnv("SERVER_ENV", "development"),
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://signalroom:signalroom@localhost:5432/signalroom?sslmode=disable"),
		KafkaBrokers:  strings.Split(getEnv("KAFKA_BROKERS", "localhost:9092"), ","),
		EtcdEndpoints: strings.Split(getEnv("ETCD_ENDPOINTS", "localhost:2379"), ","),
		JWTSecret:     getEnv("JWT_SECRET", "dev-secret-change-me"),
		CORSOrigins:       strings.Split(getEnv("CORS_ORIGINS", "http://localhost:3000"), ","),
		SlackWebhookURL:   getEnv("SLACK_WEBHOOK_URL", ""),
		DiscordWebhookURL: getEnv("DISCORD_WEBHOOK_URL", ""),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
