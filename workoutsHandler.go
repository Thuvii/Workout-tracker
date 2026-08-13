package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"tracker/internal/database"

	"github.com/google/uuid"
)

type createWorkoutRequest struct {
	Name    string `json:"name"`
	Comment string `json:"comment"`
}
type createWorkoutResponse struct {
	Workout
}

// ==============
// CREATE WORKOUT
// ==============
//
// @Summary Create a workout
// @Description Create a workout for the authenticated user
// @Tags Workouts
// @Accept json
// @Produce json
// @Param workout body createWorkoutRequest true "Workout"
// @Success 201 {object} createWorkoutResponse
// @Failure 400 {object} responseError
// @Failure 401 {object} responseError
// @Failure 500 {object} responseError
// @Security BearerAuth
// @Router /api/v1/workouts [post]
func (cfg *apiConfig) createWorkoutsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	requestbody := createWorkoutRequest{}
	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&requestbody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Counldn't decode", err)
		return
	}

	if requestbody.Name == "" {
		respondWithError(w, http.StatusBadRequest, "Workout name is required", nil)
		return
	}

	workout, err := cfg.dbQueries.CreateWorkout(r.Context(), database.CreateWorkoutParams{
		Name: requestbody.Name,
		Comment: sql.NullString{
			String: requestbody.Comment,
			Valid:  requestbody.Comment != "",
		},
		UserID: userID,
	})

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Counldn't create workout", err)
		return
	}
	respondWithJSON(w, http.StatusCreated, createWorkoutResponse{
		Workout: Workout{
			ID:        workout.ID,
			Name:      workout.Name,
			Comment:   workout.Comment.String,
			CreatedAt: workout.CreatedAt,
			UpdatedAt: workout.UpdatedAt,
		},
	})
}

// ==============
// GET ALL USER WORKOUTS
// ==============
//
// @Summary Get all workouts
// @Description Get all workout for the authenticated user
// @Tags Workouts
// @Produce json
// @Success 200 {array} Workout
// @Failure 400 {object} responseError
// @Failure 401 {object} responseError
// @Security BearerAuth
// @Router /api/v1/workouts [get]
func (cfg *apiConfig) getAllWorkoutsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}
	workouts, err := cfg.dbQueries.GetAllWorkout(r.Context(), userID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't get workouts", err)
		return
	}
	workoutsList := []Workout{}
	for _, wt := range workouts {
		workoutsList = append(workoutsList, Workout{
			ID:        wt.ID,
			Name:      wt.Name,
			CreatedAt: wt.CreatedAt,
			UpdatedAt: wt.UpdatedAt,
			Comment:   wt.Comment.String,
		})
	}

	respondWithJSON(w, http.StatusOK, workoutsList)
}

// ==============
// GET WORKOUT BY ID
// ==============
//
// @Summary Get a workout by ID
// @Description Get a workout by for the authenticated user
// @Tags Workouts
// @Produce json
// @Param workoutID path string true "Workout ID"
// @Success 200 {object} createWorkoutResponse
// @Failure 401 {object} responseError
// @Failure 500 {object} responseError
// @Security BearerAuth
// @Router /api/v1/workouts/{workoutID} [get]
func (cfg *apiConfig) getWorkoutByIDHandler(w http.ResponseWriter, r *http.Request) {
	workoutID := r.PathValue("workoutID")
	w.Header().Set("Content-Type", "application/json")
	userID, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}
	workoutIDParsed, err := uuid.Parse(workoutID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Counldn't parse id", err)
		return
	}
	workout, err := cfg.dbQueries.GetWorkout(r.Context(), database.GetWorkoutParams{
		ID:     workoutIDParsed,
		UserID: userID,
	})
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Counldn't get workout", err)
		return
	}

	respondWithJSON(w, http.StatusOK, createWorkoutResponse{Workout{
		ID:        workout.ID,
		Name:      workout.Name,
		Comment:   workout.Comment.String,
		CreatedAt: workout.CreatedAt,
		UpdatedAt: workout.UpdatedAt,
	}})
}

// ==============
// DELETE WORKOUT BY ID
// ==============
//
// @Summary Delete a workout
// @Description Delete a workout for the authenticated user
// @Tags Workouts
// @Param workoutID path string true "Workout ID"
// @Success 204 "Workout deleted"
// @Failure 404 {object} responseError
// @Failure 401 {object} responseError
// @Failure 500 {object} responseError
// @Security BearerAuth
// @Router /api/v1/workouts/{workoutID} [delete]
func (cfg *apiConfig) deleteWorkoutbyIDHandler(w http.ResponseWriter, r *http.Request) {
	workoutID := r.PathValue("workoutID")
	workoutIDParsed, err := uuid.Parse(workoutID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Erorr parsing ID", err)
		return
	}

	userID, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Header error", err)
		return
	}

	workout, err := cfg.dbQueries.GetWorkout(r.Context(), database.GetWorkoutParams{
		ID:     workoutIDParsed,
		UserID: userID,
	})

	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couldn't get workout", err)
		return
	}

	if workout.UserID != userID {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	err = cfg.dbQueries.DeleteWorkout(r.Context(), workout.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Could not delete workout", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)

}

type updateWorkoutRequest struct {
	NewName    string `json:"new_name"`
	NewComment string `json:"new_comment"`
}

// ==============
// UPDATE WORKOUT BY ID
// ==============
//
// @Summary Update a workout by ID
// @Description Update a workout by ID for the authenticated user
// @Tags Workouts
// @Accept json
// @Produce json
// @Param workout body updateWorkoutRequest true "Workout"
// @Param workoutID path string true "Workout ID"
// @Success 204 "Workout Updated"
// @Failure 401 {object} responseError
// @Failure 500 {object} responseError
// @Failure 404 {object} responseError
// @Security BearerAuth
// @Router /api/v1/workouts/{workoutID} [put]
func (cfg *apiConfig) updateWorkoutbyIDHandler(w http.ResponseWriter, r *http.Request) {

	requestbody := updateWorkoutRequest{}

	workoutID := r.PathValue("workoutID")

	workoutIDParsed, err := uuid.Parse(workoutID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Could not parse workoutID", err)
		return
	}
	userID, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	workout, err := cfg.dbQueries.GetWorkout(r.Context(), database.GetWorkoutParams{
		ID:     workoutIDParsed,
		UserID: userID,
	})
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couldn't get workout", err)
		return
	}
	if workout.UserID != userID {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	err = json.NewDecoder(r.Body).Decode(&requestbody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Could not decode request body", err)
	}

	err = cfg.dbQueries.UpdateWorkout(r.Context(), database.UpdateWorkoutParams{
		Name: requestbody.NewName,
		Comment: sql.NullString{
			String: requestbody.NewComment,
			Valid:  requestbody.NewComment != "",
		},
		ID: workout.ID,
	})

	w.WriteHeader(http.StatusNoContent)

}
