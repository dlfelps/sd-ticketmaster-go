# Track Specification: Core Event Discovery & Atomic Booking PoC

## Overview
This track focuses on building the foundational microservices architecture for the Ticketmaster clone. The primary goal is to demonstrate a read-heavy search capability and a strictly consistent, transactional booking flow using Distributed Locking.

## Goals
1.  **Infrastructure:** Establish a local development environment using Docker Compose to host PostgreSQL and Redis.
2.  **Event Service:** Create a Go-based service to manage and serve Event, Venue, and Performer data from PostgreSQL.
3.  **Search Service:** Implement a basic search endpoint allowing filtering by Category and Location (PostgreSQL-based for PoC).
4.  **Booking Service:** Implement the "Reserve" and "Confirm" endpoints using Redis for atomic locking (10-minute TTL) and PostgreSQL for final persistence.
5.  **Frontend:** specific React UI to browse events and test the booking flow, providing visual feedback on reservation status.

## Technical Scope

### 1. Data Model (PostgreSQL)
-   **Events:** `id`, `name`, `description`, `venue_id`, `performer_id`, `date`, `category`.
-   **Venues:** `id`, `name`, `location`, `capacity`.
-   **Performers:** `id`, `name`, `genre`.
-   **Tickets:** `id`, `event_id`, `seat_number`, `price`, `status` (AVAILABLE, RESERVED, BOOKED), `user_id`.

### 2. Distributed Locking (Redis)
-   **Key Pattern:** `ticket_lock:{ticket_id}`
-   **Value:** `user_id`
-   **TTL:** 600 seconds (10 minutes)
-   **Logic:**
    -   `SETNX` to acquire lock.
    -   If successful, update Ticket status to RESERVED in Postgres.
    -   If failed (lock exists), return 409 Conflict.

### 3. API Contract (Simplified)
-   `GET /events`: List events with filters.
-   `POST /bookings/reserve`: Body `{ ticket_id, user_id }`. Returns 200 OK (Locked) or 409 Conflict.
-   `POST /bookings/confirm`: Body `{ ticket_id, user_id, payment_token }`. Finalizes purchase.

## Out of Scope
-   Real payment processing (Stripe integration stubbed).
-   User authentication/Profile management (Hardcoded user IDs for PoC).
-   Complex seat map rendering (List of seats is sufficient).
