-- name: ListMonitors :many
SELECT * FROM monitors ORDER BY id;

-- name: GetMonitor :one
SELECT * FROM monitors WHERE id = ?;

-- name: CreateMonitor :one
INSERT INTO monitors (name, url, interval_seconds)
VALUES (?, ?, ?)
RETURNING *;

-- name: UpdateMonitor :one
UPDATE monitors
SET name = ?, url = ?, interval_seconds = ?
WHERE id = ?
RETURNING *;

-- name: DeleteMonitor :exec
DELETE FROM monitors WHERE id = ?;
