CREATE TABLE urls (
    id BIGSERIAL PRIMARY KEY,

    short_code VARCHAR(10) NOT NULL UNIQUE,
    original_url TEXT NOT NULL,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Index for fast lookup by short_code
CREATE INDEX idx_urls_short_code ON urls (short_code);
