-- name: CreateFeedFollow :one
INSERT INTO feed_follows(id,created_at,updated_at,user_id,feed_id)
VALUES($1,$2,$3,$4,$5)
RETURNING *;

/*
lets give user all of the feed currentlly the are following
*/

-- name: GetFeedFollows :many
SELECT * FROM feed_follows WHERE user_id=$1;


/*
    here we are using the user_id because when some reuqest for deelete is
     happend and the user doesn't exist so wee need to check for use_id to be present on feeds table

*/
-- name: DeleteFeedFollow :exec
DELETE from feed_follows WHERE id = $1 AND user_id=$2;