-- +goose Up
CREATE TABLE shortened_urls (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    long_url TEXT NOT NULL,
    short_id TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    name TEXT,
    click_count BIGINT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE INDEX idx_shortened_urls_user_id ON shortened_urls(user_id);

-- +goose Down
DROP TABLE IF EXISTS shortened_urls;
