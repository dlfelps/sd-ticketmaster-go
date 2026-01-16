package booking

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestUpdateTicketStatus(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := NewRepository(db)

	mock.ExpectExec("UPDATE tickets SET status = \\$1, user_id = \\$2, updated_at = CURRENT_TIMESTAMP WHERE id = \\$3").
		WithArgs("RESERVED", "user_123", "1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.UpdateTicketStatus(context.Background(), "1", "RESERVED", "user_123")
	assert.NoError(t, err)

	assert.NoError(t, mock.ExpectationsWereMet())
}

