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


-- name: GetAllWorkout :many
SELECT * FROM workouts
WHERE user_id = $1
ORDER BY created_at ASC;

-- name: GetWorkout :one
SELECT * FROM workouts
WHERE id = $1
AND user_id = $2;

-- name: DeleteWorkout :exec
DELETE FROM workouts
WHERE id = $1;

-- name: UpdateWorkout :exec
UPDATE workouts
SET name = $1,
comment = $2,
updated_at = NOW()
WHERE id = $3;