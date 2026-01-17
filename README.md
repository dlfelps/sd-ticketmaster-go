# Ticketmaster PoC

A high-performance Proof of Concept for an event ticketing system, demonstrating atomic reservations and distributed locking to handle high-concurrency booking scenarios.

## 🚀 Features

*   **Event Discovery:** Browse events, venues, and performers.
*   **Atomic Booking:** Prevents double-booking using Redis distributed locks.
*   **Concurrency Handling:** Robust handling of simultaneous reservation requests.
*   **Reservation Timer:** Temporary hold on tickets before final confirmation.

## 🛠️ Tech Stack

*   **Backend:** Go (Golang)
*   **Database:** PostgreSQL 15
*   **Caching/Locking:** Redis 7
*   **Frontend:** React (Vite) + TypeScript + Tailwind CSS
*   **Infrastructure:** Docker & Docker Compose

## 📋 Prerequisites

*   [Docker](https://www.docker.com/) & Docker Compose
*   [Go](https://go.dev/) (1.21+)
*   [Node.js](https://nodejs.org/) (18+)

## ⚡ Getting Started

### 1. Start Infrastructure
Start the PostgreSQL and Redis containers:
```bash
docker-compose up -d
```

### 2. Initialize Database
Apply the schema and seed mock data:
```bash
# Windows (PowerShell)
Get-Content migrations\001_initial_schema.sql | docker exec -i ticketmaster-postgres psql -U user -d ticketmaster

# Linux/Mac
cat migrations/001_initial_schema.sql | docker exec -i ticketmaster-postgres psql -U user -d ticketmaster
```

### 3. Run Backend API
The backend runs on `http://localhost:8080`.
```bash
go run cmd/api/main.go
```

### 4. Run Frontend Client
The frontend runs on `http://localhost:5173`.
```bash
cd frontend
npm install
npm run dev
```

## 🔌 API Endpoints

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/events` | List all events |
| `GET` | `/tickets?event_id={id}` | Get tickets for an event |
| `POST` | `/bookings/reserve` | Reserve a ticket (Atomic) |
| `POST` | `/bookings/confirm` | Confirm purchase |

## 🧪 Running Tests
Run the integration tests to verify the end-to-end flow:
```bash
go test ./tests/... -v
```
