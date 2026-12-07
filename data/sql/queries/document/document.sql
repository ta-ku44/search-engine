-- name: CreateDocument :one
INSERT INTO documents (url, title, body, content_hash)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetDocument :one
SELECT * FROM documents WHERE id = $1;