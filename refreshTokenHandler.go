package main

import (
	"database/sql"
	"errors"
	"net/http"
	"time"
	"tracker/internal/auth"
	"tracker/internal/database"
)

type refreshTokenResponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

// @Summary refresh token rotation
// @Description check refresh token and return new access token
// @Tags Tokens
// @Produce json
// @Success 200 {object} refreshTokenResponse
// @Failure 400 {object} responseError
// @Failure 401 {object} responseError
// @Failure 500 {object} responseError
// @Security BearerAuth
// @Router  /api/v1/auth/refresh [post]
func (cfg *apiConfig) refreshTokenHandler(w http.ResponseWriter, r *http.Request) {
	if r.ContentLength > 0 {
		respondWithError(w, http.StatusBadRequest, "Request body is not allowed for this endpoint", nil)
		return
	}

	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Header error", err)
		return
	}

	tx, err := cfg.db.BeginTx(r.Context(), nil)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "could not rotate token", err)
		return
	}
	defer tx.Rollback()

	qtx := cfg.dbQueries.WithTx(tx)
	info, err := qtx.GetRefreshTokenInfo(r.Context(), refreshToken)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusUnauthorized, "invalid or inactive token", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "internal server error", err)
		return
	}
	// check revokeAt first for safety
	if info.RevokedAt.Valid {
		err := qtx.RevokeAllRefreshToken(r.Context(), info.UserID)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "internal server error", err)
			return
		}
		if err := tx.Commit(); err != nil {
			respondWithError(w, http.StatusInternalServerError, "could not rotate token", err)
			return
		}
		respondWithError(w, http.StatusUnauthorized, "invalid or inactive token", nil)
		return
	} else if info.ExpiresAt.Before(time.Now()) {
		respondWithError(w, http.StatusUnauthorized, "invalid or inactive token", nil)
		return
	}

	userID, err := qtx.RevokeRefreshTokenIfActive(r.Context(), refreshToken)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusUnauthorized, "invalid or inactive token", nil)
			return
		}

		respondWithError(w, http.StatusInternalServerError, "internal server error", err)
		return
	}
	newRefreshToken, err := qtx.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:     auth.MakeRefreshToken(),
		UserID:    userID,
		ExpiresAt: time.Now().Add(60 * 24 * time.Hour),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "could not rotate token", err)
		return
	}
	expTime := time.Hour

	accessToken, err := auth.MakeJWT(userID, cfg.secret, expTime)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "System error", err)
		return
	}
	if err := tx.Commit(); err != nil {
		respondWithError(w, http.StatusInternalServerError, "could not rotate token", err)
		return
	}

	respondWithJSON(w, http.StatusOK, refreshTokenResponse{
		Token:        accessToken,
		RefreshToken: newRefreshToken.Token,
	})
}

// @Summary revoke refresh token
// @Description revoke refresh token
// @Tags Tokens
// @Success 204 "Refresh token revoked"
// @Failure 400 {object} responseError
// @Failure 401 {object} responseError
// @Failure 500 {object} responseError
// @Security BearerAuth
// @Router  /api/v1/auth/revoke [post]
func (cfg *apiConfig) revokeRefreshTokenHandler(w http.ResponseWriter, r *http.Request) {
	if r.ContentLength > 0 {
		respondWithError(w, http.StatusBadRequest, "Request body is not allowed for this endpoint", nil)
		return
	}
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Header error", err)
		return
	}
	_, err = cfg.dbQueries.RevokeRefreshTokenIfActive(r.Context(), refreshToken)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusUnauthorized, "invalid or inactive token", nil)
			return
		}

		respondWithError(w, http.StatusInternalServerError, "internal server error", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)

}
