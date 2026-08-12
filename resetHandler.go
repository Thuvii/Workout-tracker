package main

import "net/http"

func (cfg *apiConfig) handleReset(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		respondWithError(w, http.StatusForbidden, "Reset is only allowed in dev environment.", nil)
		return
	}

	cfg.fileserverHits.Store(0)
	err := cfg.dbQueries.Reset(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't reset users table", err)
		return
	}
	err = cfg.dbQueries.ResetExercise(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't reset exercises table", err)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Databases has reset to empty"))
}
