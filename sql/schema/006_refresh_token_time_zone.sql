-- +goose Up
ALTER TABLE refreshToken
ALTER COLUMN revoked_at TYPE TIMESTAMPTZ 
USING revoked_at AT TIME ZONE 'UTC';

ALTER TABLE refreshToken
ALTER COLUMN expires_at TYPE TIMESTAMPTZ 
USING expires_at AT TIME ZONE 'UTC';

-- +goose Down
ALTER TABLE refreshToken 
ALTER COLUMN expires_at TYPE TIMESTAMP 
USING expires_at AT TIME ZONE 'UTC';

ALTER TABLE refreshToken
ALTER COLUMN revoked_at TYPE TIMESTAMP
USING revoked_at AT TIME ZONE 'UTC';