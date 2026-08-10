
-- name: WorkoutDetail :many
select W.name,
W.comment,
E.name As exName,
EX.*
from workouts W
join exerciseSets EX ON EX.workout_id = W.id
join exercises E ON E.id = EX.exercise_id
WHERE W.user_id = $1;


-- name: WorkoutStats :many
select W.name,
W.comment,
E.name As exName,
Count(EX.exercise_id) as total_sets,
SUM(EX.repetition) as total_reps,
SUM(EX.weight * EX.repetition) as total_volumne
from workouts W
join exerciseSets EX ON EX.workout_id = W.id
join exercises E ON E.id = EX.exercise_id
WHERE W.user_id = $1
GROUP BY W.name,W.comment,exName;