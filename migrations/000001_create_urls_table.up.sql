CREATE TABLE IF NOT EXISTS shortlinks (
    id           TEXT PRIMARY KEY NOT NULL,
    short_code   VARCHAR(10) UNIQUE NOT NULL,
    original_url TEXT NOT NULL,
    created_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
    expires_at   DATETIME,
    clicks       INTEGER DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_short_code   ON shortlinks(short_code);
CREATE INDEX IF NOT EXISTS idx_original_url ON shortlinks(original_url);
