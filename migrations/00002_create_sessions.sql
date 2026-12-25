-- +goose Up
CREATE TABLE sessions
(
    token_hash bytea PRIMARY KEY,
    user_id int NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created timestamptz NOT NULL DEFAULT NOW(),
    expires timestamptz NOT NULL
);

CREATE INDEX idx_sessions_user_id ON sessions (user_id);
CREATE INDEX idx_sessions_expires ON sessions (expires);

-- +goose Down
DROP TABLE IF EXISTS sessions;
