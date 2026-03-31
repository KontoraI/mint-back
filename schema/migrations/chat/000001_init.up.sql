CREATE TABLE users (
    id INT PRIMARY KEY,
    username VARCHAR(255) UNIQUE NOT NULL,
    avatar_path TEXT DEFAULT NULL
);

CREATE TABLE chats (
    id BIGSERIAL PRIMARY KEY,
    title TEXT
);

CREATE TABLE chat_members (
    chat_id INT,
    user_id INT,
    CONSTRAINT pk_chat_members PRIMARY KEY (chat_id, user_id),
    CONSTRAINT fk_chat_members_chat_id FOREIGN KEY (chat_id) REFERENCES chats (
        id
    ) ON DELETE CASCADE,
    CONSTRAINT fk_chat_members_user_id FOREIGN KEY (user_id) REFERENCES users (
        id
    ) ON DELETE CASCADE
);

CREATE TABLE messages (
    id BIGSERIAL PRIMARY KEY,
    chat_id INT,
    sender_id INT,
    title TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    message_type VARCHAR(20) DEFAULT 'text',
    CONSTRAINT fk_messages_chat_id FOREIGN KEY (chat_id) REFERENCES chats (
        id
    ) ON DELETE CASCADE,
    CONSTRAINT fk_messages_sender_id FOREIGN KEY (sender_id) REFERENCES users (
        id
    ) ON DELETE SET NULL
);

CREATE INDEX idx_messages_chat_id ON messages (chat_id);

CREATE TABLE message_attachments (
    id BIGSERIAL PRIMARY KEY,
    message_id BIGINT,
    file_url TEXT NOT NULL,
    file_type VARCHAR(50),
    file_name TEXT,
    file_size INT,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    CONSTRAINT fk_message_attachments_message_id FOREIGN KEY (
        message_id
    ) REFERENCES messages (id) ON DELETE CASCADE
);

CREATE INDEX idx_message_attachments_message_id
ON message_attachments (message_id);
