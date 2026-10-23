-- name: CreateFeed :one
INSERT INTO feeds(
    id, created_at, updated_at, name, url, user_id
)
VALUES(
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
Returning *;

-- name: GetFeedsJoinUserName :many
SELECT feeds.id,feeds.name, feeds.created_at,feeds.updated_at,feeds.url,feeds.user_id,users.name as UserName
FROM feeds
JOIN users ON users.id = feeds.user_id;

-- name: GetFeedByURL :one
SELECT id,name,created_at,updated_at
FROM feeds
WHERE url = $1;