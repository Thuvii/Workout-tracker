package main

import (
	"encoding/json"
	"net/http"
)

func testDecodeJson(w http.ResponseWriter, r *http.Request) {
	type resBody struct {
		Body string `json:"body"`
	}

	type respBody struct {
		Valid bool `json:"valid"`
	}

	resbody := resBody{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&resbody)

	check := checkLength(resbody.Body)

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "can't decde json", err)
		return
	}

	if !check {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long", nil)
		return
	}

	respondWithJSON(w, http.StatusOK, respBody{
		Valid: true,
	})
}

func checkLength(body string) bool {
	if len(body) > 140 {
		return false
	}
	return true
}
