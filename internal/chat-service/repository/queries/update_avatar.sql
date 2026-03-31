INSERT INTO users (id, avatar_path)
VALUES ($2, $1)
ON CONFLICT (id) DO UPDATE
    SET avatar_path = excluded.avatar_path;
