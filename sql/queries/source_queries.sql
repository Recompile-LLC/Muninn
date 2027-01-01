
-- name: CreateSource :one
INSERT INTO Source (
    "id", "name", "token_hash"
) VALUES (
    ?, ?, ?
)
RETURNING *;

-- name: SourceByTokenHash :one
SELECT * FROM Source
WHERE "token_hash" = ?;

-- name: RotateSourceToken :one
UPDATE Source
SET "token_hash" = ?
WHERE id = ?
RETURNING *;

-- name: DeleteSource :exec
DELETE FROM Source
WHERE "id" = ?;