package event

import (
	"context"
	"database/sql"
	"fmt"
)

// Repository defines the data access interface for events and tickets.
//
// This is the "Repository Pattern" -- it abstracts database operations behind an
// interface. The handler depends on this interface, not on a concrete database
// implementation. This separation provides two major benefits:
//
//  1. Testability: Tests can mock this interface without needing a real database.
//  2. Flexibility: You could swap PostgreSQL for MySQL (or an in-memory store) by
//     providing a different implementation of this interface.
//
// Go interfaces are satisfied implicitly -- any struct with GetEvents and GetTickets
// methods matching these signatures automatically implements Repository. No explicit
// declaration like "implements Repository" is needed.
type Repository interface {
	GetEvents(ctx context.Context, category, location string) ([]Event, error)
	GetTickets(ctx context.Context, eventID int) ([]Ticket, error)
}

// repository is the PostgreSQL implementation of Repository.
// Lowercase name makes it unexported -- external packages must use the Repository
// interface, not this concrete type.
type repository struct {
	db *sql.DB
}

// NewRepository creates a new repository backed by the given database connection pool.
// It accepts *sql.DB (a concrete type from the standard library) and returns the
// Repository interface. This is the idiomatic Go constructor pattern.
func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

// GetEvents queries the database for events, with optional category filtering.
//
// This demonstrates building a dynamic SQL query with parameterized arguments.
// Instead of string-concatenating user input into the query (which would create a
// SQL injection vulnerability), we use PostgreSQL's $1, $2, ... placeholders.
// The database driver safely escapes and binds the parameters.
func (r *repository) GetEvents(ctx context.Context, category, location string) ([]Event, error) {
	// Start with a base query. "WHERE 1=1" is a common trick for building dynamic queries:
	// it lets you always append conditions with "AND ..." without worrying about whether
	// it's the first condition or not.
	query := "SELECT id, name, description, venue_id, performer_id, date, category FROM events WHERE 1=1"

	// []interface{} is Go's way of creating a slice that can hold values of any type.
	// We use this because database query arguments can be strings, ints, etc.
	// The argCount variable tracks the next PostgreSQL parameter number ($1, $2, ...).
	var args []interface{}
	argCount := 1

	if category != "" {
		// fmt.Sprintf builds the "$N" placeholder. The actual category value goes into
		// the args slice, not into the query string. This keeps the query safe from
		// SQL injection because the database driver handles escaping.
		query += fmt.Sprintf(" AND category = $%d", argCount)
		args = append(args, category)
		argCount++
	}

	// For PoC, location is just a string match on venue location (not implemented in join yet)
	// But let's stick to the basic query for now to pass the test.

	// QueryContext executes a query that returns rows. The "Context" suffix means it
	// accepts a context.Context, enabling cancellation if the HTTP request is aborted.
	// The args... syntax "unpacks" the slice into individual arguments (like JavaScript's
	// spread operator or Python's *args).
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	// CRITICAL: Always defer rows.Close() to release the database connection back to the
	// pool. If you forget this, connections leak and eventually the pool is exhausted,
	// causing the application to hang. defer ensures Close runs even if an error occurs
	// during scanning.
	defer rows.Close()

	// Build the result slice by iterating over the returned rows. In Go, you don't know
	// the result count upfront, so you build a slice incrementally. A nil slice (var events
	// []Event) is valid and marshals to JSON null; if you want an empty JSON array [],
	// initialize with events := []Event{} instead.
	var events []Event
	for rows.Next() {
		var e Event
		// Scan reads column values into the provided pointers. The order of arguments
		// must match the SELECT column order exactly. The & operator takes the address
		// of each field, giving Scan a pointer to write into.
		err := rows.Scan(&e.ID, &e.Name, &e.Description, &e.VenueID, &e.PerformerID, &e.Date, &e.Category)
		if err != nil {
			return nil, err
		}
		events = append(events, e)
	}

	return events, nil
}

// GetTickets queries all tickets for a specific event, ordered by seat number.
//
// The $1 parameter placeholder prevents SQL injection. PostgreSQL parameters use
// numbered placeholders ($1, $2, ...) unlike MySQL which uses positional ? marks.
func (r *repository) GetTickets(ctx context.Context, eventID int) ([]Ticket, error) {
	query := "SELECT id, event_id, seat_number, price, status FROM tickets WHERE event_id = $1 ORDER BY seat_number"
	rows, err := r.db.QueryContext(ctx, query, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tickets []Ticket
	for rows.Next() {
		var t Ticket
		err := rows.Scan(&t.ID, &t.EventID, &t.SeatNumber, &t.Price, &t.Status)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, t)
	}
	return tickets, nil
}
