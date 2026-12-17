package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"tracker/internal/auth"
	"tracker/internal/database"
)

// ////////////////////////////
// TEST REGISTER USER
func TestHandlerRegister(t *testing.T) {
	cfg := setUpApi(t)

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
			body:       `{"email": "user2@gmail.com", "password": ""}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "no email",
			body:       `{"email": "", "password": "4321"}`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg.resetDB(t, cfg.db)
			rec := registerUserTest(t, cfg, tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("Expected %d, got %d", tt.wantStatus, rec.Code)
			}
		})
	}

}

// ////////////////////////////
// TEST LOGIN USER
func TestHandlerLogin(t *testing.T) {
	cfg := setUpApi(t)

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
			cfg.resetDB(t, cfg.db)
			registerUserTest(t, cfg, tt.registerBody)
			rec := loginUserTest(t, cfg, tt.loginBody)
			if rec.Code != tt.wantStatus {
				t.Fatalf("Expected %d, got %d", tt.wantStatus, rec.Code)
			}
		})
	}
}

func TestRefreshToken(t *testing.T) {
	cfg := setUpApi(t)
	cfg.resetDB(t, cfg.db)

	mockUserBody := `{"email":"mockuser@gmail.com","password":"1234"}`
	user := createUserTest(t, cfg, mockUserBody)
	expriedRefreshToken, err := cfg.dbQueries.CreateRefreshToken(context.Background(), database.CreateRefreshTokenParams{
		Token:     auth.MakeRefreshToken(),
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(-1 * time.Hour),
	})
	if err != nil {
		t.Fatal("Fail to create refresh token")
	}

	tests := []struct {
		name       string
		authHeader string
		wantStatus int
	}{
		{
			name:       "Valid auth header",
			authHeader: "Bearer " + user.RefreshToken,
			wantStatus: http.StatusOK,
		},
		{
			name:       "expired refresh token",
			authHeader: "Bearer " + expriedRefreshToken.Token,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "Invalid header",
			authHeader: "Bearer " + "notarealrefreshtoken",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "Missing header",
			authHeader: "",
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			rec := httptest.NewRecorder()
			cfg.refreshTokenHandler(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("got status %d, want %d, body: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

func TestExpiredRefreshTokenDoesNotRevokeOthers(t *testing.T) {
	cfg := setUpApi(t)
	cfg.resetDB(t, cfg.db)

	mockUserBody := `{"email":"mockuser@gmail.com","password":"1234"}`
	user := createUserTest(t, cfg, mockUserBody)
	expriedRefreshToken, err := cfg.dbQueries.CreateRefreshToken(context.Background(), database.CreateRefreshTokenParams{
		Token:     auth.MakeRefreshToken(),
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(-1 * time.Hour),
	})
	if err != nil {
		t.Fatal("Fail to create refresh token")
	}
	// call refreshTokenHandler
	header := "Bearer " + expriedRefreshToken.Token
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
	req.Header.Set("Authorization", header)
	rec := httptest.NewRecorder()
	cfg.refreshTokenHandler(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("got status %d, want %d, body: %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
	}
	//get first valid untouch token info
	info1, err := cfg.dbQueries.GetRefreshTokenInfo(context.Background(), user.RefreshToken)
	if err != nil {
		t.Fatalf("ERROR: %v", err)
	}

	if info1.RevokedAt.Valid {
		t.Errorf("Expried token effect user's other token, revokeAt: %v and revokeTime: %v", info1.RevokedAt.Valid, info1.RevokedAt.Time)
	}

}

func TestRevokeRefreshToken(t *testing.T) {
	cfg := setUpApi(t)
	cfg.resetDB(t, cfg.db)

	mockUserBody := `{"email":"mockuser@gmail.com","password":"1234"}`
	user := createUserTest(t, cfg, mockUserBody)
	revokedRefreashToken, err := cfg.dbQueries.CreateRefreshToken(context.Background(), database.CreateRefreshTokenParams{
		Token:     auth.MakeRefreshToken(),
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(1 * time.Hour),
		RevokedAt: sql.NullTime{
			Time:  time.Now(),
			Valid: true,
		},
	})
	if err != nil {
		t.Fatal("Fail to create refresh token")
	}

	tests := []struct {
		name       string
		authHeader string
		wantStatus int
	}{
		{
			name:       "valid token",
			authHeader: "Bearer " + user.RefreshToken,
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "revoked token",
			authHeader: "Bearer " + revokedRefreashToken.Token,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "invalid header",
			authHeader: "Bearer " + "token hehehe",
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/revoke", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			rec := httptest.NewRecorder()

			cfg.revokeRefreshTokenHandler(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("got status %d, want %d", rec.Code, tt.wantStatus)
			}
		})
	}

}

func TestRefreshTokenReuse(t *testing.T) {
	cfg := setUpApi(t)
	cfg.resetDB(t, cfg.db)

	mockUserBody := `{"email":"mockuser@gmail.com","password":"1234"}`
	user := createUserTest(t, cfg, mockUserBody)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
	req.Header.Set("Authorization", "Bearer "+user.RefreshToken)
	rec := httptest.NewRecorder()
	cfg.refreshTokenHandler(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusOK)
	}

	body := refreshTokenResponse{}
	err := json.NewDecoder(rec.Body).Decode(&body)
	if err != nil {
		t.Errorf("Error: %v", err)
	}
	newRefreshToken := body.RefreshToken

	recReuseRefreshToken := httptest.NewRecorder()
	cfg.refreshTokenHandler(recReuseRefreshToken, req)

	if recReuseRefreshToken.Code != http.StatusUnauthorized {
		t.Errorf("got status %d, want %d", recReuseRefreshToken.Code, http.StatusUnauthorized)
	}

	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
	req1.Header.Set("Authorization", "Bearer "+newRefreshToken)
	rec1 := httptest.NewRecorder()
	cfg.refreshTokenHandler(rec1, req1)

	if rec1.Code != http.StatusUnauthorized {
		t.Errorf("got status %d, want %d", rec1.Code, http.StatusUnauthorized)
	}
}
