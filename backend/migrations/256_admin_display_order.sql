-- Unsorted/new rows use descending ID. Reordering swaps existing positions only.
ALTER TABLE users ADD COLUMN IF NOT EXISTS display_order BIGINT;
CREATE INDEX IF NOT EXISTS idx_users_display_order ON users ((COALESCE(display_order, -id)), id);
ALTER TABLE channels ADD COLUMN IF NOT EXISTS display_order BIGINT;
CREATE INDEX IF NOT EXISTS idx_channels_display_order ON channels ((COALESCE(display_order, -id)), id);
ALTER TABLE proxies ADD COLUMN IF NOT EXISTS display_order BIGINT;
CREATE INDEX IF NOT EXISTS idx_proxies_display_order ON proxies ((COALESCE(display_order, -id)), id);
