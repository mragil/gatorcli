-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS (
    INSERT INTO feed_follow (id, created_at, updated_at, user_id, feed_id) 
    VALUES ($1, $2, $3, $4, $5)
    RETURNING id, created_at, updated_at, user_id, feed_id
)
SELECT 
  inserted_feed_follow.id, 
  inserted_feed_follow.created_at, 
  inserted_feed_follow.updated_at, 
  inserted_feed_follow.user_id, 
  inserted_feed_follow.feed_id, 
  users.name AS username, 
  feeds.name AS feedname, 
  feeds.url 
FROM inserted_feed_follow 
INNER JOIN users ON inserted_feed_follow.user_id = users.id 
INNER JOIN feeds ON inserted_feed_follow.feed_id = feeds.id;

-- name: GetFeedFollowsForUser :many
SELECT
  feed_follow.id,
  feed_follow.created_at,
  feed_follow.updated_at,
  feed_follow.user_id,
  feed_follow.feed_id,
  feeds.name AS feedname,
  feeds.url,
  users.name AS username
FROM feed_follow
INNER JOIN users ON feed_follow.user_id = users.id
INNER JOIN feeds ON feed_follow.feed_id = feeds.id
WHERE feed_follow.user_id = $1;

-- name: DeleteFeedFollows :exec
DELETE FROM feed_follow
WHERE feed_follow.user_id = $1 AND feed_follow.feed_id = $2;