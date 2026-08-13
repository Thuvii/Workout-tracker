package main

import (
	"encoding/json"
	"net/http"
	"tracker/internal/database"

	"github.com/google/uuid"
)

type createExerciseRequest struct {
	Name string `json:"name"`
}

// ==============
// CREATE ADMIN EXERCISE
// ==============
//
// @Summary Admin/Test create exercise
// @Description Create exercise by admin/test
// @Tags Admin
// @Accept json
// @Produce json
// @Param exercise body createExerciseRequest true "Exercise"
// @Success 200 {object} Exercise
// @Failure 403 {object} responseError
// @Failure 400 {object} responseError
// @Failure 500 {object} responseError
// @Router /api/v1/admin/exercises [post]
func (cfg *apiConfig) createAdminExerciseHandler(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		respondWithError(w, http.StatusForbidden, "This is only allowed in dev environment.", nil)
		return
	}

	requestbody := createExerciseRequest{}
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
	respondWithJSON(w, http.StatusOK, Exercise{
		ID:        exercise.ID,
		Name:      exercise.Name,
		CreatedAt: exercise.CreatedAt,
		UpdatedAt: exercise.UpdatedAt,
	},
	)
}

// ==============
// CREATE EXERCISE
// ==============
//
// @Summary Create a exercise
// @Description Create a exercise for the authenticated user
// @Tags Exercises
// @Accept json
// @Produce json
// @Param exercise body createExerciseRequest true "Exercise"
// @Success 200 {object} Exercise
// @Failure 400 {object} responseError
// @Failure 401 {object} responseError
// @Failure 500 {object} responseError
// @Security BearerAuth
// @Router /api/v1/exercises [post]
func (cfg *apiConfig) createExerciseHandler(w http.ResponseWriter, r *http.Request) {
	user_id, err := checkValidToken(r, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	requestbody := createExerciseRequest{}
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
	respondWithJSON(w, http.StatusOK, Exercise{
		ID:        exercise.ID,
		Name:      exercise.Name,
		CreatedAt: exercise.CreatedAt,
		UpdatedAt: exercise.UpdatedAt,
	},
	)
}

// ==============
// GET EXERCISE
// ==============
//
// @Summary Get all exercises
// @Description Get all exercises from user/seeded
// @Tags Exercises
// @Accept json
// @Produce json
// @Param exercise body createExerciseRequest true "Exercise"
// @Success 200 {object} Exercise
// @Failure 404 {object} responseError
// @Failure 401 {object} responseError
// @Security BearerAuth
// @Router /api/v1/exercises [get]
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
//
// @Summary Update an exercise by ID
// @Description  Update an exercise by ID for the authenticated user
// @Tags Exercises
// @Accept json
// @Produce json
// @Param exercise body createExerciseRequest true "Exercise"
// @Param exerciseID path string true "Exercise ID"
// @Success 204 "Exercise Updated"
// @Failure 400 {object} responseError
// @Failure 401 {object} responseError
// @Failure 500 {object} responseError
// @Security BearerAuth
// @Router /api/v1/exercises{exerciseID} [put]
func (cfg *apiConfig) updateExercisesHandler(w http.ResponseWriter, r *http.Request) {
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

	exercise := createExerciseRequest{}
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
//
// @Summary Delete an exercise
// @Description Delete an exercise for the authenticated user
// @Tags Exercises
// @Param exerciseID path string true "exercise ID"
// @Success 204 "Exercise deleted"
// @Failure 401 {object} responseError
// @Failure 500 {object} responseError
// @Security BearerAuth
// @Router /api/v1/workouts/{exerciseID} [delete]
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
