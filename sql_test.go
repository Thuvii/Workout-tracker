package main

import (
	"context"
	"database/sql"
	"fmt"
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

	tests := []struct {
		name  string
		token string
	}{
		{
			name:  "Valid refresh token",
			token: user.RefreshToken,
		},
		{
			name:  "expired refresh token",
			token: expriedRefreshToken.Token,
		},
		{
			name:  "revoke refresh token",
			token: revokedRefreshToken.Token,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := cfg.dbQueries.GetRefreshTokenInfo(context.Background(), tt.token)
			if err != nil {
				t.Errorf("ERROR: %v", err)
			}
			fmt.Println(tt.name)
			fmt.Println(info.ExpiresAt)
			fmt.Println(info.RevokedAt.Valid)

		})
	}
}
