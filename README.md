# Manufacturing Inventory Event Streamer

![Manufacturing Control Dashboard](https://github.com/user-attachments/assets/placeholder)<!-- Replace with actual screenshot when pushed -->

A production-ready event-driven architecture demonstrating CQRS and live event streaming, built with Go, React, Kafka, Redis, and PostgreSQL.

## 🚀 Architecture Overview

This project implements a robust inventory processing and costing pipeline mimicking high-throughput manufacturing environments.

*   **API Service (Go)**: Receives synchronous HTTP requests for inventory mutations (Receiving or Consuming parts). It validates requests and publishes asynchronous `inventory.events` to Kafka.
*   **Consumer Worker (Go)**: A distinct background daemon that actively polls Kafka for events. It manages the Command Query Responsibility Segregation (CQRS) Write Model by updating materialized views in PostgreSQL securely and invalidating hot caches in Redis.
*   **Cost Engine (Go)**: Computes real-time BOM (Bill of Materials) valuations using the Cache-Aside pattern via Redis and PostgreSQL.
*   **Frontend (React + Vite + Tailwind)**: A modern, real-time control dashboard allowing manual event dispatching and visual tracking of processing speed and cache hits vs database queries.

### Tech Stack
*   **Backend**: Go
*   **Frontend**: React (TypeScript), Vite, Tailwind CSS, Lucide Icons
*   **Event Broker**: Apache Kafka & Zookeeper
*   **Database**: PostgreSQL
*   **Cache**: Redis
*   **Infrastructure**: Docker, Docker Compose, Kubernetes

## 📦 Getting Started

### Prerequisites
*   [Docker](https://docs.docker.com/get-docker/) & Docker Compose
*   [Make](https://www.gnu.org/software/make/) (Optional, but recommended)

### Running Locally

The easiest way to bootstrap the entire environment (API, Consumer worker, Frontend, DB, Cache, and Kafka) is via Docker Compose:

```bash
# Using Make
make up

# Or using plain Docker Compose
docker-compose up -d --build
```

### Accessing the System
- **Frontend Dashboard**: `http://localhost:3000`
- **Go API Server**: `http://localhost:8080`

### Useful Commands (via Makefile)

*   `make setup` - Not required, runs automatically with docker-compose.
*   `make up` - Boots the entire infrastructure.
*   `make down` - Tears down the infrastructure and removes volumes.
*   `make logs` - Tails logs for all containers.
*   `make logs-api` - Tails logs solely for the API.
*   `make test` - Runs backend tests.

## 📁 Directory Structure

``` text
.
├── cmd/
│   ├── api/          # Go API service entrypoint
│   └── consumer/     # Go Kafka consumer worker entrypoint
├── deploy/
│   └── k8s/          # Kubernetes manifests for deploying the system
├── frontend/         # React SPA (Vite + Tailwind)
├── internal/
│   ├── config/       # Environment loading
│   ├── kafka/        # Producer/Consumer wrapper implementations
│   ├── models/       # Shared Go types and DTOs
│   ├── repository/   # Data layer (Postgres & Redis)
│   └── service/      # Business logic and CQRS handling
├── migrations/       # SQL schemas
└── docker-compose.yml
```

## 🧠 Design Patterns Showcased

1.  **CQRS (Command Query Responsibility Segregation)**: Read schemas are separated from the write pipeline for optimized high-throughput ingest.
2.  **Event-Driven Architecture**: Decoupling API request validation from heavy database writes using Apache Kafka.
3.  **Cache Aside**: Heavy compute (like total inventory BOM valuation) targets an aggressive Redis caching layer before falling back to PostgreSQL.

## 🤝 License
MIT
