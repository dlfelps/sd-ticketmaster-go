package event

// This file tests the event repository's SQL queries using go-sqlmock.
// Each test verifies:
// - The correct SQL query is generated (including dynamic WHERE clauses)
// - Parameters are bound correctly
// - Rows are scanned into the right struct fields

import (
	"context"
	"testing"
	"time"

	// go-sqlmock intercepts database calls and returns pre-configured rows,
	// enabling repository tests without a running PostgreSQL instance.
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

// TestGetEvents tests both the unfiltered and category-filtered event queries.
//
// This test runs two queries in sequence against the same mock database, demonstrating
// how go-sqlmock processes expectations in order. Each ExpectQuery must be matched by
// exactly one query in the exact order they are set up.
func TestGetEvents(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := NewRepository(db)

	// sqlmock.NewRows creates a mock result set. The column names must match what
	// the SELECT statement returns, and AddRow adds data rows. This fluent API
	// (method chaining) is common in Go test helpers.
	rows := sqlmock.NewRows([]string{"id", "name", "description", "venue_id", "performer_id", "date", "category"}).
		AddRow(1, "Event 1", "Desc 1", 1, 1, time.Now(), "Music").
		AddRow(2, "Event 2", "Desc 2", 1, 2, time.Now(), "Sports")

	// ExpectQuery sets up a query expectation. The string is a regex pattern --
	// go-sqlmock matches it against the actual SQL executed by the repository.
	mock.ExpectQuery("SELECT id, name, description, venue_id, performer_id, date, category FROM events").
		WillReturnRows(rows)

	// Test 1: No filters -- should return all events.
	events, err := repo.GetEvents(context.Background(), "", "")

	assert.NoError(t, err)
	assert.Len(t, events, 2)
	assert.Equal(t, "Event 1", events[0].Name)

	// Test 2: Category filter. The repository builds a dynamic WHERE clause with
	// parameterized arguments, so we need to set up a new expectation with WithArgs.
	rows2 := sqlmock.NewRows([]string{"id", "name", "description", "venue_id", "performer_id", "date", "category"}).
		AddRow(1, "Event 1", "Desc 1", 1, 1, time.Now(), "Music")

	// Note the regex-escaped dollar sign (\\$1). In go-sqlmock, query patterns are
	// regular expressions, and $ has special meaning in regex (end of line), so we
	// escape it with a backslash. The backslash itself must be escaped in Go strings,
	// resulting in \\$1.
	mock.ExpectQuery("SELECT id, name, description, venue_id, performer_id, date, category FROM events WHERE 1=1 AND category = \\$1").
		WithArgs("Music").
		WillReturnRows(rows2)

	events, err = repo.GetEvents(context.Background(), "Music", "")
	assert.NoError(t, err)
	assert.Len(t, events, 1)
}

// TestGetTickets tests the ticket query with event_id filtering and ORDER BY.
func TestGetTickets(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := NewRepository(db)

	// Create mock rows representing tickets with different statuses.
	// The order reflects the ORDER BY seat_number clause in the query.
	rows := sqlmock.NewRows([]string{"id", "event_id", "seat_number", "price", "status"}).
		AddRow(1, 1, "A1", 100.0, "AVAILABLE").
		AddRow(2, 1, "A2", 100.0, "BOOKED")

	mock.ExpectQuery("SELECT id, event_id, seat_number, price, status FROM tickets WHERE event_id = \\$1 ORDER BY seat_number").
		WithArgs(1).
		WillReturnRows(rows)

	tickets, err := repo.GetTickets(context.Background(), 1)
	assert.NoError(t, err)
	assert.Len(t, tickets, 2)
	// Verify the first ticket is A1, confirming the ORDER BY works as expected.
	assert.Equal(t, "A1", tickets[0].SeatNumber)
}
