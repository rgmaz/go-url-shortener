-- name: CreateUser :one
INSERT INTO users (
    email,
    password
) VALUES (
    $1,
    $2
)
RETURNING id, email, created_at, updated_at, verified, verified_at;

-- name: GetUserByEmail :one
SELECT id, email, password, created_at, updated_at, verified, verified_at
FROM users
WHERE email = $1;

-- name: UpdateUserVerificationStatus :one
UPDATE users
SET
    verified = $2,
    verified_at = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING id, email, created_at, updated_at, verified, verified_at;

-- name: CreateNewVerificationCode :one
INSERT INTO verification (
    user_id,
    link_id,
    token,
    expires_at
) VALUES (
    $1,
    $2,
    $3,
    $4
)
RETURNING id, user_id, link_id, token, expires_at, clicked;

-- name: GetVerificationCodeByUserID :one
SELECT id, user_id, link_id, token, expires_at, clicked
FROM verification
WHERE user_id = $1
ORDER BY expires_at DESC
LIMIT 1;

-- name: UpdateVerificationLinkStatus :one
UPDATE verification
SET clicked = $2
WHERE id = $1
RETURNING id, user_id, link_id, token, expires_at, clicked;

-- name: GetShortURLsByUserId :many
SELECT id, user_id, long_url, short_id, created_at, name, click_count, is_active
FROM shortened_urls
WHERE user_id = $1
ORDER BY created_at DESC, id DESC
LIMIT 30
OFFSET $2;

-- name: GetShortURLsByID :one
SELECT id, user_id, long_url, short_id, created_at, name, click_count, is_active
FROM shortened_urls
WHERE id = $1;

-- name: GetShortURLByShortID :one
SELECT id, user_id, long_url, short_id, created_at, name, click_count, is_active
FROM shortened_urls
WHERE short_id = $1;
