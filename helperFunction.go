package main

import (
	"fmt"
	"net/http"
	"tracker/internal/auth"

	"github.com/google/uuid"
)

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) hitsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	x := cfg.fileserverHits.Load()
	w.Write([]byte(fmt.Sprintf(
		`
		<html>
		<body>
			<h1>Welcome, Chirpy Admin</h1>
			<p>Chirpy has been visited %d times!</p>
		</body>
		</html>
		`, x)))
}

func checkValidToken(w http.ResponseWriter, r *http.Request, secret_string string) (uuid.UUID, error) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Header error", err)
		return uuid.Nil, err
	}
	token_user_id, err := auth.ValidateJWT(token, secret_string)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "invalid token string", err)
		return uuid.Nil, err
	}
	return token_user_id, nil
}
