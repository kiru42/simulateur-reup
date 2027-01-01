-- name: UserByID :one
SELECT * FROM users WHERE id = ?;

-- name: UserByEmail :one
SELECT * FROM users WHERE email = ?;

-- name: InsertUser :one
INSERT INTO users (name, email, password, created_at, updated_at)
VALUES (sqlc.arg(name), sqlc.arg(email), sqlc.arg(password), sqlc.arg(now), sqlc.arg(now))
RETURNING *;

-- name: RevokeSessions :one
UPDATE users SET session_version = session_version + 1, updated_at = ?
WHERE id = ? RETURNING session_version;

-- name: SetPassword :one
UPDATE users SET password = ?, session_version = session_version + 1, updated_at = ?
WHERE id = ? RETURNING session_version;
