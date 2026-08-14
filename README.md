# Go Workout Tracker

A RESTful fitness workout tracker built with Go and PostgreSQL. Users can securely manage workouts, exercises, and exercise sets, then view workout history and training statistics.

Project inspiration: [roadmap.sh Fitness Workout Tracker](https://roadmap.sh/projects/fitness-workout-tracker)

## Features

* **Workout management** — Create, view, update, and delete workouts.
* **Exercise management** — Create, view, update, and delete exercises.
* **Exercise-set tracking** — Record weight, repetitions, and units for exercises within a workout.
* **Workout history and reports** — View workout history and training statistics, including total sets, repetitions, and volume.
* **User authentication** — Register and log in using JWT-based authentication.
* **Refresh-token rotation** — Refresh access tokens and revoke refresh tokens.
* **Resource authorization** — Users can only access resources they are authorized to access.
* **RESTful API** — Versioned endpoints under `/api/v1`.
* **API documentation** — Interactive Swagger UI with generated OpenAPI documentation.
* **Testing** — Handler, authentication, and database-backed API tests.

## Architecture

The API follows a simple layered request flow:

```text
Client
  ↓
HTTP Request
  ↓
Router
  ↓
Middleware / Authentication
  ↓
HTTP Handler
  ↓
SQL Queries (sqlc)
  ↓
PostgreSQL
  ↓
HTTP Response
```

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

The application uses PostgreSQL with the following main tables:

### `users`

Stores user accounts, email addresses, and securely hashed passwords.

### `workouts`

Stores workouts created by users, including the workout name and optional comment.

### `refresh_tokens`

Stores refresh tokens, expiration timestamps, and revocation status.

### `exercises`

Stores exercises available through the API. The API also supports administrator-created exercises.

### `exercise_sets`

Associates exercises with workouts and records repetitions, weight, and unit.

### Relationships

```text
User
 ├── Workouts
 │    └── Exercise Sets
 │         └── Exercise
 │
 └── Refresh Tokens
```
A user can have many workouts and refresh tokens. A workout can contain many exercise sets, while an exercise can be referenced by many exercise sets.

## Tech Stack

| Technology   | Purpose                       |
| ------------ | ----------------------------- |
| Go 1.25      | Backend API                   |
| PostgreSQL   | Relational database           |
| `net/http`   | HTTP server and routing       |
| JWT          | Access-token authentication   |
| Argon2id     | Password hashing              |
| sqlc         | Type-safe SQL code generation |
| Goose        | Database migrations           |
| Swaggo       | Swagger/OpenAPI documentation |
| Go `testing` | Automated testing             |


## Authentication

Authentication uses short-lived JWT access tokens and refresh tokens.

```text
Register / Login
       ↓
Access Token + Refresh Token
       ↓
Authenticated API Request
       ↓
JWT Validation
       ↓
Authorized Resource Access
```

Refresh tokens can be rotated and revoked to prevent continued use of invalidated tokens.

Passwords are hashed using **Argon2id** rather than being stored in plaintext.

## API Documentation

Start the application:

```bash
go run .
```


After starting the server:

- Swagger UI: [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)
- OpenAPI JSON: [http://localhost:8080/swagger/doc.json](http://localhost:8080/swagger/doc.json)
- OpenAPI YAML: [`docs/swagger.yaml`](docs/swagger.yaml)


## API Endpoints

| Area           | Endpoints                                                         |
| -------------- | ----------------------------------------------------------------- |
| Authentication | `POST /api/v1/auth/register`                                      |
|                | `POST /api/v1/auth/login`                                         |
|                | `POST /api/v1/auth/refresh`                                       |
|                | `POST /api/v1/auth/revoke`                                        |
| Users          | `PATCH /api/v1/users/email`                                       |
|                | `PATCH /api/v1/users/password`                                    |
| Workouts       | `POST /api/v1/workouts`                                           |
|                | `GET /api/v1/workouts`                                            |
|                | `GET /api/v1/workouts/{workoutID}`                                |
|                | `PUT /api/v1/workouts/{workoutID}`                                |
|                | `DELETE /api/v1/workouts/{workoutID}`                             |
| Exercises      | `POST /api/v1/exercises`                                          |
|                | `GET /api/v1/exercises`                                           |
|                | `PUT /api/v1/exercises/{exerciseID}`                              |
|                | `DELETE /api/v1/exercises/{exerciseID}`                           |
| Exercise Sets  | `POST /api/v1/workouts/{workoutID}/exercises/{exerciseID}/sets`   |
|                | `PATCH /api/v1/workouts/{workoutID}/exercises/{exerciseID}/sets`  |
|                | `DELETE /api/v1/workouts/{workoutID}/exercises/{exerciseID}/sets` |
|                | `GET /api/v1/workouts/{workoutID}/sets`                           |
| Reports        | `GET /api/v1/history`                                             |
|                | `GET /api/v1/report`                                              |



## Setup

### Prerequisites

* Go 1.25.0 or later
* PostgreSQL
* Goose CLI

### 1. Clone the repository

```bash
git clone <repository-url>
cd tracker
```

### 2. Install dependencies

```bash
go mod download
```

3. Database Setup & Migrations
   
This project uses PostgreSQL for data storage and `goose` for managing database migrations.

### 3. Create the PostgreSQL database

Using `createdb`:

```bash
createdb databaseName
```

Or using `psql`:

```sql
CREATE DATABASE databaseName;
```

### 4. Configure environment variables

Create a `.env` file in the project root:

```env
PORT=8080
DB_URL=postgres://<username>:<password>@localhost:5432/<database>?sslmode=disable
PLATFORM=dev
SECRET_STRING=<long-random-secret>
```

Do not commit `.env` or real secrets to version control.

### 5. Install Goose

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```

Make sure Go's binary directory is included in your `PATH`.

### 6. Run database migrations

Goose does not automatically load `.env`, so export `DB_URL` before running migrations:

```bash
export DB_URL='postgres://<username>:<password>@localhost:5432/<database>?sslmode=disable'
```

Apply migrations:

```bash
goose -dir sql/schema postgres "$DB_URL" up
```

Check migration status:

```bash
goose -dir sql/schema postgres "$DB_URL" status
```

Roll back the most recent migration:

```bash
goose -dir sql/schema postgres "$DB_URL" down
```

### 7. Start the API

```bash
go run .
```

The API will be available at:

```text
http://localhost:8080
```

## Database Migrations

Database schema changes are managed with Goose.

Migration files are located in:

```text
sql/schema/
```

Each migration contains both `Up` and `Down` operations so schema changes can be applied and rolled back.

## Testing
The project uses Go's built-in testing framework.

Run all tests :
```bash
go test ./...
```

Database-backed tests load `.env.test`. Configure it with a separate test database:

```env
TEST_DB_URL=postgres://<username>:<password>@localhost:5432/<test_database>?sslmode=disable
PLATFORM=dev
```

### Test Coverage

* Password hashing and verification
* JWT creation and validation
* User registration
* User login
* Access-token refresh
* Refresh-token revocation
* Workout CRUD operations
* Exercise CRUD operations
* Exercise-set operations
* Authorization and invalid-resource access
* HTTP handler responses

## Development

Generate database code with sqlc after modifying SQL queries or database models:

```bash
sqlc generate
```

Generate Swagger documentation after modifying API annotations:

```bash
swag init
```

Run the application:

```bash
go run .
```

Run tests:

```bash
go test ./...
```


## Project Status

This project was built as a backend-focused portfolio project to practice:

- Go HTTP server development
- REST API design
- PostgreSQL database design
- SQL and relational data modeling
- Authentication and authorization
- JWT and refresh-token management
- Database migrations
- Type-safe SQL with sqlc
- API documentation with OpenAPI
- Automated API testing

## Future Improvements

* **Workout scheduling** — Allow users to schedule workouts for specific dates and times, with support for recurring workouts and time zones.
* **Resource-based authorization** — Strengthen authorization checks so users can only access or modify resources associated with their account.
* **Exercise history** — Track performance for individual exercises over time, including weight, repetitions, volume, and personal records.
* **Progress tracking** — Add statistics and trends for workout volume, frequency, and exercise performance.
* **Pagination and filtering** — Add pagination, sorting, and filtering to workout history, exercises, and reports.
* **Improved API validation** — Add more comprehensive request validation and consistent error responses across endpoints.
* **Rate limiting** — Protect authentication and other sensitive endpoints from excessive requests.
* **Structured logging** — Add structured application logs for easier debugging and monitoring.
* **Integration testing** — Expand database-backed integration tests to cover more complete API workflows.
* **API performance** — Profile database queries and optimize frequently used endpoints as the application grows.
* **Deployment** — Containerize the application with Docker and deploy the API and PostgreSQL database to a cloud environment.
* **CI/CD** — Add automated testing, linting, and build checks through a CI/CD pipeline.


## Author

[Thuvii](https://github.com/Thuvii)

