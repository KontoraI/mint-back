WITH inserted_msg AS (
    INSERT INTO messages (sender_id, chat_id, title)
    VALUES ($1, $2, $3)
    RETURNING id, chat_id, sender_id, created_at, title
)

SELECT
    m.id,
    m.chat_id,
    m.sender_id,
    m.title,
    m.created_at,
    json_build_object(
        'id', u.id,
        'username', u.username,
        'avatar_path', u.avatar_path
    ) AS sender
FROM inserted_msg AS m
INNER JOIN users AS u ON m.sender_id = u.id;
