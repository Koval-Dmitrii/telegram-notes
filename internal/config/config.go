package config

import (
	"os"
)

type Config struct {
	GRPCAddr      string
	HTTPAddr      string
	DBPath        string
	TelegramToken string
}

func New() *Config {
	grpcAddr := os.Getenv("GRPC_ADDR")
	if grpcAddr == "" {
		grpcAddr = ":50051"
	}
	httpAddr := os.Getenv("HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = ":8081"
	}
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "notes.db"
	}

	return &Config{
		GRPCAddr:      grpcAddr,
		HTTPAddr:      httpAddr,
		DBPath:        dbPath,
		TelegramToken: os.Getenv("TELEGRAM_TOKEN"),
	}
}
