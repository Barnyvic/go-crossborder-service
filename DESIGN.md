# Design Documentation - Crossborder Service

## Architecture
This project follows **Clean Architecture** principles to ensure separation of concerns, scalability, and testability.

### Layers
1.  **Domain Layer (`internal/domain`)**:
    *   Contains the core business entities (`User`, `Wallet`, `Transaction`).
    *   Defines interfaces for Repositories and Services.
    *   No external dependencies.

2.  **Service Layer (`internal/service`)**:
    *   Contains the business logic (Use Cases).
    *   `AuthService`: Handles user registration and login. Uses **RS256** JWTs with **Access (15m)** and **Refresh (7d)** tokens.
    *   `TransactionService`: Handles money transfer logic, validation, and orchestration.
    *   `ExchangeService`: Handles currency conversion rates with Caching.

3.  **Repository Layer (`internal/repository`)**:
    *   Implements the storage interface using **PostgreSQL** and **GORM**.
    *   Handles database operations.

4.  **Infrastructure Layer (`internal/infrastructure`)**:
    *   **Redis**: Used for Caching (Exchange Rates) and Queues (Transaction Processing).
    *   **ExchangeRateProvider**: Adapter for external API (Mocked).
    *   **Queue**: Adapter for message queue (Redis Lists).

5.  **Delivery Layer (`internal/delivery/http`)**:
    *   **Echo** framework for REST API.
    *   Handles HTTP requests, validation, and response formatting.

## Scalability & Performance Patterns

### 1. Asynchronous Transaction Processing (Queues)
*   **Pattern**: Producer-Consumer / Worker Queue.
*   **Implementation**: When a user initiates a transfer, the API validates the request, deducts the sender's balance (optimistic/pessimistic locking), creates a `PENDING` transaction, and pushes it to a **Redis Queue**.
*   **Benefit**: The API responds quickly. A background worker (subscriber) picks up the transaction and processes the credit to the receiver. This allows the system to handle high write throughput (10,000+ users) without blocking HTTP threads.

### 2. Caching (Redis)
*   **Pattern**: Cache-Aside.
*   **Implementation**: Exchange rates are fetched from an external provider and cached in Redis for 10 minutes.
*   **Benefit**: Reduces latency and load on external APIs.

### 3. Database Design
*   **PostgreSQL** is used for ACID compliance, critical for financial data.
*   **GORM** is used for ORM, but raw SQL or optimized queries can be used for hot paths.

## How to Run
1.  **Start Infrastructure**: `docker-compose up -d`
2.  **Run Application**: `go run cmd/api/main.go`
