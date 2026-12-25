-- name: ListBooks :many
SELECT * FROM books ORDER BY id DESC;

-- name: GetBook :one
SELECT * FROM books WHERE id = ?;

-- name: GetLastCover :one
SELECT cover FROM books ORDER BY id DESC LIMIT 1;

-- name: CreateBook :one
INSERT INTO books (title, author, isbn, status, notes, cover)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: UpdateBook :execrows
UPDATE books
SET title = ?, author = ?, isbn = ?, status = ?, notes = ?, cover = ?
WHERE id = ?;

-- name: UpdateBookStatus :execrows
UPDATE books SET status = ? WHERE id = ?;

-- name: DeleteBook :exec
DELETE FROM books WHERE id = ?;
