package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
	"tracker/internal/database"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

// ///////////////////////////
// HELPER FUNCTION

func setupTestDB(t *testing.T) *sql.DB {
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

func (cfg *apiConfig) resetDB(t *testing.T, db *sql.DB) {
	req := httptest.NewRequest("POST", "/admin/reset", nil)
	rec := httptest.NewRecorder()
	cfg.handleReset(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("reset failed: status=%d body=%s",
			rec.Code,
			rec.Body.String())
	}
}

// ////////////////////////////
// TEST REGISTER USER
func TestHandlerRegister(t *testing.T) {
	db := setupTestDB(t)
	cfg := &apiConfig{
		db:        db,
		dbQueries: database.New(db),
		platform:  "dev",
	}

	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name:       "valid info",
			body:       `{"email": "user2@gmail.com", "password": "4321"}`,
			wantStatus: http.StatusCreated,
		},
		{
			name:       "no password",
			body:       `{"email": "user4@gmail.com", "password": ""}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "no email",
			body:       `{"email":"", "password":"1234"}`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg.resetDB(t, db)

			req := httptest.NewRequest("POST", "/api/v1/auth/register", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			cfg.handlerUsersRegister(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("%s: expected %d, got %d", tt.name, tt.wantStatus, rec.Code)
			}
		})
	}

}

func TestHandlerLogin(t *testing.T) {
	db := setupTestDB(t)
	cfg := &apiConfig{
		db:        db,
		dbQueries: database.New(db),
		platform:  "dev",
	}

	tests := []struct {
		name         string
		registerBody string
		loginBody    string
		wantStatus   int
	}{
		{
			name:         "valid login",
			registerBody: `{"email": "user2@gmail.com", "password": "4321"}`,
			loginBody:    `{"email": "user2@gmail.com", "password": "4321"}`,
			wantStatus:   http.StatusOK,
		},
		{
			name:         "wrong password",
			registerBody: `{"email": "user2@gmail.com", "password": "4321"}`,
			loginBody:    `{"email": "user2@gmail.com", "password": "1234"}`,
			wantStatus:   http.StatusUnauthorized,
		},
		{
			name:         "invalid email",
			registerBody: `{"email": "user2@gmail.com", "password": "4321"}`,
			loginBody:    `{"email": "wronguser1@gmail.com", "password": "4321"}`,
			wantStatus:   http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg.resetDB(t, db)

			reqRegister := httptest.NewRequest("POST", "/api/v1/auth/register", strings.NewReader(tt.registerBody))
			recRegister := httptest.NewRecorder()
			cfg.handlerUsersRegister(recRegister, reqRegister)

			reqLogin := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(tt.loginBody))
			recLogin := httptest.NewRecorder()
			cfg.handleUsersLogin(recLogin, reqLogin)

			if recLogin.Code != tt.wantStatus {
				t.Fatalf("%s: expected %d, got %d", tt.name, tt.wantStatus, recLogin.Code)
			}

		})
	}
}

/////////////////////////////////
// TEST CREATE WORKOUT

func TestCreateWorkout(t *testing.T) {
	db := setupTestDB(t)
	cfg := &apiConfig{
		dbQueries: database.New(db),
		db:        db,
		platform:  "dev",
	}

	type Workout struct {
		ID        uuid.UUID `json:"id"`
		Name      string    `json:"name"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Comment   string    `json:"comment"`
	}

	type Login struct {
		Token string `json:"token"`
	}

	mockReq := httptest.NewRequest("POST", "/api/v1/auth/register", strings.NewReader(`{"email":"mockUser@gmail.com","password":"1234"}`))
	mockRec := httptest.NewRecorder()
	cfg.handlerUsersRegister(mockRec, mockReq)

	tests := []struct {
		name         string
		registerBody string
		loginBody    string
		body         string
		wantStatus   int
	}{
		{
			name:         "valid information",
			registerBody: `{"email":"user1@gmail.com","password":"1234"}`,
			loginBody:    `{"email":"user1@gmail.com","password":"1234"}`,
			body:         `{"name":"workout1", "comment":"be careful for those strap"}`,
			wantStatus:   http.StatusCreated,
		},
		{
			name:         "wrong user",
			registerBody: `{"email":"user1@gmail.com","password":"1234"}`,
			loginBody:    `{"email":"mockUser@gmail.com","password":"1234"}`,
			body:         `{"name":"workout2", "comment":""}`,
			wantStatus:   http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg.resetDB(t, db)

			reqRegister := httptest.NewRequest("POST", "/api/v1/auth/register", strings.NewReader(tt.registerBody))
			recRegister := httptest.NewRecorder()
			cfg.handlerUsersRegister(recRegister, reqRegister)

			reqLogin := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(tt.loginBody))
			recLogin := httptest.NewRecorder()
			cfg.handleUsersLogin(recLogin, reqLogin)
			login := Login{}
			err := json.NewDecoder(recLogin.Body).Decode(&login)
			if err != nil {
				t.Fatalf("could not decode response: %v", err)
			}

			reqCreate := httptest.NewRequest("POST", "/api/v1/workouts", strings.NewReader(tt.body))
			recCreate := httptest.NewRecorder()
			reqCreate.Header.Set("Authorization", "Bearer "+login.Token)
			cfg.createWorkouts(recCreate, reqCreate)

			if recCreate.Code != tt.wantStatus {
				t.Fatalf("%s: expected %d, got %d", tt.name, tt.wantStatus, recCreate.Code)
			}

			workout := Workout{}
			err = json.NewDecoder(recCreate.Body).Decode(&workout)
			if err != nil {
				t.Fatalf("could not decode response: %v", err)
			}

		})
	}

}
