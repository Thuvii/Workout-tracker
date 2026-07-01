-- +goose Up
CREATE TABLE workouts(
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    comment TEXT,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    user_id  UUID NOT NULL REFERENCES users(id)  ON DELETE CASCADE
);

-- +goose Down
DROP TABLE workouts;