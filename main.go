package main

import (
	"database/sql"
	"fmt"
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
	fmt.Println("Hello, World!")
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

	port := os.Getenv("PORT")
	mux := http.NewServeMux()

	// READINESS
	mux.Handle("/app/", cfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir("./app")))))
	mux.HandleFunc("GET /admin/metrics", cfg.hitsHandler)
	mux.HandleFunc("POST /admin/reset", cfg.handleReset)

	// authentication
	mux.HandleFunc("POST /api/v1/auth/register", cfg.usersRegisterHandler)
	mux.HandleFunc("POST /api/v1/auth/login", cfg.usersLoginHandler)
	mux.HandleFunc("PATCH /api/v1/users/email", cfg.updateUserEmailHandler)
	mux.HandleFunc("PATCH /api/v1/users/password", cfg.updateUserPasswordHandler)

	// token
	mux.HandleFunc("POST /api/v1/auth/refresh", cfg.refreshTokenHandler)
	mux.HandleFunc("POST /api/v1/auth/revoke", cfg.revokeRefreshTokenHandler)

	//workouts
	mux.HandleFunc("POST /api/v1/workouts", cfg.createWorkoutsHandler)
	mux.HandleFunc("GET /api/v1/workouts", cfg.getAllWorkoutsHandler)
	mux.HandleFunc("GET /api/v1/workouts/{workoutID}", cfg.getWorkoutByIDHandler)
	mux.HandleFunc("DELETE /api/v1/workouts/{workoutID}", cfg.deleteWorkoutbyIDHandler)

	//exercises
	mux.HandleFunc("POST /api/v1/exercises", cfg.createExerciseHandler)
	mux.HandleFunc("GET /api/v1/exercises", cfg.getExercisesHandler)
	mux.HandleFunc("PUT /api/v1/exercises/{exerciseID}", cfg.updateExercisesHandler)
	mux.HandleFunc("POST /api/v1/exercises/{exerciseID}", cfg.createExerciseHandler)

	//exerciseSets
	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}
	log.Printf("Serving on port: %s\n", port)
	log.Fatal(server.ListenAndServe())

}
