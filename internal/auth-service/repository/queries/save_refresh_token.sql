INSERT INTO refresh_tokens (user_id, devices)
VALUES ($1, $2)
ON CONFLICT (user_id)
DO UPDATE SET devices = refresh_tokens.devices || excluded.devices;
