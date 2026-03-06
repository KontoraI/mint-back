CREATE TABLE users (
    id INT PRIMARY KEY,
    username VARCHAR(255) UNIQUE NOT NULL,
    avatar_path TEXT DEFAULT NULL
);

CREATE TABLE friend_requests (
    id SERIAL PRIMARY KEY,
    user1_id INT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    user2_id INT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    to_id INT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    status TEXT NOT NULL CHECK (status IN ('pending', 'accepted')),
    UNIQUE (user1_id, user2_id)
);
