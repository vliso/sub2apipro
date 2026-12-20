-- Migration 257: Site model & pricing change tracking (站内变动 / 调价通知)
-- Stores normalized USD catalog snapshot baseline and append-only model added/removed/price_changed records.

CREATE TABLE IF NOT EXISTS model_catalog_snapshots (
    id            SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    fingerprint   VARCHAR(64) NOT NULL,
    snapshot_json JSONB NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS site_model_changes (
    id             BIGSERIAL PRIMARY KEY,
    batch_id       VARCHAR(64) NOT NULL,
    occurred_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    group_id       BIGINT NOT NULL,
    group_name     VARCHAR(255) NOT NULL,
    group_platform VARCHAR(64) NOT NULL DEFAULT '',
    is_exclusive   BOOLEAN NOT NULL DEFAULT FALSE,
    model_name     VARCHAR(255) NOT NULL,
    change_type    VARCHAR(32) NOT NULL,
    direction      VARCHAR(16) NOT NULL DEFAULT 'none',
    billing_mode   VARCHAR(32) NOT NULL DEFAULT 'token',
    old_pricing    JSONB,
    new_pricing    JSONB
);

CREATE INDEX IF NOT EXISTS idx_site_model_changes_occurred
    ON site_model_changes (occurred_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_site_model_changes_type_occurred
    ON site_model_changes (change_type, occurred_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_site_model_changes_group_occurred
    ON site_model_changes (group_id, occurred_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_site_model_changes_order_group
    ON site_model_changes (occurred_at DESC, group_id ASC, id DESC);
