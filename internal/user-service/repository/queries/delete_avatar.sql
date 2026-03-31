UPDATE users SET avatar_path = NULL
WHERE id = $1 RETURNING (
    SELECT avatar_path FROM users
    WHERE id = $1
);
