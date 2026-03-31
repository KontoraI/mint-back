WITH target AS (
    SELECT id FROM users
    WHERE username = $2
)

UPDATE friend_requests
SET status = 'accepted'
FROM target
WHERE
    user1_id = LEAST($1, target.id)
    AND user2_id = GREATEST($1, target.id)
    AND to_id = $1
    AND status = 'pending'
RETURNING target.id;
