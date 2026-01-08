-- 20260106143823 - create_urls migration
CREATE TABLE urls(
    id UUID PRIMARY KEY,
    original TEXT, 
    short TEXT, 
    expire_at TIMESTAMP,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
)