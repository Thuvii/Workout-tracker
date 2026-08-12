package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateExerciseUser(t *testing.T) {
	cfg := setUpApi(t)

	cfg.resetDB(t, cfg.db)

	mockUser := `{"email":"mockUser@gmail.com","password":"1234"}`
	user := createUserTest(t, cfg, mockUser)

	tests := []struct {
		name         string
		exerciseBody string
		token        string
		wantStatus   int
	}{
		{
			name:         "Valid information 1",
			exerciseBody: `{"name":"mockExercise"}`,
			token:        user.Token,
			wantStatus:   http.StatusOK,
		},
		{
			name:         "invalid information",
			exerciseBody: `{"name":""}`,
			token:        user.Token,
			wantStatus:   http.StatusBadRequest,
		},
		{
			name:         "invalid body",
			exerciseBody: `{}`,
			token:        user.Token,
			wantStatus:   http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/exercises", strings.NewReader(tt.exerciseBody))
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			rec := httptest.NewRecorder()
			cfg.createExerciseHandler(rec, req)
			if rec.Code != tt.wantStatus {
				t.Errorf("Expected %d, got %d", tt.wantStatus, rec.Code)
			}
		})
	}

}

func TestGetExercise(t *testing.T) {
	cfg := setUpApi(t)
	cfg.resetDB(t, cfg.db)

	mockUser := `{"email":"mockUser@gmail.com","password":"1234"}`
	user := createUserTest(t, cfg, mockUser)

	mockExercise := `{"name":"mockExercise"}`
	createExerciseTest(t, cfg, mockExercise, user.Token)

	tests := []struct {
		name       string
		token      string
		wantStatus int
	}{
		{
			name:       "valid information",
			token:      user.Token,
			wantStatus: http.StatusOK,
		},
		{
			name:       "valid information without userID",
			token:      "",
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/exercises", nil)
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			rec := httptest.NewRecorder()
			cfg.getExercisesHandler(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("Expected %d, got %d", tt.wantStatus, rec.Code)
			}
		})
	}
}
