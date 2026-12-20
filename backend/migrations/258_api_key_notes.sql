-- Migration 258: Optional per-key notes for API key management
ALTER TABLE api_keys
    ADD COLUMN IF NOT EXISTS notes TEXT NOT NULL DEFAULT '';
