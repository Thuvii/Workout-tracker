-- name: CreateRefreshToken :one
INSERT INTO refreshToken(token, created_at, updated_at, user_id, expires_at,revoked_at)
VALUES(
    $1,
    NOW(),
    NOW(),
    $2,
    $3,
    $4
)
RETURNING *;


-- name: RevokeAllRefreshToken :exec
UPDATE refreshToken
SET updated_at = NOW(), revoked_at = NOW()
WHERE user_id = $1
AND revoked_at IS NULL;

-- name: RevokeRefreshTokenIfActive :one
UPDATE refreshToken
SET updated_at = NOW(), revoked_at = NOW()
WHERE token = $1 AND revoked_at IS NULL AND expires_at > NOW()
RETURNING user_id;

-- name: GetRefreshTokenInfo :one
SELECT  user_id, expires_at, revoked_at
FROM refreshToken
WHERE token = $1;