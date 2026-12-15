package database

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/angelemmavelasco/academies/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

// New set a new postgres connection given a base config struct.
// It returns pgx connection as (*pgx.Conn, error).
// It returns an error in case base config does not contain db variables loaded correctly
func NewConnection(config *config.BaseConfig) (*pgxpool.Pool, error) {
	//generate connection string as postgres://user:password@host:port/name
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", config.DBUser, config.DBPassword, config.DBHost, config.DBPort, config.DBName)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		return nil, fmt.Errorf("creating connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("pinging database: %w", err)
	}

	return pool, nil
}
