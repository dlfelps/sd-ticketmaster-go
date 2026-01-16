package main

import (
	"log"
	"net/http"
	"os"

	"github.com/user/ticketmaster/internal/db"
	"github.com/user/ticketmaster/internal/event"
)

func main() {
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

	pgDB, err := db.NewPostgresDB(dbHost, dbPort, dbUser, dbPassword, dbName)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pgDB.Close()

	eventRepo := event.NewRepository(pgDB)
	eventHandler := event.NewHandler(eventRepo)

	mux := http.NewServeMux()
	mux.HandleFunc("/events", eventHandler.GetEvents)

	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
