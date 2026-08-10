package main

import (
	"net/http"
)

func (cfg *apiConfig) getHistoryHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}
	type responseBody struct {
		Name    string `json:"name"`
		Comment string `json:"comment"`
		ExerciseSet
	}
	report, err := cfg.dbQueries.WorkoutDetail(r.Context(), userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't not get history", err)
		return
	}
	report_list := []responseBody{}
	for _, rept := range report {
		report_list = append(report_list, responseBody{
			Name:    rept.Name,
			Comment: rept.Comment.String,
			ExerciseSet: ExerciseSet{
				ExerciseName: rept.Exname,
				Repetition:   int(rept.Repetition),
				Weight:       int(rept.Weight),
				CreatedAt:    rept.CreatedAt,
				UpdatedAt:    rept.UpdatedAt,
			},
		})
	}
	respondWithJSON(w, http.StatusOK, report_list)

}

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
