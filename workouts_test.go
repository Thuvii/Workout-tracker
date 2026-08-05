package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

/////////////////////////////////
// TEST CREATE WORKOUT

func TestCreateWorkout(t *testing.T) {
	cfg := setUpApi(t)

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
	cfg.usersRegisterHandler(mockRec, mockReq)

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
			cfg.resetDB(t, cfg.db)

			reqRegister := httptest.NewRequest("POST", "/api/v1/auth/register", strings.NewReader(tt.registerBody))
			recRegister := httptest.NewRecorder()
			cfg.usersRegisterHandler(recRegister, reqRegister)

			reqLogin := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(tt.loginBody))
			recLogin := httptest.NewRecorder()
			cfg.usersLoginHandler(recLogin, reqLogin)
			login := Login{}
			err := json.NewDecoder(recLogin.Body).Decode(&login)
			if err != nil {
				t.Fatalf("could not decode response: %v", err)
			}

			reqCreate := httptest.NewRequest("POST", "/api/v1/workouts", strings.NewReader(tt.body))
			recCreate := httptest.NewRecorder()
			reqCreate.Header.Set("Authorization", "Bearer "+login.Token)
			cfg.createWorkoutsHandler(recCreate, reqCreate)

			if recCreate.Code != tt.wantStatus {
				t.Fatalf("%s: expected %d, got %d", tt.name, tt.wantStatus, recCreate.Code)
			}

		})
	}

}
