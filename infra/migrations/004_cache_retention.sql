-- Bounded cache retention: expired rows are purged by the gateway.
CREATE INDEX IF NOT EXISTS idx_cache_expires ON cache_entries(expires_at);
