SELECT
    encrypted_key,
    public_key
FROM users
WHERE username = $1 AND password_hash = $2;
