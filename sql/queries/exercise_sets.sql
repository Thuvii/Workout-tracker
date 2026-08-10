-- name: CreateExerciseSets :one
INSERT INTO exerciseSets(id, workout_id,exercise_id,unit,repetition,weight,created_at,updated_at)
VALUES(
    gen_random_uuid(),
    $1,
    $2,
    $3,
    $4,
    $5,
    NOW(),
    NOW()
)
RETURNING *;


-- name: GetExerciseSetsbyID :many
SELECT * FROM exerciseSets
WHERE id = $1
ORDER BY workout_id;

-- name: GetAllExerciseSetsFromWorkout :many
SELECT E.name AS ex_name,
ES.id,
ES.unit,
ES.weight,
ES.repetition,
ES.created_at,
ES.updated_at 
FROM exerciseSets ES
JOIN exercises E ON ES.exercise_id = E.id
WHERE workout_id = $1;

-- name: UpdateExerciseSet :exec
UPDATE exerciseSets
SET
    unit = COALESCE($1, unit),
    repetition = COALESCE($2, repetition),
    weight = COALESCE($3, weight),
    updated_at = NOW()
WHERE workout_id = $4
  AND exercise_id = $5;

-- name: DeleteExerciseSets :exec
DELETE FROM exerciseSets
WHERE workout_id = $1
  AND exercise_id = $2;