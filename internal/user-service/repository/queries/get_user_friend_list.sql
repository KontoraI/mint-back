SELECT u.*
FROM users AS u
INNER JOIN friend_requests AS fr
    ON (
        (fr.user1_id = $1 AND u.id = fr.user2_id)
        OR (fr.user2_id = $1 AND u.id = fr.user1_id)
    )
WHERE fr.status = 'accepted';
