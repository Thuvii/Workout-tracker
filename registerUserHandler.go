package main

import (
	"encoding/json"
	"net/http"
	"tracker/internal/auth"
	"tracker/internal/database"
)

type createUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// @Summary Register a user
// @Description Create/Register new user
// @Tags Authentication
// @Accept json
// @Produce json
// @Param user body createUserRequest true "User"
// @Success 201 {object} User
// @Failure 400 {object} responseError
// @Failure 500 {object} responseError
// @Security BearerAuth
// @Router /api/v1/auth/register [post]
func (cfg *apiConfig) usersRegisterHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	resquestBody := createUserRequest{}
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
