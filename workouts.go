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

func (cfg *apiConfig) createWorkouts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	type RequestBody struct {
		Name    string `json:"name"`
		Comment string `json:"comment"`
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

	test_uuid := uuid.New()

	workout, err := cfg.dbQueries.CreateWorkout(r.Context(), database.CreateWorkoutParams{
		Name: resbody.Name,
		Comment: sql.NullString{
			String: resbody.Comment,
			Valid:  resbody.Comment != "",
		},
		UserID: test_uuid,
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
