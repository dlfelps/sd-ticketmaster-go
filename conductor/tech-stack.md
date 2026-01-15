# Technology Stack

## Backend
- **Language:** Go (Golang) - Chosen for its high performance, strong concurrency primitives (goroutines), and suitability for distributed microservices.
- **Framework:** Standard Library + `chi` or `gin` for routing - Keeping the core lean while providing efficient RESTful API management.

## Database & State Management
- **Primary Database:** PostgreSQL - Used for storing ACID-compliant event, venue, and performer metadata, as well as final booking records.
- **Distributed Lock / Cache:** Redis - Manages temporary ticket reservations with a 10-minute TTL to ensure high-performance concurrency control and automatic lock expiration.

## Frontend
- **Framework:** React (TypeScript) - For building a responsive, developer-centric interface.
- **Styling:** Tailwind CSS or Bootstrap - To provide a clean, functional layout focused on visualizing system state and API interactions.

## Infrastructure (PoC)
- **Containerization:** Docker & Docker Compose - To orchestrate the microservices (Event, Search, Booking), PostgreSQL, and Redis locally.