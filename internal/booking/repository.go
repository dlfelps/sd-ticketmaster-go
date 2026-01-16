package booking

import (
	"context"
	"database/sql"
)

type Repository interface {
	UpdateTicketStatus(ctx context.Context, ticketID, status, userID string) error
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) UpdateTicketStatus(ctx context.Context, ticketID, status, userID string) error {
	_, err := r.db.ExecContext(ctx, "UPDATE tickets SET status = $1, user_id = $2, updated_at = CURRENT_TIMESTAMP WHERE id = $3", status, userID, ticketID)
	return err
}
