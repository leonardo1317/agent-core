package config

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(ctx context.Context, appConfig AppConfig) (*pgxpool.Pool, error) {
	return pgxpool.New(ctx, appConfig.DatabaseURL)
}