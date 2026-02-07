// Package event contains the domain models and business logic for browsing events,
// venues, performers, and tickets. In Go, a "package" is the unit of code organization
// (similar to modules in Python or namespaces in C#). Each directory is typically one
// package, and the package name matches the directory name.
package event

import "time"

// Event represents a ticketed event (concert, game, show, etc.).
//
// Struct tags (the `json:"..."` annotations) control how the struct is serialized to
// and deserialized from JSON by the encoding/json package. Without these tags, the JSON
// keys would match the Go field names exactly (e.g., "VenueID" instead of "venue_id").
// Tags use the backtick (`) raw string syntax so quotes don't need escaping.
//
// Go convention: struct fields are exported (capitalized) so encoding/json can access
// them via reflection. The json tags provide the snake_case names expected by API
// consumers, while the Go code uses idiomatic PascalCase.
type Event struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	VenueID     int       `json:"venue_id"`
	PerformerID int       `json:"performer_id"`
	Date        time.Time `json:"date"`        // time.Time is Go's standard type for timestamps
	Category    string    `json:"category"`
}

// Venue represents a physical location where events take place.
type Venue struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Location string `json:"location"`
	Capacity int    `json:"capacity"`
}

// Performer represents an artist, band, or team associated with events.
type Performer struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Genre string `json:"genre"`
}

// Ticket represents a single seat/entry for an event.
//
// The Status field tracks the ticket lifecycle: "AVAILABLE" -> "RESERVED" -> "BOOKED".
// Price is a float64, which works for a PoC. In production, you'd typically use an
// integer (cents) or a decimal library to avoid floating-point precision issues
// with currency calculations.
type Ticket struct {
	ID         int     `json:"id"`
	EventID    int     `json:"event_id"`
	SeatNumber string  `json:"seat_number"`
	Price      float64 `json:"price"`
	Status     string  `json:"status"`
}
