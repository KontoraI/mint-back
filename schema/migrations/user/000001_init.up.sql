CREATE TABLE users (
    id INT PRIMARY KEY,
    username VARCHAR(255) UNIQUE NOT NULL,
    avatar_path TEXT DEFAULT NULL
);

CREATE TABLE friend_requests (
    id SERIAL PRIMARY KEY,
    user1_id INT,
    user2_id INT,
    to_id INT,
    status TEXT NOT NULL CHECK (status IN ('pending', 'accepted')),
    UNIQUE (user1_id, user2_id),
    CONSTRAINT fk_friend_requests_user1_id FOREIGN KEY (
        user1_id
    ) REFERENCES users (id) ON DELETE SET NULL,
    CONSTRAINT fk_friend_requests_user2_id FOREIGN KEY (
        user2_id
    ) REFERENCES users (id) ON DELETE SET NULL,
    CONSTRAINT fk_friend_requests_to_id FOREIGN KEY (
        to_id
    ) REFERENCES users (id) ON DELETE SET NULL,
    CONSTRAINT check_not_self_request CHECK (user1_id <> user2_id)
);


CREATE INDEX idx_friend_requests_u1_status ON friend_requests (
    user1_id, status
);
CREATE INDEX idx_friend_requests_u2_status ON friend_requests (
    user2_id, status
);
CREATE INDEX idx_fr_to_pending ON friend_requests (to_id) WHERE status
= 'pending';
