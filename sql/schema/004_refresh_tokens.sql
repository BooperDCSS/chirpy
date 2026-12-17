-- +goose Up
CREATE TABLE refresh_tokens (
    token TEXT PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    user_ID UUID NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    revoked_at TIMESTAMP,
    CONSTRAINT fk_userID
        FOREIGN KEY (user_ID)
        REFERENCES users (id)
        ON DELETE CASCADE
);

-- +goose Down
DROP TABLE refresh_tokens;
