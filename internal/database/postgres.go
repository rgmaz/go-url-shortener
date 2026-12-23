package database

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rgmaz/go-url-shortener/internal/config"
)

// NewPostgresPool initializes a postgres connection pool
func NewPostgresPool(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	dbCfg, err := pgxpool.ParseConfig(cfg.DBUrl)
	if err != nil {
		return nil, ErrInvalidConfig{err}
	}

	dbCfg.MaxConns = int32(cfg.DBMaxConn)
	dbCfg.MinConns = int32(cfg.DBMinConn)
	dbCfg.MaxConnLifetime = cfg.DBMaxConnLifetime
	dbCfg.MaxConnIdleTime = cfg.DBMaxConnIdleTime

	pool, err := pgxpool.NewWithConfig(ctx, dbCfg)
	if err != nil {
		return nil, ErrUnableToConnect{err}
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, ErrUnableToConnect{err}
	}

	return pool, nil
}
