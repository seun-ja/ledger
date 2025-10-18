package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func InitDB(dbURL string) *pgxpool.Pool {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)

	if err != nil {
		panic(err)
	}

	return pool
}
