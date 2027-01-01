
-- name: UserByIdentity :one
SELECT * FROM User
WHERE "issuer" = ? AND "subject" = ?;

-- name: CreateUser :one
INSERT INTO User (
    "subject", "issuer", "email", "display_name", "is_admin"
) VALUES (
    ?, ?, ?, ?, (NOT EXISTS (SELECT 1 FROM User))
)
RETURNING *;

-- name: UpdateUserProfile :one
UPDATE User
SET "email" = ?, "display_name" = ?
WHERE id = ?
RETURNING *;
