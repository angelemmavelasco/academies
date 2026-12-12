package database

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// identifier for error advisory lock
const advisoryLockID int64 = 16012004
const advisoryLockQuery string = "select pg_advisory_lock($1)"
const advisoryUnlockQuery string = "select pg_advisory_unlock($1)"

const baseHistoryQuery = `create table if not exists schema_migrations(
	version text primary key,
	checksum text not null,
	applied_at timestamptz not null default NOW()
);`

func Up(ctx context.Context, pool *pgxpool.Pool, fsys fs.FS) error {

	//set pool conn
	conn, err := pool.Acquire(ctx)

	if err != nil {
		return fmt.Errorf("unable to set connection pool: %w", err)
	}

	defer conn.Release()

	//keep the same session tcp
	if _, err := conn.Exec(ctx, advisoryLockQuery, advisoryLockID); err != nil {
		return fmt.Errorf("unable to get advisory lock: %w", err)
	}

	defer func() {
		_, _ = conn.Exec(context.Background(), advisoryUnlockQuery, advisoryLockID)
	}()

	if _, err := conn.Exec(ctx, baseHistoryQuery); err != nil {
		return fmt.Errorf("unable to create table schema_migrations: %w", err)
	}

	applied, err := loadApplied(ctx, conn)
	if err != nil {
		return fmt.Errorf("unable to load schema migrations history: %w", err)
	}

	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return fmt.Errorf("unable to read migrations directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		version := entry.Name()
		content, err := fs.ReadFile(fsys, version)
		if err != nil {
			return fmt.Errorf("unable to read sql file: %w", err)
		}

		normalized := bytes.ReplaceAll(content, []byte("\r\n"), []byte("\n"))

		sum := sha256.Sum256(normalized)
		checksum := hex.EncodeToString(sum[:])
		if prevCheckSum, exists := applied[version]; exists {
			if prevCheckSum != checksum {
				return fmt.Errorf("invalid checksum in %s: registered = %s, current = %s", version, prevCheckSum, checksum)
			}
			continue
		}

		if err := applyMigration(ctx, conn, version, string(content), checksum); err != nil {
			return fmt.Errorf("unable to apply migrations: %w", err)
		}

	}

	return nil

}

var loadAppliedQuery string = "select version, checksum from schema_migrations"

// loadApplied retrieves the migratrion history in order to compare and apply if necessary
func loadApplied(ctx context.Context, conn *pgxpool.Conn) (map[string]string, error) {
	rows, err := conn.Query(ctx, loadAppliedQuery)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	applied := make(map[string]string)
	for rows.Next() {
		var version, checksum string
		if err := rows.Scan(&version, &checksum); err != nil {
			return nil, err
		}
		applied[version] = checksum
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return applied, nil
}

var applyMigrationQuery string = "insert into schema_migrations (version, checksum) values ($1, $2)"

// applyMigration applies query (with a corresponding version and checksum) in order to migrate schema to database
func applyMigration(ctx context.Context, conn *pgxpool.Conn, version, query, checksum string) error {
	if strings.HasPrefix(strings.TrimSpace(query), "-- +migrate NoTransaction") {
		if _, err := conn.Exec(ctx, query); err != nil {
			return fmt.Errorf("executing %s (no transaction): %w", version, err)
		}

		_, err := conn.Exec(ctx, applyMigrationQuery, version, checksum)
		return err
	}

	//apply everything or not
	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("initializing transaction for %s: %w", version, err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, query); err != nil {
		return fmt.Errorf("executing %s: %w", version, err)
	}

	if _, err := tx.Exec(ctx, applyMigrationQuery, version, checksum); err != nil {
		return fmt.Errorf("registering %s: %w", version, err)
	}

	return tx.Commit(ctx)

}
