package main

import (
	"net/http"
)

// ================
// HISTORY HANDLER
// ================
//
// @Summary get all workouts history detail
// @Description get all workouts history detail for the authenticated user
// @Tags Reports
// @Success 200 {object} workoutDetail
// @Failure 401 {object} responseError
// @Failure 500 {object} responseError
// @Security BearerAuth
// @Router /api/v1/history [get]
func (cfg *apiConfig) getHistoryHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}
	report, err := cfg.dbQueries.WorkoutDetail(r.Context(), userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't not get history", err)
		return
	}
	respondWithJSON(w, http.StatusOK, report)

}

// @Summary get all workouts report stats
// @Description get all workouts report stats for the authenticated user
// @Tags Reports
// @Success 200 {object} workoutStats
// @Failure 401 {object} responseError
// @Failure 500 {object} responseError
// @Security BearerAuth
// @Router /api/v1/report [get]
func (cfg *apiConfig) getReportHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	report, err := cfg.dbQueries.WorkoutStats(r.Context(), userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't not get report", err)
		return
	}

	respondWithJSON(w, http.StatusOK, report)
}
