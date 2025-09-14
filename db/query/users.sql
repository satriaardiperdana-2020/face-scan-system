-- name: CreateUser :one
INSERT INTO users (name, email, face_embedding)
VALUES ($1, $2, $3)
    RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1 LIMIT 1;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE email = $1 LIMIT 1;

-- name: ListUsers :many
SELECT * FROM users
ORDER BY name;

-- name: CreateAttendance :one
INSERT INTO attendances (user_id, location, confidence)
VALUES ($1, $2, $3)
    RETURNING *;

-- name: GetUserAttendances :many
SELECT * FROM attendances
WHERE user_id = $1
ORDER BY timestamp DESC;