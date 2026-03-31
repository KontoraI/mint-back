SELECT
    client_salt,
    server_salt
FROM users
WHERE username = $1;
