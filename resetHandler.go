package main

import "net/http"

// @Summary reset database
// @Description reset database/ drop user and exercise
// @Tags Admin
// @Produce plain
// @Success 200 {string} string "Databases has reset to empty"
// @Failure 403 {object} responseError
// @Failure 500 {object} responseError
// @Security BearerAuth
// @Router /api/v1/admin/reset [post]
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
