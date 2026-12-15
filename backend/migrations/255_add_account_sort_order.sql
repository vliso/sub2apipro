-- Add independent display sort_order column to accounts table so UI drag-and-drop
-- ordering is completely decoupled from immutable primary key `id`.
ALTER TABLE accounts ADD COLUMN IF NOT EXISTS sort_order INT NOT NULL DEFAULT 0;

-- Initialize existing rows with sequential sort_order matching previous default name order.
WITH ranked AS (
    SELECT id, ROW_NUMBER() OVER (ORDER BY name ASC, id ASC) AS rn
    FROM accounts
    WHERE sort_order = 0
)
UPDATE accounts AS a
SET sort_order = ranked.rn
FROM ranked
WHERE a.id = ranked.id;

-- Index for efficient default list ordering.
CREATE INDEX IF NOT EXISTS idx_accounts_sort_order ON accounts(sort_order);
