package booking

import (
	"context"
	"testing"

	// go-sqlmock creates a fake *sql.DB that intercepts SQL queries and returns
	// pre-configured results. This lets you test repository code without a real
	// database. It verifies that your code sends the expected SQL queries with
	// the correct parameters.
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

// TestUpdateTicketStatus verifies that the repository sends the correct SQL UPDATE
// statement with properly ordered parameters.
//
// The test uses go-sqlmock to:
// 1. Create a mock database connection
// 2. Set an expectation for the exact SQL query and parameters
// 3. Execute the repository method
// 4. Verify all expectations were met
func TestUpdateTicketStatus(t *testing.T) {
	// sqlmock.New() returns three values:
	//   - db: a *sql.DB backed by the mock (passes to NewRepository)
	//   - mock: the controller for setting expectations and verifying calls
	//   - err: any setup error
	db, mock, err := sqlmock.New()
	if err != nil {
		// t.Fatalf immediately stops this test. Use it for setup failures where
		// continuing the test would be meaningless.
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	// Pass the mock db to the real repository constructor. The repository doesn't
	// know it's talking to a mock -- it just uses the *sql.DB interface.
	repo := NewRepository(db)

	// ExpectExec sets up an expectation for an exec-type query (INSERT/UPDATE/DELETE).
	// The SQL pattern uses regex -- note the escaped dollar signs (\\$1) because
	// go-sqlmock treats the pattern as a regular expression.
	//
	// WithArgs specifies the expected parameter values in order.
	// WillReturnResult configures the mock to return success:
	//   - sqlmock.NewResult(lastInsertID, rowsAffected)
	//   - lastInsertID=1 (unused for UPDATE), rowsAffected=1
	mock.ExpectExec("UPDATE tickets SET status = \\$1, user_id = \\$2, updated_at = CURRENT_TIMESTAMP WHERE id = \\$3").
		WithArgs("RESERVED", "user_123", "1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	// context.Background() returns a non-nil, empty context. It's the standard
	// placeholder context used in tests when you don't need cancellation or deadlines.
	err = repo.UpdateTicketStatus(context.Background(), "1", "RESERVED", "user_123")
	assert.NoError(t, err)

	// ExpectationsWereMet verifies that every expected query was actually executed.
	// This catches bugs where the code skips a database call or calls a different
	// query than expected. Always call this at the end of sqlmock tests.
	assert.NoError(t, mock.ExpectationsWereMet())
}
