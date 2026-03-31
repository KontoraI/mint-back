INSERT INTO users (
    username, password_hash, client_salt, server_salt, encrypted_key, public_key
) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id;
