package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestHashedPassword(t *testing.T) {
	pass1 := "thisisnumberonepassword456!"
	pass2 := "Idon'tthinkthisisagoodpassword123"
	hash1, _ := HashPassword(pass1)
	hash2, _ := HashPassword(pass2)

	tests := []struct {
		name          string
		password      string
		hash          string
		wantErr       bool
		matchPassword bool
	}{
		{
			name:          "Correct password",
			password:      pass1,
			hash:          hash1,
			wantErr:       false,
			matchPassword: true,
		},
		{
			name:          "Incorrect password",
			password:      "thisiswrong!",
			hash:          hash1,
			wantErr:       false,
			matchPassword: false,
		},
		{
			name:          "Incorrect hash",
			password:      pass2,
			hash:          "thisisawronghashlol123!",
			wantErr:       true,
			matchPassword: false,
		},
		{
			name:          "empty password",
			password:      "",
			hash:          hash2,
			wantErr:       false,
			matchPassword: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			match, err := CheckPasswordHash(tt.password, tt.hash)
			if (err != nil) != tt.wantErr {
				t.Errorf("CheckPasswordHash() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && match != tt.matchPassword {
				t.Errorf("CheckPasswordHash() expects %v, got %v", tt.matchPassword, match)
			}
		})
	}
}

func TestJwts(t *testing.T) {
	user_id := uuid.New()
	jwts, _ := MakeJWT(user_id, "secret", 5*time.Minute)

	tests := []struct {
		name        string
		tokenString string
		tokenSecret string
		wantUserID  uuid.UUID
		wantErr     bool
	}{
		{name: "Valid token",
			tokenString: jwts,
			tokenSecret: "secret",
			wantUserID:  user_id,
			wantErr:     false,
		},
		{
			name:        "invalid token",
			tokenString: "thisisnotatokenstring",
			tokenSecret: "secret",
			wantUserID:  uuid.Nil,
			wantErr:     true,
		},
		{
			name:        "Wrong secret",
			tokenString: jwts,
			tokenSecret: "wrong_secret",
			wantUserID:  uuid.Nil,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			{
				gotUserId, err := ValidateJWT(tt.tokenString, tt.tokenSecret)
				if (err != nil) != tt.wantErr {
					t.Errorf("ValidateJWT() error = %v, wantErr %v", err, tt.wantErr)
					return
				}

				if tt.wantUserID != gotUserId {
					t.Errorf("ValidateJWT() userId = %v, wantUserid %v", gotUserId, tt.wantUserID)
					return
				}
			}
		})
	}
}
