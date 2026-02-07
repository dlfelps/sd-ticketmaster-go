// Package db provides database connectivity for the application.
//
// In idiomatic Go, database access uses the standard library's "database/sql" package,
// which provides a generic interface around SQL databases. The actual database driver
// (PostgreSQL, MySQL, SQLite, etc.) is plugged in via a blank import.
package db

import (
	"database/sql"
	"fmt"

	// This is a "blank import" (note the underscore _). The package is imported solely
	// for its side effects: during init(), the pq driver registers itself with the
	// database/sql package by calling sql.Register("postgres", ...).
	//
	// This is Go's standard pattern for database drivers. You never call pq functions
	// directly -- instead, you use the database/sql interface, and pq handles the
	// PostgreSQL-specific wire protocol behind the scenes. This lets you swap databases
	// by changing only the driver import and connection string.
	_ "github.com/lib/pq"
)

// NewPostgresDB creates and validates a PostgreSQL connection pool.
//
// It returns *sql.DB, which despite its name is NOT a single database connection.
// It's a connection pool that manages multiple connections, handles reconnection,
// and is safe for concurrent use by multiple goroutines. You should create one *sql.DB
// per database at application startup and share it across your whole program.
func NewPostgresDB(host, port, user, password, dbname string) (*sql.DB, error) {
	// Build a PostgreSQL connection string using key=value format.
	// sslmode=disable is acceptable for local development or internal networks.
	// In production, you'd use sslmode=require or sslmode=verify-full.
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	// sql.Open does NOT actually open a connection -- it only validates the driver name
	// ("postgres") and stores the connection string. The first real connection is made
	// lazily when you execute your first query, or explicitly via Ping() below.
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	// Ping actually opens a connection to verify the database is reachable. This is
	// important at startup: fail fast if the database is down rather than discovering
	// the problem on the first user request. Without this call, sql.Open would succeed
	// even with an invalid host or wrong credentials.
	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}
