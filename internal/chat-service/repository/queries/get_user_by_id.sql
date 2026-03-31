SELECT
    id,
    username,
    avatar_path
FROM users
WHERE id = $1;
