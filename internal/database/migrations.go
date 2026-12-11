package database

import (
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Migrations struct {
	conn *pgxpool.Pool
}

//const baseQuery = `create table if not exists migrations;`
  
type History struct {
	ID string
	Checksum string
	AppliedAt time.Time
}

func NewMigrator(conn *pgxpool.Pool) *Migrations {
	
	return &Migrations{
		conn: conn,
	}
}