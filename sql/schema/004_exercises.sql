-- +goose Up
CREATE TABLE exercises(
    id UUID PRIMARY KEY,
    user_id  UUID REFERENCES users(id)  ON DELETE CASCADE,
    name TEXT NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);

-- +goose Down
DROP TABLE exercises;