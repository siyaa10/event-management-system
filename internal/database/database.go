package database

import (
	"context"
	"fmt"
	"os"

	"event-management-system/ent"

	_ "github.com/lib/pq"
)

func Connect() (*ent.Client, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, fmt.Errorf("DATABASE_URL environment variable is not set")
	}

	client, err := ent.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := client.Schema.Create(context.Background()); err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to run database migrations: %w", err)
	}

	return client, nil
}
