-- name: StoreRefreshToken :one

INSERT INTO refresh_tokens (
    token,
    created_at,
    updated_at,
    user_ID,
    expires_at,
    revoked_at
)
VALUES (
    $1,
    NOW(),
    NOW(),
    $2,
    $3,
    $4
)
RETURNING *;

-- name: GetUserFromRefreshToken :one

SELECT
    user_ID, revoked_at
FROM
    refresh_tokens
WHERE
    token = $1;

-- name: RevokeRefreshToken :one

UPDATE refresh_tokens
SET
    updated_at = NOW(),
    revoked_at = NOW()
WHERE
    token = $1
RETURNING
    revoked_at;
