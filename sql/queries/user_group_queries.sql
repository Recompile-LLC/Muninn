
-- name: RemoveUserGroups :exec
DELETE FROM User_Group
WHERE "user_id" = ?;

-- name: AddUserGroup :exec
INSERT INTO User_Group (
    "user_id", "group_name"
) VALUES (
    ?, ?
)