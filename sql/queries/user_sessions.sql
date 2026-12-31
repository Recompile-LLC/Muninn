
-- name: CreateUserSession :exec
INSERT INTO User_Session (
    "user_id", "token_hash", "expiry"
) VALUES (
    ?, ?, ?
);

-- name: SessionWithToken :one
SELECT * FROM User_Session
WHERE "token_hash" = ?;

-- name: UserAndSessionFromToken :one
SELECT sqlc.embed(user), sqlc.embed(user_session)
FROM User_Session
JOIN User ON User_Session."user_id" = User."id"
WHERE User_Session."token_hash" = ?;

-- name: DeleteUserSession :exec
DELETE FROM User_Session
WHERE "token_hash" = ?;
