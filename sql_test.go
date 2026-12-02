package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"tracker/internal/auth"
	"tracker/internal/database"
)

func TestGetRefreshTokenInfo(t *testing.T) {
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

	revokedRefreshToken, err := cfg.dbQueries.CreateRefreshToken(context.Background(), database.CreateRefreshTokenParams{
		Token:     auth.MakeRefreshToken(),
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(1 * time.Hour),
		RevokedAt: sql.NullTime{
			Time:  time.Now().Add(-1 * time.Hour),
			Valid: true,
		},
	})
	if err != nil {
		t.Fatal("Fail to create refresh token")
	}

	key := make([]byte, 32)
	rand.Read(key)
	uknowRefreshToken := hex.EncodeToString(key)
	if err != nil {
		t.Fatal("Fail to create refresh token")
	}

	tests := []struct {
		name       string
		token      string
		wantRevoke bool
		wantExpire bool
		wantNoRow  bool
	}{
		{
			name:       "Valid refresh token",
			token:      user.RefreshToken,
			wantRevoke: false,
			wantExpire: false,
			wantNoRow:  false,
		},
		{
			name:       "expired refresh token",
			token:      expriedRefreshToken.Token,
			wantRevoke: false,
			wantExpire: true,
			wantNoRow:  false,
		},
		{
			name:       "revoke refresh token",
			token:      revokedRefreshToken.Token,
			wantRevoke: true,
			wantExpire: false,
			wantNoRow:  false,
		},
		{
			name:       "unknow refresh token",
			token:      uknowRefreshToken,
			wantRevoke: false,
			wantExpire: false,
			wantNoRow:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := cfg.dbQueries.GetRefreshTokenInfo(context.Background(), tt.token)

			if errors.Is(err, sql.ErrNoRows) && tt.wantNoRow == true {
				return
			} else if errors.Is(err, sql.ErrNoRows) && tt.wantNoRow != true {
				t.Errorf("Want Norow, got norow error: %v ", errors.Is(err, sql.ErrNoRows))

			}
			if info.RevokedAt.Valid == tt.wantRevoke {
				return
			} else if info.RevokedAt.Valid != tt.wantRevoke {
				t.Errorf("Want revoked, got revoked valid: %v ", info.RevokedAt.Valid)
				t.Logf("expires=%v now=%v", info.ExpiresAt, time.Now())

			}
			if info.ExpiresAt.Before(time.Now()) != tt.wantExpire {
				t.Errorf("Want expires: %v, got expired: %v", tt.wantExpire, info.ExpiresAt.Before(time.Now()))

			}
			if err != nil {
				t.Errorf("ERROR: %v", err)
			}

		})
	}
}

func TestRevokeAllRefreshToken(t *testing.T) {
	cfg := setUpApi(t)
	cfg.resetDB(t, cfg.db)

	mockUserBody1 := `{"email":"mockuser@gmail.com","password":"1234"}`
	user1 := createUserTest(t, cfg, mockUserBody1)

	refreshToken2, err := cfg.dbQueries.CreateRefreshToken(context.Background(), database.CreateRefreshTokenParams{
		Token:  auth.MakeRefreshToken(),
		UserID: user1.ID,
	})
	if err != nil {
		t.Fatal("Fail to create refresh token")
	}

	mockUserBody2 := `{"email":"mockuser2@gmail.com","password":"1234"}`
	user2 := createUserTest(t, cfg, mockUserBody2)

	if refreshToken2.RevokedAt.Time.Before(time.Now()) != true {
		t.Errorf("The refresh token is not revoked, got %v", refreshToken2.RevokedAt.Valid)
	}

	err = cfg.dbQueries.RevokeAllRefreshToken(context.Background(), user1.ID)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
	req.Header.Set("Authorization", "Bearer "+user2.RefreshToken)
	rec := httptest.NewRecorder()
	cfg.refreshTokenHandler(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusOK)
	}
}
