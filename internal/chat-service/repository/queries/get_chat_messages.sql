SELECT
    m.id,
    m.chat_id,
    m.sender_id,
    m.title,
    m.created_at,
    json_build_object(
        'id', u.id, 'username', u.username, 'avatar_path', u.avatar_path
    ) AS sender
FROM messages AS m
INNER JOIN users AS u ON m.sender_id = u.id
WHERE m.chat_id = $1
ORDER BY m.created_at DESC LIMIT 20;
