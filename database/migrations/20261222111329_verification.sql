-- +goose Up
CREATE TABLE verification (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    link_id TEXT NOT NULL UNIQUE,
    token TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    clicked BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE INDEX idx_verification_user_id ON verification(user_id);

-- +goose Down
DROP TABLE IF EXISTS verification;
