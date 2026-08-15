package database

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var Pool *pgxpool.Pool

func InitDB() error {
	if err := godotenv.Load(); err != nil {
		return fmt.Errorf("failed to load .env: %w", err)
	}

	port, err := strconv.Atoi(getEnv("DB_PORT", "5432"))
	if err != nil {
		return fmt.Errorf("invalid DB_PORT: %w", err)
	}

	config, err := pgxpool.ParseConfig("")
	if err != nil {
		return fmt.Errorf("failed to parse database config: %w", err)
	}

	config.ConnConfig.Host = getEnv("DB_HOST", "127.0.0.1")
	config.ConnConfig.Port = uint16(port)
	config.ConnConfig.Database = getEnv("DB_NAME", "fake_detection")
	config.ConnConfig.User = getEnv("DB_USER", "postgres")
	config.ConnConfig.Password = os.Getenv("DB_PASSWORD")

	config.MaxConns = 10
	config.MinConns = 2
	config.MaxConnLifetime = time.Hour
	config.MaxConnIdleTime = 30 * time.Minute

	Pool, err = pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return fmt.Errorf("failed to create database pool: %w", err)
	}

	if err := Pool.Ping(context.Background()); err != nil {
		Pool.Close()
		return fmt.Errorf("failed to ping database: %w", err)
	}

	return nil
}

func CloseDB() {
	if Pool != nil {
		Pool.Close()
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}
