WITH target_user AS (
    SELECT id FROM users
    WHERE username = $2
),

inserted AS (
    INSERT INTO friend_requests (user1_id, user2_id, to_id, status)
    SELECT
        LEAST($1, id) AS user1_id,
        GREATEST($1, id) AS user2_id,
        id AS to_id,
        'pending' AS status
    FROM target_user
    ON CONFLICT DO NOTHING
    RETURNING to_id
)

SELECT
    t.id,
    i.to_id
FROM target_user AS t
LEFT JOIN inserted AS i ON t.id = i.to_id;
