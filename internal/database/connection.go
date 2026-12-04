package database


import (
    "fmt"
    "github.com/jackc/pgx/v5"
	"datall3/internal/config"
	"context"
)


// New set a new postgres connection given a base config struct.
// It returns pgx connection as (*pgx.Conn, error).
// It returns an error in case base config does not contain db variables loaded correctly
func New(config *config.BaseConfig) (*pgx.Conn, error) {
	connStr := fmt.Sprintf("postgres://%s:%s@localhost:%s/%s", config.DBUser, config.DBPassword, config.DBPort, config.DBName)
	conn, err := pgx.Connect(context.Background(), connStr)

	if err != nil {
		return nil, err
	}

	return conn, nil
}
