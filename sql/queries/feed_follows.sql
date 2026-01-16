-- name: CreateFeedFollow :one
WITH new_feed_follow AS (
    INSERT INTO feed_follows (id, created_at, updated_at, user_id, feed_id)
    VALUES (
        $1,
        $2,
        $3,
        $4,
        $5
    )
    RETURNING *
) 
SELECT 
    new_feed_follow.*, 
    users.name AS user_name, 
    feeds.name AS feed_name
FROM new_feed_follow
INNER JOIN users ON users.id = new_feed_follow.user_id
INNER JOIN feeds ON feeds.id = new_feed_follow.feed_id;


-- name: GetFeedFollowsForUser :many
SELECT 
    feed_follows.*,
    users.name AS user_name,
    feeds.name AS feed_name,
    feeds.url As feed_url
FROM feed_follows
INNER JOIN users ON feed_follows.user_id = users.id
INNER JOIN feeds ON feed_follows.feed_id = feeds.id
WHERE feed_follows.user_id = $1;


-- name: DeleteFeedFollowForUser :exec
DELETE FROM feed_follows 
WHERE user_id = $1 AND feed_id = $2;
