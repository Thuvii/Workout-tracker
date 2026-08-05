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

type loginResp struct {
	User
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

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
	req := httptest.NewRequest("POST", "/admin/reset", nil)
	rec := httptest.NewRecorder()
	cfg.handleReset(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("reset failed: status=%d body=%s",
			rec.Code,
			rec.Body.String())
	}
}

// REGISTER AND LOGIN HELPER
func registerUser(t *testing.T, cfg *apiConfig, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(body))
	rec := httptest.NewRecorder()

	cfg.usersRegisterHandler(rec, req)

	return rec
}

func loginUser(t *testing.T, cfg *apiConfig, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(body))
	rec := httptest.NewRecorder()

	cfg.usersLoginHandler(rec, req)

	return rec
}

func createTestUser(t *testing.T, cfg *apiConfig, body string) loginResp {
	t.Helper()
	registerUser(t, cfg, body)
	rec := loginUser(t, cfg, body)
	login := loginResp{}
	err := json.NewDecoder(rec.Body).Decode(&login)
	if err != nil {
		t.Fatal("Fail to deocde response body")
		return loginResp{}
	}
	return login

}
