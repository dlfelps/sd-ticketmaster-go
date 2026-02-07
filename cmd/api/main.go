// Package main is the entry point for every Go application. The Go runtime looks for
// a function called main() inside package main to start execution -- similar to C's main().
//
// This file wires together all the application's dependencies (database, Redis, HTTP routes)
// and starts the web server. This "composition root" pattern keeps initialization logic
// separate from business logic, making the app easier to test and maintain.
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	// Third-party Redis client. Go's import system uses full module paths (typically
	// matching the repository URL). The "/v9" suffix is Go's convention for major version
	// imports -- it lets you pin to a specific major version of a library.
	"github.com/redis/go-redis/v9"

	// These are internal packages from this project. The "internal/" directory is special
	// in Go: packages under internal/ can only be imported by code within the parent of
	// the internal/ directory. This enforces encapsulation at the module level, preventing
	// external projects from depending on your internal implementation details.
	"github.com/user/ticketmaster/internal/booking"
	"github.com/user/ticketmaster/internal/db"
	"github.com/user/ticketmaster/internal/event"

	// tmredis is a "named import" (alias). Since our internal package is also called "redis",
	// it would conflict with the third-party "github.com/redis/go-redis/v9" import above.
	// Named imports resolve this by giving one of them an alternate name. This is an
	// idiomatic Go pattern when two packages share the same base name.
	tmredis "github.com/user/ticketmaster/internal/redis"
)

func main() {
	// os.Getenv reads environment variables, which is the standard way to configure
	// Go services (following the 12-factor app methodology). Environment variables keep
	// secrets out of source code and allow different configs per environment
	// (dev, staging, production) without changing the binary.
	//
	// The pattern below provides sensible defaults for local development while allowing
	// production deployments to override via environment variables.
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "localhost"
	}
	dbPort := os.Getenv("DB_PORT")
	if dbPort == "" {
		dbPort = "5432"
	}
	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		dbUser = "user"
	}
	dbPassword := os.Getenv("DB_PASSWORD")
	if dbPassword == "" {
		dbPassword = "password"
	}
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "ticketmaster"
	}

	redisHost := os.Getenv("REDIS_HOST")
	if redisHost == "" {
		redisHost = "localhost"
	}
	redisPort := os.Getenv("REDIS_PORT")
	if redisPort == "" {
		redisPort = "6379"
	}

	// Initialize the PostgreSQL connection. This returns a *sql.DB, which is Go's
	// standard database connection pool (not a single connection). It manages a pool
	// of connections automatically, making it safe for concurrent use by goroutines.
	pgDB, err := db.NewPostgresDB(dbHost, dbPort, dbUser, dbPassword, dbName)
	if err != nil {
		// log.Fatalf prints the message and immediately calls os.Exit(1). Use it for
		// unrecoverable startup errors where the program cannot continue (e.g., can't
		// reach the database). The %v verb formats the error using its Error() method.
		log.Fatalf("failed to connect to database: %v", err)
	}
	// "defer" schedules a function call to run when the enclosing function (main) returns.
	// Defers execute in LIFO (last-in, first-out) order. This is Go's idiomatic pattern
	// for resource cleanup -- it keeps the Close() call near the Open(), so readers can
	// easily verify that every resource is properly released.
	defer pgDB.Close()

	// Create the Redis client. redis.Options configures connection settings using a
	// struct literal with named fields -- a common Go pattern for configuration objects.
	// Addr uses fmt.Sprintf to build the "host:port" string.
	rdb := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", redisHost, redisPort),
	})
	defer rdb.Close()

	// Build the dependency graph using manual dependency injection. Each component
	// receives its dependencies through constructor functions rather than creating them
	// internally. This makes the code testable -- in tests, you can pass in mock
	// implementations instead of real databases. Notice how dependencies flow downward:
	//   main -> handler -> repository -> database
	//   main -> handler -> locker -> redis
	locker := tmredis.NewLocker(rdb)

	eventRepo := event.NewRepository(pgDB)
	eventHandler := event.NewHandler(eventRepo)

	bookingRepo := booking.NewRepository(pgDB)
	bookingHandler := booking.NewHandler(bookingRepo, locker)

	// http.NewServeMux creates a request multiplexer (router). The standard library's
	// ServeMux matches URL paths to handler functions. For production apps with complex
	// routing needs (path parameters, middleware chains), many teams use third-party
	// routers like chi or gorilla/mux, but the stdlib ServeMux works well for simple APIs.
	//
	// HandleFunc registers a function with signature func(http.ResponseWriter, *http.Request)
	// to handle requests matching the given pattern. This is Go's standard HTTP handler
	// signature -- you'll see it everywhere in Go web development.
	mux := http.NewServeMux()
	mux.HandleFunc("/events", eventHandler.GetEvents)
	mux.HandleFunc("/tickets", eventHandler.GetTickets)
	mux.HandleFunc("/bookings/reserve", bookingHandler.Reserve)
	mux.HandleFunc("/bookings/confirm", bookingHandler.Confirm)

	// log.Println writes to stderr with a timestamp prefix. Unlike fmt.Println, it is
	// safe for concurrent use (important for servers handling multiple requests).
	log.Println("Server starting on :8080")

	// http.ListenAndServe starts a blocking HTTP server. It creates a TCP listener on
	// the given address and handles each incoming connection in its own goroutine
	// automatically. The ":8080" syntax means "listen on all interfaces, port 8080".
	// This function only returns on error (e.g., port already in use), which is why
	// we wrap it with log.Fatalf.
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
