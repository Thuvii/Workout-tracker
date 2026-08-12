package main

import (
	"encoding/json"
	"net/http"
	"tracker/internal/database"

	"github.com/google/uuid"
)

// ==============
// CREATE ADMIN EXERCISE
// ==============
func (cfg *apiConfig) createAdminExerciseHandler(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		respondWithError(w, http.StatusForbidden, "Reset is only allowed in dev environment.", nil)
		return
	}
	type requestBody struct {
		Name string `json:"name"`
	}
	type responseBody struct {
		Exercise
	}

	requestbody := requestBody{}
	err := json.NewDecoder(r.Body).Decode(&requestbody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode request", err)
		return
	}
	if requestbody.Name == "" {
		respondWithError(w, http.StatusBadRequest, "Name is required", err)
		return
	}
	exercise, err := cfg.dbQueries.CreateExercise(r.Context(), database.CreateExerciseParams{
		Name: requestbody.Name,
		UserID: uuid.NullUUID{
			UUID:  uuid.Nil,
			Valid: false,
		},
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create exercise", err)
		return
	}
	respondWithJSON(w, http.StatusOK, responseBody{
		Exercise: Exercise{
			ID:        exercise.ID,
			Name:      exercise.Name,
			CreatedAt: exercise.CreatedAt,
			UpdatedAt: exercise.UpdatedAt,
		},
	})
}

func (cfg *apiConfig) createExerciseHandler(w http.ResponseWriter, r *http.Request) {
	user_id, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}
	type requestBody struct {
		Name string `json:"name"`
	}
	type responseBody struct {
		Exercise
	}

	requestbody := requestBody{}
	err = json.NewDecoder(r.Body).Decode(&requestbody)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode request", err)
		return
	}
	if requestbody.Name == "" {
		respondWithError(w, http.StatusBadRequest, "Name is required", err)
		return
	}
	exercise, err := cfg.dbQueries.CreateExercise(r.Context(), database.CreateExerciseParams{
		Name: requestbody.Name,
		UserID: uuid.NullUUID{
			UUID:  user_id,
			Valid: user_id != uuid.Nil,
		},
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create exercise", err)
		return
	}
	respondWithJSON(w, http.StatusOK, responseBody{
		Exercise: Exercise{
			ID:        exercise.ID,
			Name:      exercise.Name,
			CreatedAt: exercise.CreatedAt,
			UpdatedAt: exercise.UpdatedAt,
		},
	})
}

// ==============
// GET EXERCISE
// ==============

func (cfg *apiConfig) getExercisesHandler(w http.ResponseWriter, r *http.Request) {
	var userID uuid.UUID
	checkHeader := r.Header.Get("Authorization")
	if checkHeader != "" {
		var err error
		userID, err = checkValidToken(r, cfg.secret)
		if err != nil {
			respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
			return
		}
	}

	exercises, err := cfg.dbQueries.GetExercises(r.Context(), uuid.NullUUID{
		UUID:  userID,
		Valid: userID != uuid.Nil,
	})
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couldn't get exercises", err)
		return
	}

	exercises_list := []Exercise{}
	for _, ex := range exercises {
		exercises_list = append(exercises_list, Exercise{
			ID:        ex.ID,
			Name:      ex.Name,
			CreatedAt: ex.CreatedAt,
			UpdatedAt: ex.UpdatedAt,
		})
	}
	respondWithJSON(w, http.StatusOK, exercises_list)
}

// ==============
// UPDATE EXERCISE
// ==============

func (cfg *apiConfig) updateExercisesHandler(w http.ResponseWriter, r *http.Request) {
	exID := r.PathValue("exerciseID")
	exIDParsed, err := uuid.Parse(exID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't parse exerciseID", err)
		return
	}
	type requestBody struct {
		Name string `json:"name"`
	}

	userID, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	exercise := Exercise{}
	err = json.NewDecoder(r.Body).Decode(&exercise)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode request body", err)
		return
	}
	if exercise.Name == "" {
		respondWithError(w, http.StatusBadRequest, "Name is required", err)
		return
	}
	err = cfg.dbQueries.UpdateExercise(r.Context(), database.UpdateExerciseParams{
		Name: exercise.Name,
		UserID: uuid.NullUUID{
			UUID:  userID,
			Valid: userID != uuid.Nil,
		},
		ID: exIDParsed,
	})

	w.WriteHeader(http.StatusNoContent)
}

// ==============
// DELETE EXERCISE
// ==============

func (cfg *apiConfig) deleteExercisesHandler(w http.ResponseWriter, r *http.Request) {
	exID := r.PathValue("exerciseID")
	exIDParsed, err := uuid.Parse(exID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't parse exerciseID", err)
		return
	}
	userID, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	exercise := Exercise{}
	err = json.NewDecoder(r.Body).Decode(&exercise)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode request body", err)
		return
	}

	err = cfg.dbQueries.DeleteExercise(r.Context(), database.DeleteExerciseParams{
		ID: exIDParsed,
		UserID: uuid.NullUUID{
			UUID:  userID,
			Valid: userID != uuid.Nil,
		},
	})

	w.WriteHeader(http.StatusNoContent)
}
