-- name: GetUserByEmail :one
SELECT id, name, email, password_hash, role, workspace_id, created_at, updated_at
FROM users
WHERE email = ? AND deleted_at IS NULL
LIMIT 1;

-- name: GetUserByID :one
SELECT id, name, email, password_hash, role, workspace_id, created_at, updated_at
FROM users
WHERE id = ? AND deleted_at IS NULL
LIMIT 1;

-- name: CreateUser :execresult
INSERT INTO users (name, email, password_hash, role, workspace_id, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, NOW(), NOW());

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = ?, updated_at = NOW()
WHERE id = ?;
