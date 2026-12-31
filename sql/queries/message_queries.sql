
-- name: CreateMessage :one
INSERT INTO Message (
    "source_id", "title", "body", "link", "priority", "group_key"
) VALUES (
    ?, ?, ?, ?, ?, ?
)
RETURNING *;