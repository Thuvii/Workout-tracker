package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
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

			if info.RevokedAt.Valid != tt.wantRevoke {
				t.Errorf("Want revoked, got revoked valid: %v ", info.RevokedAt.Valid)
				t.Errorf("expires=%v now=%v", info.ExpiresAt, time.Now())

			}
			if info.ExpiresAt.Before(time.Now()) != tt.wantExpire {
				t.Errorf("Want expires: %v, got expired: %v", tt.wantExpire, info.ExpiresAt.Before(time.Now()))
				t.Logf("expires=%v now=%v", info.ExpiresAt, time.Now())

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
		Token:     auth.MakeRefreshToken(),
		UserID:    user1.ID,
		ExpiresAt: time.Now().Add(1 * time.Hour),
	})
	if err != nil {
		t.Fatal("Fail to create refresh token")
	}

	refreshToken3, err := cfg.dbQueries.CreateRefreshToken(context.Background(), database.CreateRefreshTokenParams{
		Token:     auth.MakeRefreshToken(),
		UserID:    user1.ID,
		ExpiresAt: time.Now().Add(1 * time.Hour),
		RevokedAt: sql.NullTime{
			Time:  time.Now().Add(-1 * time.Hour),
			Valid: true,
		},
	})
	if err != nil {
		t.Fatal("Fail to create refresh token")
	}

	//test user to make sure revoke all not effect other user
	mockUserBody2 := `{"email":"mockuser2@gmail.com","password":"1234"}`
	user2 := createUserTest(t, cfg, mockUserBody2)
	//

	//revoke all user1's refresh tokens
	err = cfg.dbQueries.RevokeAllRefreshToken(context.Background(), user1.ID)
	if err != nil {
		t.Fatal("Fail to revoke all refresh token")
	}
	//token1
	info, err := cfg.dbQueries.GetRefreshTokenInfo(context.Background(), user1.RefreshToken)
	if err != nil {
		t.Fatalf("ERROR: %v", err)
	}
	if info.RevokedAt.Valid != true {
		t.Errorf("Got %v, want %v. For user 1 refresh token 1", info.RevokedAt.Valid, true)
	}
	//token2
	info2, err := cfg.dbQueries.GetRefreshTokenInfo(context.Background(), refreshToken2.Token)
	if err != nil {
		t.Fatalf("ERROR: %v", err)
	}
	if info2.RevokedAt.Valid != true {
		t.Errorf("Got %v, want %v. For user 1 refresh token 2", info2.RevokedAt.Valid, true)
	}

	//token3
	info3, err := cfg.dbQueries.GetRefreshTokenInfo(context.Background(), refreshToken3.Token)
	if err != nil {
		t.Fatalf("ERROR: %v", err)
	}

	if !info3.RevokedAt.Time.Equal(refreshToken3.RevokedAt.Time) {

		t.Errorf("Got %v, want %v. For user 1 refresh token 3", info3.RevokedAt.Time, refreshToken3.RevokedAt.Time)
	}

	//untouch user2 token
	infoUser2, err := cfg.dbQueries.GetRefreshTokenInfo(context.Background(), user2.RefreshToken)
	if err != nil {
		t.Fatalf("ERROR: %v", err)
	}
	if infoUser2.RevokedAt.Valid != false {
		t.Errorf("Got %v, want %v. For user 2 refresh token", infoUser2.RevokedAt.Valid, false)
	}
}
