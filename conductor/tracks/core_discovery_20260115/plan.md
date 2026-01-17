# Implementation Plan - Core Event Discovery & Atomic Booking PoC

## Phase 1: Infrastructure & Environment Setup [checkpoint: af42d29]
- [x] Task: Initialize Docker Compose with PostgreSQL and Redis services. (6110a7f)
    - [ ] Create `docker-compose.yml` configured for Postgres 15 and Redis 7.
    - [ ] Verify container connectivity.
- [x] Task: Define Database Schema (Migration 001). (5df8926)
    - [ ] Create SQL script for `venues`, `performers`, `events`, and `tickets` tables.
    - [ ] Seed database with mock data (1 Venue, 2 Performers, 5 Events, 100 Tickets).

## Phase 2: Event & Search Service (Go) [checkpoint: 02201d6]
- [x] Task: Scaffold Go Project Structure. (9146edf)
    - [ ] Initialize `go.mod`.
    - [ ] Setup folder structure (`cmd`, `internal`, `pkg`).
- [x] Task: Implement Data Access Layer (DAL) for Events. (addf2ca)
    - [ ] Write tests for fetching events from Postgres.
    - [ ] Implement `GetEvents` repository function.
- [x] Task: Implement HTTP Handlers for Event Discovery. (b093caf)
    - [ ] Create `GET /events` handler with query param filters (category, location).
    - [ ] Wire up HTTP server using `chi` or standard `net/http`.

## Phase 3: Booking Service & Distributed Locking (Go) [checkpoint: b430da7]
- [x] Task: Implement Redis Client & Locking Primitive. (baef4c6)
    - [ ] Write tests for `AcquireLock` and `ReleaseLock` using `SETNX`.
    - [ ] Implement the locking helper functions.
- [x] Task: Implement Reservation Flow (Reserve). (b4bfe80)
    - [ ] Write tests for atomic reservation (success vs. conflict scenarios).
    - [ ] Implement `POST /bookings/reserve` handler:
        1. Acquire Redis Lock.
        2. If success, update Ticket status to 'RESERVED' in DB.
        3. Return success/expiry time.
- [x] Task: Implement Confirmation Flow (Confirm). (c3c3c4b)
    - [ ] Implement `POST /bookings/confirm` handler:
        1. Verify Lock ownership.
        2. Update Ticket status to 'BOOKED'.
        3. Release Redis Lock.

## Phase 4: Frontend Implementation (React) [checkpoint: fb4b04c]
- [x] Task: Scaffold React Application. (4f1ecf2)
    - [ ] Initialize React app with TypeScript and Tailwind/Bootstrap.
- [x] Task: Implement Event List View. (cc86c46)
    - [ ] Create component to fetch and display events from `GET /events`.
- [x] Task: Implement Booking Interaction. (839f73f)
    - [ ] Create "Reserve" button on event/ticket items.
    - [ ] Handle 409 Conflict states visually (disable button).
    - [ ] Show 10-minute countdown timer upon successful reservation.
    - [ ] Create "Confirm Purchase" button to finalize.

## Phase 5: End-to-End Verification
- [x] Task: Integration Testing.
    - [x] Verify full flow: Search -> Reserve (Check Redis Key) -> Confirm (Check DB Status).
    - [x] Test concurrency: Attempt double booking from two clients.
