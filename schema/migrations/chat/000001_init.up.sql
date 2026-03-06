CREATE TABLE users (
    id INT PRIMARY KEY,
    username VARCHAR(255) UNIQUE NOT NULL,
    avatar_path TEXT DEFAULT NULL
);

CREATE TABLE chats (
    id BIGSERIAL PRIMARY KEY,
    title TEXT,
    avatar_url TEXT NOT NULL
);

CREATE TABLE chat_members (
    chat_id INT REFERENCES chats (id) ON DELETE CASCADE,
    user_id INT REFERENCES users (id) ON DELETE CASCADE,
    PRIMARY KEY (chat_id, user_id)
);

CREATE TABLE messages (
    id BIGSERIAL PRIMARY KEY,
    chat_id INT REFERENCES chats (id) ON DELETE CASCADE,
    sender_id INT REFERENCES users (id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);
