package main

import (
	"encoding/json"
	"net/http"
	"tracker/internal/database"

	"github.com/google/uuid"
)

// ==============
// CREATE EXERCISE SETS
// ==============
type exerciseSetRequest struct {
	Unit       string `json:"unit"`
	Repetition int    `json:"repetition"`
	Weight     int    `json:"weight"`
}

// @Summary Create exercise set
// @Description Create exercise set for the authenticated user
// @Tags ExerciseSets
// @Accept json
// @Produce json
// @Param workoutID path string true "Workout ID"
// @Param exerciseSet body exerciseSetRequest true "Exercise Set"
// @Param exerciseID path string true "Exercise ID"
// @Success 200 {object} ExerciseSet
// @Failure 404 {object} responseError
// @Failure 401 {object} responseError
// @Failure 500 {object} responseError
// @Security BearerAuth
// @Router /api/v1/workouts/{workoutID}/exercises/{exerciseID}/sets [post]
func (cfg *apiConfig) createExerciseSetsHandler(w http.ResponseWriter, r *http.Request) {
	workoutID := r.PathValue("workoutID")
	workoutIDParsed, err := uuid.Parse(workoutID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't parse workout ID", err)
		return
	}
	userID, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	_, err = cfg.dbQueries.GetWorkout(r.Context(), database.GetWorkoutParams{
		ID:     workoutIDParsed,
		UserID: userID,
	})
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couldn't find workout", err)
		return
	}

	exerciseID := r.PathValue("exerciseID")
	exerciseIDParsed, err := uuid.Parse(exerciseID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't parse exercise ID", err)
		return
	}

	requestbody := exerciseSetRequest{}

	err = json.NewDecoder(r.Body).Decode(&requestbody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode request body", err)
		return
	}
	if requestbody.Unit == "" {
		requestbody.Unit = "lb"
	}
	exerciseSet, err := cfg.dbQueries.CreateExerciseSets(r.Context(), database.CreateExerciseSetsParams{
		WorkoutID:  workoutIDParsed,
		ExerciseID: exerciseIDParsed,
		Unit:       requestbody.Unit,
		Repetition: int32(requestbody.Repetition),
		Weight:     int32(requestbody.Weight),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create exercise set", err)
		return
	}
	exercise, err := cfg.dbQueries.GetExercisesbyID(r.Context(), exerciseSet.ExerciseID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't not get exercise", err)
		return
	}

	respondWithJSON(w, http.StatusOK, ExerciseSet{
		ID:           exercise.ID,
		ExerciseName: exercise.Name,
		Unit:         exerciseSet.Unit,
		Repetition:   int(exerciseSet.Repetition),
		Weight:       int(exerciseSet.Weight),
		CreatedAt:    exerciseSet.CreatedAt,
		UpdatedAt:    exercise.UpdatedAt,
	},
	)

}

// ==============
// GET ALL EXERCISE SETS
// ==============
//
// @Summary get all exercise sets
// @Description get all exercise sets for the authenticated user
// @Tags ExerciseSets
// @Produce json
// @Param workoutID path string true "Workout ID"
// @Success 200 {object} ExerciseSet
// @Failure 404 {object} responseError
// @Failure 401 {object} responseError
// @Failure 500 {object} responseError
// @Security BearerAuth
// @Router /api/v1/workouts/{workoutID}/sets [get]
func (cfg *apiConfig) getAllExerciseSetsHandler(w http.ResponseWriter, r *http.Request) {
	workoutID := r.PathValue("workoutID")
	workoutIDParsed, err := uuid.Parse(workoutID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't parse workout ID", err)
		return
	}
	userID, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	_, err = cfg.dbQueries.GetWorkout(r.Context(), database.GetWorkoutParams{
		ID:     workoutIDParsed,
		UserID: userID,
	})
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couldn't find workout", err)
		return
	}

	exerciseSets, err := cfg.dbQueries.GetAllExerciseSetsFromWorkout(r.Context(), workoutIDParsed)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't get exercise sets", err)
		return
	}
	exerciseSets_list := []ExerciseSet{}
	for _, ex := range exerciseSets {
		exerciseSets_list = append(exerciseSets_list, ExerciseSet{
			ID:           ex.ID,
			ExerciseName: ex.ExName,
			Unit:         ex.Unit,
			Repetition:   int(ex.Repetition),
			Weight:       int(ex.Weight),
			CreatedAt:    ex.CreatedAt,
			UpdatedAt:    ex.UpdatedAt,
		})
	}
	respondWithJSON(w, http.StatusOK, exerciseSets_list)
}

