SELECT u.*
FROM users AS u
INNER JOIN friend_requests AS fr ON (u.id = fr.user1_id OR u.id = fr.user2_id)
WHERE
    fr.status = 'pending'
    AND fr.to_id = $1
    AND u.id != $1;
