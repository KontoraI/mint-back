CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    encrypted_key TEXT NOT NULL,
    public_key TEXT NOT NULL,
    server_salt TEXT NOT NULL,
    client_salt TEXT NOT NULL,
    avatar_path TEXT DEFAULT NULL
);

CREATE TABLE refresh_tokens (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users (id) ON DELETE CASCADE,
    devices JSONB NOT NULL
);
