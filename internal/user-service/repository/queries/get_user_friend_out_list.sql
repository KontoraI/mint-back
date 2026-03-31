SELECT u.*
FROM users AS u
INNER JOIN friend_requests AS fr ON u.id = fr.to_id
WHERE
    fr.status = 'pending'
    AND (fr.user1_id = $1 OR fr.user2_id = $1)
    AND fr.to_id != $1;
