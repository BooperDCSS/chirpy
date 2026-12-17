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
    users.*
FROM
    users
INNER JOIN refresh_tokens ON users.id = refresh_tokens.user_ID
WHERE
    refresh_tokens.token = $1
AND revoked_at IS NULL
AND expires_at > NOW();

-- name: RevokeRefreshToken :one

UPDATE refresh_tokens
SET
    updated_at = NOW(),
    revoked_at = NOW()
WHERE
    token = $1
RETURNING
    *;
