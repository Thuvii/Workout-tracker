package main

import (
	"encoding/json"
	"net/http"
	"tracker/internal/auth"
)

func (cfg *apiConfig) handleUsersLogin(w http.ResponseWriter, r *http.Request) {
	type RequestBody struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	resbody := RequestBody{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&resbody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode request", err)
		return
	}
	user, err := cfg.dbQueries.GetUserbyEmail(r.Context(), resbody.Email)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couldn't get user", err)
		return
	}
	hash_check, err := auth.CheckPasswordHash(resbody.Password, user.HashedPassword)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't check password", err)
		return
	}

	if !hash_check {
		respondWithError(w, http.StatusForbidden, "Wrong password", nil)
		return
	}

	respondWithJSON(w, http.StatusOK, User{
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		ID:        user.ID,
	})
}
