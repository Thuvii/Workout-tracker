package main

import (
	"encoding/json"
	"fmt"
	"log"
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
			<p>Website has been visited %d times!</p>
		</body>
		</html>
		`, x)))
}

func checkValidToken(r *http.Request, secret_string string) (uuid.UUID, error) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		return uuid.Nil, err
	}
	token_user_id, err := auth.ValidateJWT(token, secret_string)
	if err != nil {
		return uuid.Nil, err
	}
	return token_user_id, nil
}

func respondWithError(w http.ResponseWriter, code int, msg string, err error) {
	if err != nil {
		log.Println(err)
	}
	if code > 499 {
		log.Printf("Error with %v code\n", code)
	}
	type respError struct {
		Error    error  `json:"error"`
		ErrorMsg string `json:"error_msg"`
	}

	respondWithJSON(w, code, respError{
		Error:    err,
		ErrorMsg: msg,
	})
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Print(err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(data)

}
