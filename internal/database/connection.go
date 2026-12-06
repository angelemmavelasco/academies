package database


import (
    "fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"datall3/internal/config"
	"context"
	_ "embed"
)

//go:embed schema.sql
var schemaSQL string

// New set a new postgres connection given a base config struct.
// It returns pgx connection as (*pgx.Conn, error).
// It returns an error in case base config does not contain db variables loaded correctly
func NewConnection(config *config.BaseConfig) (*pgxpool.Pool, error) {
	//generate connection string as postgres://user:password@host:port/name
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", config.DBUser, config.DBPassword, config.DBHost, config.DBPort, config.DBName)
	conn, err := pgxpool.New(context.Background(), connStr)

	if err != nil {
		return nil, err
	}

	if _, err := conn.Exec(context.Background(), schemaSQL); err != nil {
		conn.Close()
		return nil, err
	}



	return conn, nil
}
