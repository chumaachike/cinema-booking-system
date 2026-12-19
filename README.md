# Cinema Booking System

A scalable cinema ticket reservation backend built with Go, PostgreSQL, Redis and RabbitMQ.

## Technology Stack

- **Go** — Backend API and business logic
- **PostgreSQL** — Persistent data storage
- **Redis** — Caching and temporary seat reservations
- **RabbitMQ** — Asynchronous message processing
- **Docker Compose** — Local development infrastructure
- **golang-migrate** — Database schema management

## Documentation

- [System Requirements](docs/requirements.md)
- [Capacity Estimation](docs/capacity-estimation.md)
- [System Architecture](docs/architecture.md)
- [Consistency Guarantees](docs/consistency.md)

## Getting Started

### Prerequisites

Ensure the following tools are installed:

- Go
- Docker and Docker Compose
- GNU Make
- golang-migrate with PostgreSQL support

### Environment Configuration

Create a `.env` file in the project root and configure the required environment variables, including `DATABASE_URL`.

Do not commit the `.env` file to version control.

### Start Infrastructure

Start the infrastructure services:

`docker compose up -d`

Verify that the containers are running:

`docker compose ps`

Stop the infrastructure services:

`docker compose down`

## Database Migrations

Database schema changes are managed using golang-migrate. All migration files are stored in the `migrations/` directory.

Migrations are executed independently of application startup.

### Install Migration CLI

`go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest`

Ensure the Go binary directory is available on your system PATH.

### Migration Commands

| Command | Description |
|---|---|
| `make migrate-create name=create_movies` | Generate a new migration |
| `make migrate-up` | Apply all pending migrations |
| `make migrate-down` | Roll back the latest migration |
| `make migrate-version` | Display the current migration version |
| `make migrate-force version=1` | Manually set the migration version |

### Migration Workflow

1. Generate a migration using `make migrate-create`.
2. Define the schema changes in the `.up.sql` file.
3. Define the corresponding rollback in the `.down.sql` file.
4. Apply the migration using `make migrate-up`.
5. Verify the schema changes.
6. Test the rollback using `make migrate-down`.
7. Reapply the migration and commit both SQL files.

### Migration Guidelines

- Every migration must include an up and down SQL file.
- Do not modify migrations already applied to shared environments.
- Test migrations against a local development database before deployment.
- Use `migrate-force` only when recovering from a failed migration.
- Rolling back a migration may result in data loss.

## Project Status

Currently in the database design and persistence implementation phase.
 
The system architecture has been documented, and database migration infrastructure has been configured.