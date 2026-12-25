-- +goose Up
CREATE TABLE sessions (
    token_hash BYTEA PRIMARY KEY,
    user_id BIGINT NOT NULL
        REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,

    CONSTRAINT sessions_token_hash_length_check
        CHECK (octet_length(token_hash) = 32),

    CONSTRAINT sessions_expiration_check
        CHECK (expires_at > created_at)
);

CREATE INDEX idx_sessions_user_id
    ON sessions (user_id);

CREATE INDEX idx_sessions_expires_at
    ON sessions (expires_at);

-- +goose Down
DROP TABLE sessions;