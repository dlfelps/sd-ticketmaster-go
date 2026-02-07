package event

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// Handler holds the dependencies needed to serve event-related HTTP requests.
//
// This follows the "dependency injection via struct" pattern. Instead of the handler
// reaching out to create or find its own repository, the repository is provided at
// construction time. The field type is the Repository interface (not a concrete struct),
// which makes this handler testable -- tests can inject a mock repository.
type Handler struct {
	repo Repository
}

// NewHandler is a constructor function -- Go doesn't have classes or constructors, so
// the convention is to write a plain function named New<Type> that returns the initialized
// struct. This pattern is used throughout the Go standard library and ecosystem.
func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

// GetEvents handles GET /events?category=Music&location=NYC
//
// This method signature -- func(http.ResponseWriter, *http.Request) -- is the standard
// Go HTTP handler signature defined by the net/http package. Any function matching this
// signature can be registered with ServeMux.HandleFunc().
//
// http.ResponseWriter is an interface for building the HTTP response (setting headers,
// writing the body). *http.Request contains everything about the incoming request
// (URL, headers, body, query parameters, context for cancellation).
func (h *Handler) GetEvents(w http.ResponseWriter, r *http.Request) {
	// r.URL.Query() parses the raw query string into a url.Values map. The .Get() method
	// returns the first value for the given key, or "" if the key is missing. This is
	// how you extract query parameters in Go's standard HTTP library.
	category := r.URL.Query().Get("category")
	location := r.URL.Query().Get("location")

	// r.Context() returns the request's context, which is cancelled when the client
	// disconnects. Passing it through ensures that slow database queries are abandoned
	// if the client gives up, freeing server resources.
	events, err := h.repo.GetEvents(r.Context(), category, location)
	if err != nil {
		// http.Error is a convenience function that sets Content-Type to text/plain,
		// writes the status code, and writes the error message. It's a one-liner for
		// error responses in Go's standard HTTP library.
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Set the Content-Type header before writing the body. Once you start writing
	// the response body, the status code and headers are sent to the client and can't
	// be changed. The order matters: set headers first, then write.
	w.Header().Set("Content-Type", "application/json")

	// json.NewEncoder(w).Encode(events) does two things:
	// 1. Creates a JSON encoder that writes directly to the ResponseWriter (streaming)
	// 2. Encodes the events slice as a JSON array
	// This is more memory-efficient than json.Marshal (which creates an intermediate
	// byte slice) because it streams directly to the writer.
	json.NewEncoder(w).Encode(events)
}

// GetTickets handles GET /tickets?event_id=1
//
// It returns all tickets for a given event, ordered by seat number, so the frontend
// can render a seat map.
func (h *Handler) GetTickets(w http.ResponseWriter, r *http.Request) {
	eventIDStr := r.URL.Query().Get("event_id")

	// strconv.Atoi converts a string to an int (Atoi = "ASCII to integer"). It returns
	// an error if the string isn't a valid integer. This is Go's standard approach to
	// type conversion from strings -- there's no implicit casting in Go, so you must
	// handle the conversion (and potential error) explicitly.
	eventID, err := strconv.Atoi(eventIDStr)
	if err != nil {
		// Return 400 Bad Request for invalid input. Distinguishing client errors (4xx)
		// from server errors (5xx) is important for API consumers to know whether to
		// fix their request or retry later.
		http.Error(w, "Invalid event_id", http.StatusBadRequest)
		return
	}

	tickets, err := h.repo.GetTickets(r.Context(), eventID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tickets)
}
