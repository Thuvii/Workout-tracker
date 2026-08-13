package main

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

type Workout struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Comment   string    `json:"comment"`
}

type LoginResp struct {
	User
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

type Exercise struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ExerciseSet struct {
	ID           uuid.UUID `json:"id"`
	ExerciseName string    `json:"exercise_name"`
	Unit         string    `json:"unit"`
	Repetition   int       `json:"repetition"`
	Weight       int       `json:"weight"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type responseError struct {
	Error    error  `json:"error"`
	ErrorMsg string `json:"error_msg"`
}

type workoutStats struct {
	Name         string
	Comment      string
	Exname       string
	TotalSets    int64
	TotalReps    int64
	TotalVolumne int64
}
type workoutDetail struct {
	Name       string
	Comment    string
	Exname     string
	ID         uuid.UUID
	WorkoutID  uuid.UUID
	ExerciseID uuid.UUID
	Unit       string
	Repetition int32
	Weight     int32
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
