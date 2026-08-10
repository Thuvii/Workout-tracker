-- name: CreateExercise :one
INSERT INTO exercises(id, user_id, name, created_at, updated_at)
VALUES(
     gen_random_uuid(),
     $1,
     $2,
     NOW(),
     NOW()
)
RETURNING *;

-- name: GetExercisesbyID :one
SELECT *
FROM exercises
WHERE id = $1
ORDER BY name;

-- name: GetExercises :many
SELECT *
FROM exercises
WHERE user_id IS NULL
   OR user_id = $1
ORDER BY name;



-- name: UpdateExercise :exec
UPDATE exercises
SET name = $1, 
updated_at = NOW()
WHERE user_id = $2 and id = $3;

-- name: DeleteExercise :exec
DELETE FROM exercises
WHERE id = $1 and user_id = $2;