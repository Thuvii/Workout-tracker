package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// ///////////////////////////////
// TEST CREATE WORKOUT

func TestCreateWorkout(t *testing.T) {
	cfg := setUpApi(t)

	tests := []struct {
		name       string
		user       string
		body       string
		wantStatus int
	}{
		{
			name:       "valid information",
			user:       `{"email":"user1@gmail.com","password":"1234"}`,
			body:       `{"name":"workout1", "comment":"be careful for those strap"}`,
			wantStatus: http.StatusCreated,
		},
		{
			name:       "invalid name",
			user:       `{"email":"mockUser@gmail.com","password":"1234"}`,
			body:       `{"name":"", "comment":""}`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			login := createUserTest(t, cfg, tt.user)
			reqCreate := httptest.NewRequest("POST", "/api/v1/workouts", strings.NewReader(tt.body))
			recCreate := httptest.NewRecorder()
			reqCreate.Header.Set("Authorization", "Bearer "+login.Token)
			cfg.createWorkoutsHandler(recCreate, reqCreate)

			if recCreate.Code != tt.wantStatus {
				t.Errorf("%s: expected %d, got %d", tt.name, tt.wantStatus, recCreate.Code)
			}
			cfg.resetDB(t, cfg.db)

		})
	}
}

func TestGetAllWorkouts(t *testing.T) {
	cfg := setUpApi(t)
	tests := []struct {
		name          string
		workoutNumber int
		wantStatus    int
	}{
		{
			name:          "Normal test",
			workoutNumber: 10,
			wantStatus:    http.StatusOK,
		},
		{
			name:          "zero workout",
			workoutNumber: 0,
			wantStatus:    http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg.resetDB(t, cfg.db)

			user := createUserTest(t, cfg, `{"email":"mockUser@gmail.com","password":"1234"}`)
			for i := 0; i < tt.workoutNumber; i++ {
				workoutBody := fmt.Sprintf(`{"name":"workout%d","comment":"comment%d"}`, i, i)
				createWorkoutTest(t, cfg, workoutBody, user.Token)
			}

			req := httptest.NewRequest(http.MethodGet, "/api/v1/workouts", nil)
			req.Header.Set("Authorization", "Bearer "+user.Token)
			rec := httptest.NewRecorder()
			cfg.getAllWorkoutsHandler(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("Expected %d, got %d", tt.wantStatus, rec.Code)
			}

			var workouts []Workout
			err := json.NewDecoder(rec.Body).Decode(&workouts)
			if err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}
			if len(workouts) != tt.workoutNumber {
				t.Fatalf("Expected %d workouts, got %d", tt.workoutNumber, len(workouts))
			}
		})
	}
}

func TestGetWorkoutbyID(t *testing.T) {
	cfg := setUpApi(t)

	tests := []struct {
		name        string
		userBody    string
		workoutBody string
		workoutID   string
		wantStatus  int
		wantError   bool
	}{
		{
			name:        "valid infor",
			userBody:    `{"email":"mockUser@gmail.com","password":"1234"}`,
			workoutBody: `{"name":"workout1", "comment":"be careful for those strap"}`,
			workoutID:   "",
			wantStatus:  http.StatusOK,
			wantError:   false,
		},
		{
			name:        "Wrong ID",
			userBody:    `{"email":"mockUser@gmail.com","password":"1234"}`,
			workoutBody: `{"name":"workout1", "comment":"be careful for those strap"}`,
			workoutID:   uuid.New().String(),
			wantStatus:  http.StatusNotFound,
			wantError:   true,
		},
		{
			name:        "Invalid ID",
			userBody:    `{"email":"mockUser@gmail.com","password":"1234"}`,
			workoutBody: `{"name":"workout1", "comment":"be careful for those strap"}`,
			workoutID:   "invalidID",
			wantStatus:  http.StatusInternalServerError,
			wantError:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg.resetDB(t, cfg.db)

			user := createUserTest(t, cfg, tt.userBody)
			created := createWorkoutTest(t, cfg, tt.workoutBody, user.Token)

			ID := created.ID.String()
			if tt.workoutID != "" {
				ID = tt.workoutID
			}

			req := httptest.NewRequest(http.MethodGet, "/api/v1/workouts/{workoutID}", nil)
			req.SetPathValue("workoutID", ID)
			req.Header.Set("Authorization", "Bearer "+user.Token)
			rec := httptest.NewRecorder()

			cfg.getWorkoutByIDHandler(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("Expected %d, got %d", tt.wantStatus, rec.Code)
			}
			get := Workout{}
			err := json.NewDecoder(rec.Body).Decode(&get)
			if err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}
			if (get.ID != created.ID) != tt.wantError {
				t.Fatalf("Expected %v, got %v", created.Name, get.Name)
			}
		})
	}
}

func TestDeleteWorkoutbyID(t *testing.T) {
	cfg := setUpApi(t)

	tests := []struct {
		name        string
		userBody    string
		workoutBody string
		workoutID   string
		wantStatus  int
		wantError   bool
	}{
		{
			name:        "valid infor",
			userBody:    `{"email":"mockUser@gmail.com","password":"1234"}`,
			workoutBody: `{"name":"workout1", "comment":"be careful for those strap"}`,
			workoutID:   "",
			wantStatus:  http.StatusNoContent,
			wantError:   false,
		},
		{
			name:        "Wrong ID",
			userBody:    `{"email":"mockUser@gmail.com","password":"1234"}`,
			workoutBody: `{"name":"workout1", "comment":"be careful for those strap"}`,
			workoutID:   uuid.New().String(),
			wantStatus:  http.StatusNotFound,
			wantError:   true,
		},
		{
			name:        "Invalid ID",
			userBody:    `{"email":"mockUser@gmail.com","password":"1234"}`,
			workoutBody: `{"name":"workout1", "comment":"be careful for those strap"}`,
			workoutID:   "invalidID",
			wantStatus:  http.StatusInternalServerError,
			wantError:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg.resetDB(t, cfg.db)
			user := createUserTest(t, cfg, tt.userBody)
			created := createWorkoutTest(t, cfg, tt.workoutBody, user.Token)

			ID := created.ID.String()
			if tt.workoutID != "" {
				ID = tt.workoutID
			}

			req := httptest.NewRequest(http.MethodGet, "/api/v1/workouts/{workoutID}", nil)
			req.SetPathValue("workoutID", ID)
			req.Header.Set("Authorization", "Bearer "+user.Token)
			rec := httptest.NewRecorder()
			cfg.deleteWorkoutbyIDHandler(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("Expected %d, got %d", tt.wantStatus, rec.Code)
			}
		})
	}
}
