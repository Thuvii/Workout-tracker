package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateExerciseSet(t *testing.T) {
	cfg := setUpApi(t)
	cfg.resetDB(t, cfg.db)

	user := createUserTest(t, cfg, `{"email":"mockUser@gmail.com","password":"1234"}`)
	workout := createWorkoutTest(t, cfg, `{"name":"mockWorkout", "comment":"this is a mock"}`, user.Token)
	exercise := createExerciseTest(t, cfg, `{"name":"mockExercise"}`, user.Token)

	tests := []struct {
		name       string
		workoutID  string
		exerciseID string
		body       string
		wantStatus int
	}{
		{
			name:       "valid information",
			workoutID:  workout.ID.String(),
			exerciseID: exercise.ID.String(),
			body:       `{"unit":"","repetition":10,"weight":125}`,
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid information",
			workoutID:  "",
			exerciseID: exercise.ID.String(),
			body:       `{"unit":"","repetition":10,"weight":125}`,
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "invalid body",
			workoutID:  workout.ID.String(),
			exerciseID: exercise.ID.String(),
			body:       `{}`,
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			req := httptest.NewRequest(http.MethodPost, "/api/v1/workouts/{workoutID}/exercises/{exerciseID}/sets", strings.NewReader(tt.body))
			req.Header.Set("Authorization", "Bearer "+user.Token)
			if tt.workoutID != "" {
				req.SetPathValue("workoutID", tt.workoutID)
			}
			if tt.exerciseID != "" {
				req.SetPathValue("exerciseID", tt.exerciseID)
			}
			rec := httptest.NewRecorder()

			cfg.createExerciseSetsHandler(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("Expected %d, got %d", tt.wantStatus, rec.Code)
			}

		})
	}
}

func TestGetExerciseSet(t *testing.T) {
	cfg := setUpApi(t)
	cfg.resetDB(t, cfg.db)

	user := createUserTest(t, cfg, `{"email":"mockUser@gmail.com","password":"1234"}`)
	workout := createWorkoutTest(t, cfg, `{"name":"mockWorkout", "comment":"this is a mock"}`, user.Token)
	exercise := createExerciseTest(t, cfg, `{"name":"mockExercise"}`, user.Token)
	createExerciseSetTest(t, cfg, `{"unit":"","repetition":10,"weight":125}`, user.Token, workout.ID.String(), exercise.ID.String())

	tests := []struct {
		name       string
		workoutID  string
		wantStatus int
	}{
		{
			name:       "valid information",
			workoutID:  workout.ID.String(),
			wantStatus: http.StatusOK,
		},
		{
			name:       "wrong workoutID",
			workoutID:  exercise.ID.String(),
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/workouts/{workoutID}/sets", nil)
			req.Header.Set("Authorization", "Bearer "+user.Token)

			req.SetPathValue("workoutID", tt.workoutID)

			rec := httptest.NewRecorder()

			cfg.getAllExerciseSetsHandler(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("Expected %d, got %d", tt.wantStatus, rec.Code)
			}
		})
	}
}
