package main

import (
	"encoding/json"
	"net/http"
	"tracker/internal/auth"
	"tracker/internal/database"
)

type updateUserEmailRequest struct {
	Password string `json:"password"`
	NewEmail string `json:"email"`
}

// @Summary Update user email
// @Description Update an email for the authenticated user
// @Tags Users
// @Accept json
// @Produce plain
// @Param user body updateUserEmailRequest true "Users"
// @Success 204 "Email updated"
// @Failure 401 {object} responseError
// @Failure 500 {object} responseError
// @Security BearerAuth
// @Router /api/v1/users/email [patch]
func (cfg *apiConfig) updateUserEmailHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	requestbody := updateUserEmailRequest{}

	decoder := json.NewDecoder(r.Body)

	err = decoder.Decode(&requestbody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode request", err)
		return
	}

	user, err := cfg.dbQueries.GetUserbyID(r.Context(), userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error getting ID", err)
		return
	}

	check, err := auth.CheckPasswordHash(requestbody.Password, user.HashedPassword)
	if err != nil || !check {
		respondWithError(w, http.StatusUnauthorized, "Wrong password", err)
		return
	}

	err = cfg.dbQueries.UpdateUserEmail(r.Context(), database.UpdateUserEmailParams{
		Email: requestbody.NewEmail,
		ID:    userID,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Could not update user", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type updateUserPasswordRequest struct {
	Password    string `json:"password"`
	NewPassword string `json:"new_password"`
}

// @Summary Update user password
// @Description Update a password for the authenticated user
// @Tags Users
// @Accept json
// @Produce plain
// @Param user body updateUserPasswordRequest true "Users"
// @Success 204 "Password updated"
// @Failure 401 {object} responseError
// @Failure 500 {object} responseError
// @Security BearerAuth
// @Router /api/v1/users/password [patch]
func (cfg *apiConfig) updateUserPasswordHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	requestbody := updateUserPasswordRequest{}
	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&requestbody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode request", err)
		return
	}
	user, err := cfg.dbQueries.GetUserbyID(r.Context(), userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't get userID", err)
		return
	}
	check, err := auth.CheckPasswordHash(requestbody.Password, user.HashedPassword)

	if err != nil || !check {
		respondWithError(w, http.StatusUnauthorized, "Wrong passwrod", err)
		return
	}

	hashedPassword, err := auth.HashPassword(requestbody.NewPassword)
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
	w.WriteHeader(http.StatusNoContent)
}
