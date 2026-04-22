CREATE TABLE IF NOT EXISTS queries (
    id            BIGSERIAL PRIMARY KEY,
    user_id       BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    image_url     VARCHAR(512) NOT NULL,
    result        JSONB NOT NULL DEFAULT '{}',
    similar_items JSONB NOT NULL DEFAULT '[]',
    status        VARCHAR(20) NOT NULL DEFAULT 'pending',
    processing_ms INT,
    created_at    TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_queries_user ON queries(user_id, created_at DESC);
