CREATE TABLE line_auto_link_blocks (
 user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
 subject TEXT NOT NULL,
 disconnected_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
