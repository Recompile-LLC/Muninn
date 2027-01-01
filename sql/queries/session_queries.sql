
-- name: CreateSession :exec
INSERT INTO User_Session (
    "user_id", "token_hash", "expiry"
) VALUES (
    ?, ?, ?
);

-- name: SessionByTokenHash :one
SELECT * FROM User_Session
WHERE "token_hash" = ?;

-- name: UserAndSessionByTokenHash :one
SELECT sqlc.embed(user), sqlc.embed(user_session)
FROM User_Session
JOIN User ON User_Session."user_id" = User."id"
WHERE User_Session."token_hash" = ?;

-- name: DeleteSession :exec
DELETE FROM User_Session
WHERE "token_hash" = ?;
