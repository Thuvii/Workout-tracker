package main

import (
	"encoding/json"
	"net/http"
	"time"
	"tracker/internal/auth"
)

func (cfg *apiConfig) handleUsersLogin(w http.ResponseWriter, r *http.Request) {
	type RequestBody struct {
		Email            string `json:"email"`
		Password         string `json:"password"`
		ExpiresInSeconds int    `json:"expires_in_seconds"`
	}

	type response struct {
		User
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
	}

	reqbody := RequestBody{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&reqbody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode request", err)
		return
	}
	user, err := cfg.dbQueries.GetUserbyEmail(r.Context(), reqbody.Email)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couldn't get user", err)
		return
	}
	hash_check, err := auth.CheckPasswordHash(reqbody.Password, user.HashedPassword)
	if err != nil || !hash_check {
		respondWithError(w, http.StatusInternalServerError, "Incorrect email or password", err)
		return
	}

	expTime := time.Hour
	if reqbody.ExpiresInSeconds > 0 && reqbody.ExpiresInSeconds < 3600 {
		expTime = time.Duration(reqbody.ExpiresInSeconds) * time.Second
	}

	token, err := auth.MakeJWT(user.ID, cfg.secret, expTime)

	respondWithJSON(w, http.StatusOK, response{
		User: User{
			ID:        user.ID,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
			Email:     user.Email,
		},
		Token: token,
	})
}
