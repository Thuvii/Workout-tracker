package main

import (
	"encoding/json"
	"net/http"
	"tracker/internal/auth"
	"tracker/internal/database"
)

func (cfg *apiConfig) usersRegisterHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	type requestBody struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	resquestBody := requestBody{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&resquestBody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode", err)
		return
	}

	if resquestBody.Email == "" {
		respondWithError(w, http.StatusBadRequest, "Email is required", nil)
		return
	}

	if resquestBody.Password == "" {
		respondWithError(w, http.StatusBadRequest, "Password is required", nil)
		return
	}
	hashedPassword, err := auth.HashPassword(resquestBody.Password)
	if err != nil {

		respondWithError(w, http.StatusBadRequest, "Invalid password", err)
		return

	}
	user, err := cfg.dbQueries.CreateUser(r.Context(), database.CreateUserParams{
		Email:          resquestBody.Email,
		HashedPassword: hashedPassword,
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
