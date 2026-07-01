-- name: CreateWorkout :one
INSERT INTO workouts (id, name, comment, created_at, updated_at, user_id)
VALUES(
    gen_random_uuid(),
    $1,
    $2,
    NOW(),
    NOW(),
    $3
)
RETURNING *;