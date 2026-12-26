-- A disabled provider may be re-enabled. Never infer retirement from enabled alone.
ALTER TABLE payment_provider_instances
    ADD COLUMN IF NOT EXISTS retired_at TIMESTAMPTZ
    CONSTRAINT payment_provider_retired_disabled CHECK (retired_at IS NULL OR NOT enabled);
