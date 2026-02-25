package repository

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgresPool(connString string) *pgxpool.Pool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		log.Fatalf("Unable to parse DB config: %v\n", err)
	}

	// Connection pool tuning (important)
	config.MaxConns = 10
	config.MinConns = 2
	config.MaxConnLifetime = time.Hour
	config.MaxConnIdleTime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		log.Fatalf("Unable to create DB pool: %v\n", err)
	}

	// Ping DB to verify connection
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Unable to ping DB: %v\n", err)
	}

	log.Println("Connected to PostgreSQL")
	return pool
}