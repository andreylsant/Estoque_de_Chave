CREATE TABLE IF NOT EXISTS password_resets (
    id VARCHAR(32) PRIMARY KEY,
    user_id VARCHAR(32) NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash VARCHAR(64) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_password_resets_token_hash
    ON password_resets (token_hash);
CREATE INDEX IF NOT EXISTS idx_password_resets_user_id
    ON password_resets (user_id);
