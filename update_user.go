package main

import (
	"encoding/json"
	"net/http"
	"tracker/internal/auth"
	"tracker/internal/database"
)

func (cfg *apiConfig) updateUserEmail(w http.ResponseWriter, r *http.Request) {
	user_id, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}
	type ResBody struct {
		Password string `json:"password"`
		NewEmail string `json:"email"`
	}

	resbody := ResBody{}

	decoder := json.NewDecoder(r.Body)

	err = decoder.Decode(&resbody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode request", err)
		return
	}

	user, err := cfg.dbQueries.GetUserbyID(r.Context(), user_id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error getting ID", err)
		return
	}

	check, err := auth.CheckPasswordHash(resbody.Password, user.HashedPassword)
	if err != nil || !check {
		respondWithError(w, http.StatusUnauthorized, "Wrong password", err)
		return
	}

	err = cfg.dbQueries.UpdateUserEmail(r.Context(), database.UpdateUserEmailParams{
		Email: resbody.NewEmail,
		ID:    user_id,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Could not update user", err)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (cfg *apiConfig) updateUserPassword(w http.ResponseWriter, r *http.Request) {
	user_id, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}
	type ResBody struct {
		Password    string `json:"password"`
		NewPassword string `json:"new_password"`
	}

	resbody := ResBody{}
	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&resbody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode request", err)
		return
	}
	user, err := cfg.dbQueries.GetUserbyID(r.Context(), user_id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't get userID", err)
		return
	}
	check, err := auth.CheckPasswordHash(resbody.Password, user.HashedPassword)

	if err != nil || !check {
		respondWithError(w, http.StatusUnauthorized, "Wrong passwrod", err)
		return
	}

	hashed_password, err := auth.HashPassword(resbody.NewPassword)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Hashed Password error", err)
		return
	}

	err = cfg.dbQueries.UpdateUserPassword(r.Context(), database.UpdateUserPasswordParams{
		HashedPassword: hashed_password,
		ID:             user_id,
	})

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Could not update password", err)
		return
	}
	w.WriteHeader(http.StatusOK)
}
