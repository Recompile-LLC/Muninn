
-- name: CreateSource :one
INSERT INTO Source (
    "id", "name", "token_hash"
) VALUES (
    ?, ?, ?
)
RETURNING *;

-- name: SourceWithToken :one
SELECT * FROM Source
WHERE "token_hash" = ?;

-- name: UpdateSourceToken :one
UPDATE Source
SET "token_hash" = ?
WHERE id = ?
RETURNING *;

-- name: DeleteSourceWithID :exec
DELETE FROM Source
WHERE "id" = ?;