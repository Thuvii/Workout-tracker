package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"tracker/internal/database"

	"github.com/joho/godotenv"
)

// ///////////////////////////
// HELPER FUNCTION

// SET UP DATABASE AND APICONFIG
func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()

	err := godotenv.Load(".env.test")
	if err != nil {
		t.Fatalf("Error loading .env.test file: %v", err)
	}
	dbURL := os.Getenv("TEST_DB_URL")
	if dbURL == "" {
		t.Skip("TEST_DB_URL not set, skipping integration test")
	}
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	return db
}

func setUpApi(t *testing.T) *apiConfig {
	db := setupTestDB(t)
	cfg := &apiConfig{
		db:        db,
		dbQueries: database.New(db),
		platform:  "dev",
	}
	return cfg
}

// RESET DATABASE
func (cfg *apiConfig) resetDB(t *testing.T, db *sql.DB) {
	t.Helper()

	req := httptest.NewRequest("POST", "/admin/reset", nil)
	rec := httptest.NewRecorder()
	cfg.handleReset(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Expected %d, got %d", http.StatusOK, rec.Code)
		t.Fatalf("reset failed: status=%d body=%s",
			rec.Code,
			rec.Body.String())
	}
}

// REGISTER AND LOGIN HELPER
func registerUserTest(t *testing.T, cfg *apiConfig, userBody string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(userBody))
	rec := httptest.NewRecorder()

	cfg.usersRegisterHandler(rec, req)

	return rec
}

func setHeaderAuthTest(t *testing.T, req *http.Request, token string) {
	t.Helper()
	req.Header.Set("Authorization", "Bearer "+token)
}

func loginUserTest(t *testing.T, cfg *apiConfig, userBody string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(userBody))
	rec := httptest.NewRecorder()

	cfg.usersLoginHandler(rec, req)

	return rec
}

// CREATE USER HELPER
func createUserTest(t *testing.T, cfg *apiConfig, userBody string) LoginResp {
	t.Helper()
	registerUserTest(t, cfg, userBody)
	rec := loginUserTest(t, cfg, userBody)
	login := LoginResp{}
	err := json.NewDecoder(rec.Body).Decode(&login)
	if err != nil {
		t.Fatal("Fail to deocde response body")
		return LoginResp{}
	}
	return login

}

// CREATE WORKOUT HELPER
func createWorkoutTest(t *testing.T, cfg *apiConfig, workoutBody, token string) Workout {
	t.Helper()
	reqCreate := httptest.NewRequest("POST", "/api/v1/workouts", strings.NewReader(workoutBody))
	reqCreate.Header.Set("Authorization", "Bearer "+token)
	recCreate := httptest.NewRecorder()
	cfg.createWorkoutsHandler(recCreate, reqCreate)
	workout := Workout{}
	err := json.NewDecoder(recCreate.Body).Decode(&workout)
	if err != nil {
		t.Fatal("Fail to deocde response body")
		return Workout{}
	}
	return workout

}

// CREATE EXERCISE HELPER
func createExerciseTest(t *testing.T, cfg *apiConfig, exerciseBody, token string) Exercise {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/exercies", strings.NewReader(exerciseBody))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	cfg.createExerciseHandler(rec, req)
	exercise := Exercise{}
	err := json.NewDecoder(rec.Body).Decode(&exercise)
	if err != nil {
		t.Fatal("Fail to decode response body")
		return Exercise{}
	}
	return exercise
}

// CREATE EXERCISE SETS HELPER
func createExerciseSetTest(t *testing.T, cfg *apiConfig, body, token, workoutID, exerciseID string) ExerciseSet {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/workouts/{workoutID}/exercises/{exerciseID}/sets", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	if workoutID != "" {
		req.SetPathValue("workoutID", workoutID)
	}
	if exerciseID != "" {
		req.SetPathValue("exerciseID", exerciseID)
	}
	rec := httptest.NewRecorder()

	cfg.createExerciseSetsHandler(rec, req)
	set := ExerciseSet{}
	err := json.NewDecoder(rec.Body).Decode(&set)
	if err != nil {
		t.Fatal("Fail to decode response body")
		return ExerciseSet{}
	}
	return set
}