// ==============
// UPDATE EXERCISE SETS
// ==============
//
// @Summary Update exercise set
// @Description Update exercise set for the authenticated user
// @Tags ExerciseSets
// @Accept json
// @Param workoutID path string true "Workout ID"
// @Param exerciseSet body exerciseSetRequest true "Exercise Set"
// @Param exerciseID path string true "Exercise ID"
// @Success 204 "Exercise set updated"
// @Failure 404 {object} responseError
// @Failure 401 {object} responseError
// @Failure 500 {object} responseError
// @Security BearerAuth
// @Router /api/v1/workouts/{workoutID}/exercises/{exerciseID}/sets [patch]
func (cfg *apiConfig) updateExerciseSetsHandler(w http.ResponseWriter, r *http.Request) {
	workoutID := r.PathValue("workoutID")
	workoutIDParsed, err := uuid.Parse(workoutID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't parse workout ID", err)
		return
	}
	userID, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	_, err = cfg.dbQueries.GetWorkout(r.Context(), database.GetWorkoutParams{
		ID:     workoutIDParsed,
		UserID: userID,
	})
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couldn't find workout", err)
		return
	}

	exerciseID := r.PathValue("exerciseID")
	exerciseIDParsed, err := uuid.Parse(exerciseID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't parse set ID", err)
		return
	}

	requestbody := exerciseSetRequest{}

	err = json.NewDecoder(r.Body).Decode(&requestbody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode request body", err)
		return
	}
	err = cfg.dbQueries.UpdateExerciseSet(r.Context(), database.UpdateExerciseSetParams{
		Unit:       requestbody.Unit,
		Repetition: int32(requestbody.Repetition),
		Weight:     int32(requestbody.Weight),
		WorkoutID:  workoutIDParsed,
		ExerciseID: exerciseIDParsed,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't update set", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ==============
// DELETE EXERCISE SETS
// ==============
//
// @Summary Delete exercise sets
// @Description Delete exercise sets
// @Tags ExerciseSets
// @Param workoutID path string true "Workout ID"
// @Param workout body createWorkoutRequest true "Workout"
// @Success 204 "Exercise set deleted"
// @Failure 400 {object} responseError
// @Failure 401 {object} responseError
// @Failure 500 {object} responseError
// @Security BearerAuth
// @Router /api/v1/workouts/{workoutID}/exercises/{exerciseID}/sets [delete]
func (cfg *apiConfig) deleteExerciseSetHandler(w http.ResponseWriter, r *http.Request) {
	workoutID := r.PathValue("workoutID")
	workoutIDParsed, err := uuid.Parse(workoutID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't parse workout ID", err)
		return
	}

	userID, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	_, err = cfg.dbQueries.GetWorkout(r.Context(), database.GetWorkoutParams{
		ID:     workoutIDParsed,
		UserID: userID,
	})
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couldn't find workout", err)
		return
	}

	exerciseID := r.PathValue("exerciseID")
	exerciseIDParsed, err := uuid.Parse(exerciseID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't parse set ID", err)
		return
	}

	err = cfg.dbQueries.DeleteExerciseSets(r.Context(), database.DeleteExerciseSetsParams{
		WorkoutID:  workoutIDParsed,
		ExerciseID: exerciseIDParsed,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't delete set", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
