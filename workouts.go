package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"
	"tracker/internal/database"

	"github.com/google/uuid"
)

type Workout struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Comment   string    `json:"comment"`
}

// ==============
// CREATE WORKOUT
// ==============
func (cfg *apiConfig) createWorkouts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	type RequestBody struct {
		Name    string `json:"name"`
		Comment string `json:"comment"`
	}

	type ResponseBody struct {
		Workout
	}

	userID, err := checkValidToken(w, r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	reqbody := RequestBody{}
	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&reqbody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Counldn't decode", err)
		return
	}

	workout, err := cfg.dbQueries.CreateWorkout(r.Context(), database.CreateWorkoutParams{
		Name: reqbody.Name,
		Comment: sql.NullString{
			String: reqbody.Comment,
			Valid:  reqbody.Comment != "",
		},
		UserID: userID,
	})

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Counldn't create workout", err)
		return
	}
	respondWithJSON(w, http.StatusCreated, ResponseBody{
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

func (cfg *apiConfig) getAllWorkouts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	tokenUserID, err := checkValidToken(w, r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}
	workouts, err := cfg.dbQueries.GetAllWorkout(r.Context(), tokenUserID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't get workouts", err)
		return
	}
	workouts_list := []Workout{}
	for _, wt := range workouts {
		workouts_list = append(workouts_list, Workout{
			ID:        wt.ID,
			Name:      wt.Name,
			CreatedAt: wt.CreatedAt,
			UpdatedAt: wt.UpdatedAt,
			Comment:   wt.Comment.String,
		})
	}

	respondWithJSON(w, http.StatusOK, workouts_list)
}

// ==============
// GET WORKOUT BY ID
// ==============

func (cfg *apiConfig) getWorkoutByID(w http.ResponseWriter, r *http.Request) {
	workoutID := r.PathValue("workoutID")
	w.Header().Set("Content-Type", "application/json")
	tokenUserID, err := checkValidToken(w, r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}
	parsedWorkoutID, err := uuid.Parse(workoutID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Counldn't parse id", err)
		return
	}
	workout, err := cfg.dbQueries.GetWorkout(r.Context(), database.GetWorkoutParams{
		ID:     parsedWorkoutID,
		UserID: tokenUserID,
	})
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Counldn't get workout", err)
		return
	}

	respondWithJSON(w, http.StatusOK, Workout{
		ID:        workout.ID,
		Name:      workout.Name,
		Comment:   workout.Comment.String,
		CreatedAt: workout.CreatedAt,
		UpdatedAt: workout.UpdatedAt,
	})
}

func (cfg *apiConfig) deleteWorkoutbyID(w http.ResponseWriter, r *http.Request) {
	workoutID := r.PathValue("workoutID")
	workoutIDParsed, err := uuid.Parse(workoutID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Erorr parsing ID", err)
		return
	}

	userID, err := checkValidToken(w, r, cfg.secret)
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
