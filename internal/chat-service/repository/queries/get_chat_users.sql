SELECT
    u.id,
    u.username,
    u.avatar_path
FROM users AS u
INNER JOIN chat_members AS cm ON u.id = cm.user_id
WHERE cm.chat_id = $1;
