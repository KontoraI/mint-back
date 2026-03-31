SELECT
    c.id,
    c.title,
    (
        SELECT count(*) FROM chat_members
        WHERE chat_id = c.id
    ) AS members_count,
    (
        SELECT
            coalesce(json_agg(json_build_object(
                'id', u.id,
                'username', u.username,
                'avatar_path', u.avatar_path
            )), '[]')
        FROM chat_members AS cm
        INNER JOIN users AS u ON cm.user_id = u.id
        WHERE cm.chat_id = c.id
    ) AS members,
    (
        SELECT
            json_build_object(
                'id', m.id,
                'title', m.title,
                'created_at', m.created_at,
                'sender_id', m.sender_id,
                'sender',
                json_build_object(
                    'id', su.id,
                    'username', su.username,
                    'avatar_path', su.avatar_path
                )
            )
        FROM messages AS m
        INNER JOIN users AS su ON m.sender_id = su.id
        WHERE m.chat_id = c.id
        ORDER BY m.created_at DESC
        LIMIT 1
    ) AS last_message
FROM chats AS c
INNER JOIN chat_members AS cm_filter ON c.id = cm_filter.chat_id
WHERE cm_filter.user_id = $1;
