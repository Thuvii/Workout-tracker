# Go Workout Tracker

A RESTful fitness workout tracker built with Go and PostgreSQL. Users can securely manage workouts, exercises, and exercise sets, then view workout history and training statistics.

Project inspiration: [roadmap.sh Fitness Workout Tracker](https://roadmap.sh/projects/fitness-workout-tracker)

## Features

- Workout management: create, view, update, and delete workouts.
- Exercise management: create, view, update, and delete exercises.
- Exercise-set tracking: record weight, repetitions, and units for each exercise in a workout.
- Workout history and reports: view workout details and summary statistics, including total sets, repetitions, and volume.
- User authentication: register and log in using JWT-based authentication.
- Refresh-token rotation: refresh access tokens and revoke refresh tokens.
- Resource-based authorization: users can access only their own workouts, exercises, sets, and reports.
- RESTful API: versioned endpoints under `/api/v1`.
- API documentation: interactive Swagger UI and generated OpenAPI specifications.
- Testing: handler and authentication tests.

## Project Structure

```text
.
├── app/                    # Static frontend/demo files
├── docs/                   # Generated Swagger/OpenAPI documentation
├── internal/
│   ├── auth/               # Password hashing and JWT helpers
│   └── database/           # sqlc-generated database code and models
├── sql/
│   ├── queries/            # SQL queries used by sqlc
│   └── schema/             # Goose PostgreSQL migrations
├── main.go                 # Application setup and route registration
├── *Handler.go             # HTTP handlers
├── *_test.go               # Handler and auth tests
├── sqlc.yaml               # sqlc configuration
└── go.mod                  # Go module dependencies
```

## Database Schema

- `users`: user accounts, email addresses, and hashed passwords.
- `workouts`: workouts created by a user, including a name and optional comment.
- `refreshToken`: refresh tokens, expiration timestamps, and revocation status.
- `exercises`: exercises available to users; the API also supports admin-created exercises.
- `exerciseSets`: joins a workout with an exercise and records repetitions, weight, and unit.

Relationships:

- A user has many workouts and refresh tokens.
- A workout has many exercise sets.
- An exercise can belong to many exercise sets.

## Tech Stack

- Go 1.25.0
- PostgreSQL
- JWT authentication
- Argon2id password hashing
- [Goose](https://github.com/pressly/goose) for database migrations
- sqlc for type-safe SQL query code
- Swagger/OpenAPI via Swaggo
- Go's built-in `testing` package

## Setup

### Prerequisites

- Go 1.25.0 or later
- PostgreSQL
- Goose CLI

### Installation

1. Clone the repository and enter it:

   ```bash
   git clone <repository-url>
   cd tracker
   ```

2. Download Go dependencies:

   ```bash
   go mod download
   ```

3. Database Setup & Migrations
   
This project uses PostgreSQL for data storage and `goose` for managing database migrations.

### 3.1. Create the Database

```bash
createdb "databaseName"

Or via psql:

CREATE DATABASE "databaseName";
```

4. Install the Goose CLI:

   ```bash
   go install github.com/pressly/goose/v3/cmd/goose@latest
   ```

   Ensure Go's bin directory is on your `PATH` before continuing.

5. Create a PostgreSQL database, then create a `.env` file in the project root:

   ```env
   PORT=8080
   DB_URL=postgres://<username>:<password>@localhost:5432/<database>?sslmode=disable
   PLATFORM=dev
   SECRET_STRING=<long-random-secret>
   ```

6. Apply database migrations. Goose does not load `.env` automatically, so export `DB_URL` in your shell first:

   ```bash
   export DB_URL='postgres://<username>:<password>@localhost:5432/<database>?sslmode=disable'
   goose -dir sql/schema postgres "$DB_URL" up
   ```

7. Start the API:

   ```bash
   go run .
   ```

### Database Migrations

Migration files live in `sql/schema` and use Goose's `Up` and `Down` format.

```bash
# Show the current migration version and pending migrations
goose -dir sql/schema postgres "$DB_URL" status

# Apply pending migrations
goose -dir sql/schema postgres "$DB_URL" up

# Roll back the most recently applied migration
goose -dir sql/schema postgres "$DB_URL" down
```

## API Documentation

After starting the server:

- Swagger UI: [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)
- OpenAPI JSON: [http://localhost:8080/swagger/doc.json](http://localhost:8080/swagger/doc.json)
- OpenAPI YAML: [`docs/swagger.yaml`](docs/swagger.yaml)

## Main Endpoints

| Area | Endpoints |
| --- | --- |
| Authentication | `POST /api/v1/auth/register`, `POST /api/v1/auth/login`, `POST /api/v1/auth/refresh`, `POST /api/v1/auth/revoke` |
| Users | `PATCH /api/v1/users/email`, `PATCH /api/v1/users/password` |
| Workouts | `POST/GET /api/v1/workouts`, `GET/PUT/DELETE /api/v1/workouts/{workoutID}` |
| Exercises | `POST/GET /api/v1/exercises`, `PUT/DELETE /api/v1/exercises/{exerciseID}` |
| Exercise sets | `POST/PATCH/DELETE /api/v1/workouts/{workoutID}/exercises/{exerciseID}/sets`, `GET /api/v1/workouts/{workoutID}/sets` |
| Reports | `GET /api/v1/history`, `GET /api/v1/report` |

## Testing

Run the test suite:

```bash
go test ./...
```

Database-backed tests load `.env.test`. Configure it with a separate test database:

```env
TEST_DB_URL=postgres://<username>:<password>@localhost:5432/<test_database>?sslmode=disable
PLATFORM=dev
```

### Test Coverage

- Authentication helpers: password hashing and JWT handling
- Authentication handlers: registration, login, token refresh, and token revocation
- Workout handlers
- Exercise handlers
- Exercise-set handlers

## Author

[Thuvii](https://github.com/Thuvii)
