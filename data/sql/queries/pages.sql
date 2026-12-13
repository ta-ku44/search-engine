-- name: UpsertPage :one
INSERT INTO pages (url, title, body, content_hash)
VALUES ($1, $2, $3, $4)
ON CONFLICT (url) DO UPDATE SET
  title        = EXCLUDED.title,
  body         = EXCLUDED.body,
  fetched_at   = now(),
  seq          = CASE WHEN pages.content_hash <> EXCLUDED.content_hash
                      THEN nextval('pages_seq') ELSE pages.seq END,
  content_hash = EXCLUDED.content_hash
RETURNING *;

-- name: GetPage :one
SELECT * FROM pages WHERE id = $1;
