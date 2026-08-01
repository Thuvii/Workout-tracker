package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"tracker/internal/database"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	dbQueries      *database.Queries
	db             *sql.DB
	platform       string
	secret         string
}

func main() {
	godotenv.Load()
	// get secret string for jwts
	secret_string := os.Getenv("SECRET_STRING")
	if secret_string == "" {
		log.Fatal("SECRET_STRING is required")
	}

	// connect to database
	db_URL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", db_URL)
	if err != nil {
		log.Fatal(err)

	}
	dbQueries := database.New(db)

	//get platform
	role := os.Getenv("PLATFORM")
	if role == "" {
		log.Fatal("ROLE must be set")
	}
	cfg := &apiConfig{
		dbQueries: dbQueries,
		platform:  role,
		secret:    secret_string,
		db:        db,
	}

	const port = "8080"
	mux := http.NewServeMux()

	// READINESS
	mux.Handle("/app/", cfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir("./app")))))
	mux.HandleFunc("GET /admin/metrics", cfg.hitsHandler)
	mux.HandleFunc("POST /admin/reset", cfg.handleReset)
	mux.HandleFunc("GET /admin/decode", testDecodeJson)

	// authentication
	mux.HandleFunc("POST /api/v1/auth/register", cfg.handlerUsersRegister)
	mux.HandleFunc("POST /api/v1/auth/login", cfg.handleUsersLogin)
	mux.HandleFunc("PATCH /api/v1/auth/email", cfg.updateUserEmail)
	mux.HandleFunc("PATCH /api/v1/auth/password", cfg.updateUserPassword)

	// token
	mux.HandleFunc("POST /api/v1/refresh", cfg.refreshTokenHandler)
	mux.HandleFunc("POST /api/v1/revoke", cfg.revokeRefreshTokenHandler)

	//workouts
	mux.HandleFunc("POST /api/v1/workouts", cfg.createWorkouts)
	mux.HandleFunc("GET /api/v1/workouts", cfg.getAllWorkouts)
	mux.HandleFunc("GET /api/v1/workouts/{workoutID}", cfg.getWorkoutByID)
	mux.HandleFunc("DELETE /api/v1/workouts/{workoutID}", cfg.deleteWorkoutbyID)

	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}
	log.Printf("Serving on port: %s\n", port)
	log.Fatal(server.ListenAndServe())

}
