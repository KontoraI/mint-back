WITH added_member AS (
    INSERT INTO chat_members (chat_id, user_id)
    VALUES ($1, $2)
    ON CONFLICT DO NOTHING
    RETURNING chat_id
),

chat_info AS (
    SELECT
        c.id,
        c.title
    FROM chats AS c
    WHERE c.id = $1
),

members_list AS (
    SELECT
        COALESCE(JSON_AGG(JSON_BUILD_OBJECT(
            'id', u.id,
            'username', u.username,
            'avatar_path', u.avatar_path
        )), '[]') AS members,
        COUNT(*) AS members_count
    FROM chat_members AS cm
    INNER JOIN users AS u ON cm.user_id = u.id
    WHERE cm.chat_id = $1
),

messages_list AS (
    SELECT COALESCE(JSON_AGG(t), '[]') AS messages
    FROM (
        SELECT
            m.id,
            m.chat_id,
            m.sender_id,
            m.title,
            m.created_at,
            JSON_BUILD_OBJECT(
                'id', u.id, 'username', u.username, 'avatar_path', u.avatar_path
            ) AS sender
        FROM messages AS m
        INNER JOIN users AS u ON m.sender_id = u.id
        WHERE m.chat_id = $1
        ORDER BY m.created_at DESC
        LIMIT 20
    ) AS t
)

SELECT
    c.id,
    c.title,
    ml.members,
    ml.members_count,
    msl.messages,
    (
        SELECT
            JSON_BUILD_OBJECT(
                'id', m.id,
                'title', m.title,
                'created_at', m.created_at,
                'sender_id', m.sender_id,
                'sender',
                JSON_BUILD_OBJECT('id', su.id, 'username', su.username)
            )
        FROM messages AS m
        INNER JOIN users AS su ON m.sender_id = su.id
        WHERE m.chat_id = c.id
        ORDER BY m.created_at DESC
        LIMIT 1
    ) AS last_message
FROM chat_info AS c
LEFT JOIN members_list AS ml ON true
LEFT JOIN messages_list AS msl ON true;
