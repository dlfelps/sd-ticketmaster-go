package booking

import (
	"context"
	"database/sql"
)

// Repository defines the data access interface for booking operations.
//
// Having a separate Repository interface for booking (vs event.Repository) follows the
// Interface Segregation Principle: each consumer depends only on the methods it needs.
// The booking handler only needs UpdateTicketStatus, not GetEvents or GetTickets.
//
// Go's convention of small, focused interfaces (often just 1-2 methods) makes mocking
// trivial and keeps dependencies clear. The standard library exemplifies this:
// io.Reader has one method, io.Writer has one method, etc.
type Repository interface {
	UpdateTicketStatus(ctx context.Context, ticketID, status, userID string) error
}

// repository is the PostgreSQL implementation of booking.Repository.
type repository struct {
	db *sql.DB
}

// NewRepository creates a booking repository with the given database pool.
func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

// UpdateTicketStatus changes a ticket's status and assigns it to a user.
//
// ExecContext is used instead of QueryContext because this is a write operation (UPDATE)
// that doesn't return rows. The naming convention in database/sql is:
//   - QueryContext / QueryRowContext: for SELECT (returns rows)
//   - ExecContext: for INSERT, UPDATE, DELETE (returns affected row count)
//
// The SQL uses parameterized placeholders ($1, $2, $3) to prevent SQL injection.
// PostgreSQL uses numbered parameters ($1, $2, ...), while MySQL uses positional
// question marks (?). This is driver-specific, not a database/sql choice.
//
// CURRENT_TIMESTAMP is a PostgreSQL function that returns the current time, ensuring
// the timestamp is set by the database server (not the application server). This avoids
// clock skew issues when running multiple app instances.
func (r *repository) UpdateTicketStatus(ctx context.Context, ticketID, status, userID string) error {
	_, err := r.db.ExecContext(ctx, "UPDATE tickets SET status = $1, user_id = $2, updated_at = CURRENT_TIMESTAMP WHERE id = $3", status, userID, ticketID)
	return err
}
