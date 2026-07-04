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
		Name    string    `json:"name"`
		Comment string    `json:"comment"`
		User_ID uuid.UUID `json:"user_id"`
	}

	type ResponseBody struct {
		Workout
	}

	resbody := RequestBody{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&resbody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Counldn't decode", err)
		return
	}

	workout, err := cfg.dbQueries.CreateWorkout(r.Context(), database.CreateWorkoutParams{
		Name: resbody.Name,
		Comment: sql.NullString{
			String: resbody.Comment,
			Valid:  resbody.Comment != "",
		},
		UserID: resbody.User_ID,
	})

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Counldn't create workout", err)
		return
	}
	respondWithJSON(w, http.StatusOK, ResponseBody{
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
	workouts, err := cfg.dbQueries.GetAllWorkout(r.Context())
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
	workoutID_parse, err := uuid.Parse(workoutID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Counldn't parse id", err)
		return
	}
	workout, err := cfg.dbQueries.GetWorkout(r.Context(), workoutID_parse)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Counldn't get workout", err)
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
