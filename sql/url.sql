CREATE TABLE urls (
    id SERIAL PRIMARY KEY,
    original_url TEXT NOT NULL,
    short_code VARCHAR(16) NOT NULL,
    created_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ
)