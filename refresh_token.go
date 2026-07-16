package main

import (
	"net/http"
	"time"
	"tracker/internal/auth"
	"tracker/internal/database"
)

func (cfg *apiConfig) refreshTokenHandler(w http.ResponseWriter, r *http.Request) {
	if r.ContentLength > 0 {
		respondWithError(w, http.StatusNotAcceptable, "Request body is not allowed for this endpoint", nil)
		return
	}

	type RespBody struct {
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
	}
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Header error", err)
		return
	}

	refreshToken, err := cfg.dbQueries.GetRefreshToken(r.Context(), token)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couldn't get user", err)
		return
	}
	if refreshToken.RevokedAt.Valid {
		if _, err := cfg.dbQueries.RevokeAllRefreshToken(r.Context(), refreshToken.UserID); err != nil {
			respondWithError(w, http.StatusInternalServerError, "Unauthorized", err)
			return
		}
		respondWithError(w, http.StatusUnauthorized, "REUSING TOKEN", nil)
		return
	}
	if refreshToken.ExpiresAt.Before(time.Now()) {
		respondWithError(w, http.StatusUnauthorized, "Token expired", nil)
		return
	}

	if _, err := cfg.dbQueries.RevokeRefreshToken(r.Context(), refreshToken.Token); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't revoke old token", err)
		return
	}

	expTime := time.Hour

	accessToken, err := auth.MakeJWT(refreshToken.UserID, cfg.secret, expTime)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "System error", err)
		return
	}

	newRefreshToken, err := cfg.dbQueries.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:     auth.MakeRefreshToken(),
		UserID:    refreshToken.UserID,
		ExpiresAt: time.Now().Add(60 * 24 * time.Hour),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "System error", err)
		return
	}

	respondWithJSON(w, http.StatusOK, RespBody{
		Token:        accessToken,
		RefreshToken: newRefreshToken.Token,
	})
}

func (cfg *apiConfig) revokeRefreshTokenHandler(w http.ResponseWriter, r *http.Request) {
	if r.ContentLength > 0 {
		respondWithError(w, http.StatusNotAcceptable, "Request body is not allowed for this endpoint", nil)
		return
	}
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Header error", err)
		return
	}
	_, err = cfg.dbQueries.RevokeRefreshToken(r.Context(), token)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid refresh token error", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)

}
