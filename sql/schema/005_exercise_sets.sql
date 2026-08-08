-- +goose Up
CREATE TABLE exerciseSets(
    id UUID PRIMARY KEY,
    workout_id  UUID NOT NULL REFERENCES workouts(id)  ON DELETE CASCADE,
    exercise_id UUID NOT NULL REFERENCES exercises(id) ON DELETE CASCADE,
    unit TEXT NOT NULL DEFAULT 'lb',
    repetition INTEGER NOT NULL,
    weight NUMERIC NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL

);

-- +goose Down
DROP TABLE exerciseSets;