package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/redis/go-redis/v9"
	"github.com/user/ticketmaster/internal/booking"
	"github.com/user/ticketmaster/internal/db"
	"github.com/user/ticketmaster/internal/event"
	tmredis "github.com/user/ticketmaster/internal/redis"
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

	redisHost := os.Getenv("REDIS_HOST")
	if redisHost == "" {
		redisHost = "localhost"
	}
	redisPort := os.Getenv("REDIS_PORT")
	if redisPort == "" {
		redisPort = "6379"
	}

	pgDB, err := db.NewPostgresDB(dbHost, dbPort, dbUser, dbPassword, dbName)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pgDB.Close()

	rdb := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", redisHost, redisPort),
	})
	defer rdb.Close()

	locker := tmredis.NewLocker(rdb)

	eventRepo := event.NewRepository(pgDB)
	eventHandler := event.NewHandler(eventRepo)

	bookingRepo := booking.NewRepository(pgDB)
	bookingHandler := booking.NewHandler(bookingRepo, locker)

	mux := http.NewServeMux()
	mux.HandleFunc("/events", eventHandler.GetEvents)
	mux.HandleFunc("/tickets", eventHandler.GetTickets)
	mux.HandleFunc("/bookings/reserve", bookingHandler.Reserve)
	mux.HandleFunc("/bookings/confirm", bookingHandler.Confirm)

	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
