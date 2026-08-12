package main

import (
	"encoding/json"
	"net/http"
	"time"
	"tracker/internal/auth"
	"tracker/internal/database"
)

type loginUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type loginUserResponse struct {
	User
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

// @Summary Login a user
// @Description Login/Give access to a user
// @Tags Authentication
// @Accept json
// @Produce json
// @Param user body loginUserRequest true "User"
// @Success 200 {object} loginUserResponse
// @Failure 401 {object} responseError
// @Failure 500 {object} responseError
// @Security BearerAuth
// @Router /api/v1/auth/login [post]
func (cfg *apiConfig) usersLoginHandler(w http.ResponseWriter, r *http.Request) {

	requestbody := loginUserRequest{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&requestbody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode request", err)
		return
	}
	user, err := cfg.dbQueries.GetUserbyEmail(r.Context(), requestbody.Email)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password", err)
		return
	}
	check, err := auth.CheckPasswordHash(requestbody.Password, user.HashedPassword)
	if err != nil || !check {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password", err)
		return
	}

	expTime := time.Hour

	token, err := auth.MakeJWT(user.ID, cfg.secret, expTime)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create token", err)
		return
	}

	refreshToken, err := cfg.dbQueries.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:     auth.MakeRefreshToken(),
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(60 * 24 * time.Hour),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create token", err)
		return
	}

	respondWithJSON(w, http.StatusOK, loginUserResponse{
		User: User{
			ID:        user.ID,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
			Email:     user.Email,
		},
		Token:        token,
		RefreshToken: refreshToken.Token,
	})
}
