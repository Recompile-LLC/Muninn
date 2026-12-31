
-- name: CreateUserSession :exec
INSERT INTO User_Session (
    "user_id", "token_hash", "expiry"
) VALUES (
    ?, ?, ?
);

-- name: SessionWithToken :one
SELECT * FROM User_Session
WHERE "token_hash" = ?;

-- name: DeleteUserSession :exec
DELETE FROM User_Session
WHERE "token_hash" = ?;