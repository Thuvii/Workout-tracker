package main

import (
	"encoding/json"
	"net/http"
	"time"
	"tracker/internal/auth"
	"tracker/internal/database"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

func (cfg *apiConfig) handlerUsersRegister(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	type RequestBody struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	resquestBody := RequestBody{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&resquestBody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode", err)
		return
	}
	hashed, err := auth.HashPassword(resquestBody.Password)

	user, err := cfg.dbQueries.CreateUser(r.Context(), database.CreateUserParams{
		Email:          resquestBody.Email,
		HashedPassword: hashed,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create user", err)
		return
	}

	respondWithJSON(w, http.StatusCreated, User{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	})
}
