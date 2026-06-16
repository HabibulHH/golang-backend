package db

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func PostgresPool(connectionString string) (*pgxpool.Pool, error) {
	pgPoolCfg, err := pgxpool.ParseConfig(connectionString)
	if err != nil {
		return nil, err
	}

	pgPoolCfg.MaxConns = 10
	pgPoolCfg.MinConns = 2
	pgPoolCfg.MaxConnLifetime = time.Hour

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Hour)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, pgPoolCfg)
	if err != nil {
		return nil, err
	}

	err = pool.Ping(ctx)
	if err != nil {
		return nil, err
	}

	log.Printf("Connected to Postgres at: %s \n", connectionString)

	return pool, err
}
