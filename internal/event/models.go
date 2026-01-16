package event

import "time"

type Event struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	VenueID     int       `json:"venue_id"`
	PerformerID int       `json:"performer_id"`
	Date        time.Time `json:"date"`
	Category    string    `json:"category"`
}

type Venue struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Location string `json:"location"`
	Capacity int    `json:"capacity"`
}

type Performer struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Genre string `json:"genre"`
}

type Ticket struct {
	ID         int     `json:"id"`
	EventID    int     `json:"event_id"`
	SeatNumber string  `json:"seat_number"`
	Price      float64 `json:"price"`
	Status     string  `json:"status"`
}
