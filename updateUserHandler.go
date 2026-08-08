package main

import (
	"encoding/json"
	"net/http"
	"tracker/internal/auth"
	"tracker/internal/database"
)

func (cfg *apiConfig) updateUserEmailHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}
	type requestBody struct {
		Password string `json:"password"`
		NewEmail string `json:"email"`
	}

	responsebody := requestBody{}

	decoder := json.NewDecoder(r.Body)

	err = decoder.Decode(&responsebody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode request", err)
		return
	}

	user, err := cfg.dbQueries.GetUserbyID(r.Context(), userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error getting ID", err)
		return
	}

	check, err := auth.CheckPasswordHash(responsebody.Password, user.HashedPassword)
	if err != nil || !check {
		respondWithError(w, http.StatusUnauthorized, "Wrong password", err)
		return
	}

	err = cfg.dbQueries.UpdateUserEmail(r.Context(), database.UpdateUserEmailParams{
		Email: responsebody.NewEmail,
		ID:    userID,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Could not update user", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (cfg *apiConfig) updateUserPasswordHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}
	type requestBody struct {
		Password    string `json:"password"`
		NewPassword string `json:"new_password"`
	}

	responsebody := requestBody{}
	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&responsebody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode request", err)
		return
	}
	user, err := cfg.dbQueries.GetUserbyID(r.Context(), userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't get userID", err)
		return
	}
	check, err := auth.CheckPasswordHash(responsebody.Password, user.HashedPassword)

	if err != nil || !check {
		respondWithError(w, http.StatusUnauthorized, "Wrong passwrod", err)
		return
	}

	hashedPassword, err := auth.HashPassword(responsebody.NewPassword)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Hashed Password error", err)
		return
	}

	err = cfg.dbQueries.UpdateUserPassword(r.Context(), database.UpdateUserPasswordParams{
		HashedPassword: hashedPassword,
		ID:             userID,
	})

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Could not update password", err)
		return
	}
	w.WriteHeader(http.StatusOK)
}
