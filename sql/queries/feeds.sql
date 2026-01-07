-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, author_name)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *;


-- name: GetAllFeeds :many
SELECT * FROM feeds;


-- name: GetFeed :one
SELECT * FROM feeds WHERE url = $1;

-- name: MarkFeedFetched :exec
UPDATE feeds
SET last_fetched_at = NOW(), updated_at = NOW() 
WHERE id = $1;
