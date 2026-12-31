
-- name: RemoveGroupsFromUser :exec
DELETE FROM User_Group
WHERE "user_id" = ?;

-- name: AddUserToGroup :exec
INSERT INTO User_Group (
    "user_id", "group_name"
) VALUES (
    ?, ?
)