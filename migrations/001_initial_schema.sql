-- Initial Schema Migration

CREATE TABLE IF NOT EXISTS venues (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    location VARCHAR(255) NOT NULL,
    capacity INT NOT NULL
);

CREATE TABLE IF NOT EXISTS performers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    genre VARCHAR(100) NOT NULL
);

CREATE TABLE IF NOT EXISTS events (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    venue_id INT REFERENCES venues(id),
    performer_id INT REFERENCES performers(id),
    date TIMESTAMP NOT NULL,
    category VARCHAR(100) NOT NULL
);

CREATE TABLE IF NOT EXISTS tickets (
    id SERIAL PRIMARY KEY,
    event_id INT REFERENCES events(id),
    seat_number VARCHAR(20) NOT NULL,
    price DECIMAL(10, 2) NOT NULL,
    status VARCHAR(20) DEFAULT 'AVAILABLE', -- AVAILABLE, RESERVED, BOOKED
    user_id VARCHAR(255),
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Seed Data

INSERT INTO venues (name, location, capacity) VALUES 
('Madison Square Garden', 'New York, NY', 20000);

INSERT INTO performers (name, genre) VALUES 
('The Rolling Stones', 'Rock'),
('Taylor Swift', 'Pop');

INSERT INTO events (name, description, venue_id, performer_id, date, category) VALUES 
('Stones Live in NY', 'Legendary rock band live', 1, 1, '2026-06-01 20:00:00', 'Music'),
('Eras Tour NY', 'Taylor Swift Eras Tour', 1, 2, '2026-06-02 20:00:00', 'Music'),
('Rock Night', 'Multi-band rock event', 1, 1, '2026-06-10 19:00:00', 'Music'),
('Pop Star Night', 'Taylor Swift special', 1, 2, '2026-06-15 19:00:00', 'Music'),
('Garden Gala', 'Grand Gala at the Garden', 1, 1, '2026-07-01 18:00:00', 'Music');

-- Generate 100 tickets for the first event
DO $$
BEGIN
    FOR i IN 1..100 LOOP
        INSERT INTO tickets (event_id, seat_number, price, status) 
        VALUES (1, 'Seat-' || i, 150.00, 'AVAILABLE');
    END LOOP;
END $$;
