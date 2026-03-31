WITH target AS (
    SELECT id FROM users
    WHERE username = $2
)

DELETE FROM friend_requests
USING target
WHERE
    user1_id = LEAST($1, target.id)
    AND user2_id = GREATEST($1, target.id)
    AND status = 'pending'
    AND to_id = target.id
RETURNING target.id;
