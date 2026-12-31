
-- name: CreateUserMessage :exec
INSERT INTO User_Message (
    "user_id", "message_id"
) VALUES (
    ?, ?
);

-- name: GetUserMessages :many
SELECT sqlc.embed(user_message), sqlc.embed(message)
FROM User_Message
JOIN Message ON User_Message."message_id" = Message."id"
WHERE User_Message."user_id" = ?
ORDER BY User_Message."message_id" DESC;

-- name: UpdateUserMessageReadAt :one
UPDATE User_Message
SET "read_at" = CURRENT_TIMESTAMP
WHERE "user_id" = ? AND "message_id" = ?
RETURNING *;

-- name: UpdateUserMessageDismissedAt :one
UPDATE User_Message
SET "dismissed_at" = CURRENT_TIMESTAMP
WHERE "user_id" = ? AND "message_id" = ?
RETURNING *;

-- name: CreateUserMessagesForAll :exec
INSERT INTO User_Message ("user_id", "message_id")
SELECT "id", CAST(sqlc.arg(message_id) AS INTEGER) FROM User;

-- name: ListInboxGroups :many
SELECT sqlc.embed(message), grouped.total, grouped.unread
FROM (
    SELECT
        MAX(m."id") AS latest_id,
        COUNT(*) AS total,
        COUNT(*) - COUNT(um."read_at") AS unread
    FROM User_Message AS um
    JOIN Message AS m ON m."id" = um."message_id"
    WHERE um."user_id" = ? AND um."dismissed_at" IS NULL
    GROUP BY m."group_key", m."source_id"
) AS grouped
JOIN Message ON Message."id" = grouped.latest_id
ORDER BY grouped.latest_id DESC;

-- name: ListGroupMessages :many
SELECT sqlc.embed(message), sqlc.embed(user_message)
FROM User_Message
JOIN Message ON Message."id" = User_Message."message_id"
WHERE User_Message."user_id" = ?
  AND Message."source_id" IS ?
  AND Message."group_key" = ?
  AND User_Message."dismissed_at" IS NULL
ORDER BY Message."id" DESC;

-- name: DismissGroup :exec
UPDATE User_Message
SET "dismissed_at" = CURRENT_TIMESTAMP
WHERE "user_id" = ?
  AND "dismissed_at" IS NULL
  AND "message_id" IN (SELECT "id" FROM Message WHERE "group_key" = ? AND "source_id" IS ?);