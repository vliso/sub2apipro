-- 253_users_username_unique_active.sql
-- 为活跃用户的非空 username 建立大小写无关的部分唯一索引，支撑“用户名或邮箱”混合登录。
-- 兼容策略：
--   1. 空字符串（username = ''）的历史存量用户不受唯一索引约束；
--   2. 软删除用户（deleted_at IS NOT NULL）自动释放用户名；
--   3. 迁移前幂等清洗可能存在的首尾空白、含 '@' 字符及历史大小写重名记录。

LOCK TABLE users IN SHARE ROW EXCLUSIVE MODE;

-- 1. 清理活跃用户非空 username 的首尾空白
UPDATE users
SET username = BTRIM(username)
WHERE deleted_at IS NULL
  AND username <> ''
  AND username <> BTRIM(username);

-- 2. 将历史存量 username 中的 '@' 替换为 '_'，确保与邮箱登录命名空间严格隔离
UPDATE users
SET username = REPLACE(username, '@', '_')
WHERE deleted_at IS NULL
  AND username <> ''
  AND POSITION('@' IN username) > 0;

-- 3. 保留每组最小 id；候选名也必须避开所有原名和本轮已分配的名称。
-- 临时索引让查重保持 O(log n)，避免每个候选名都全表扫描。
DO $$
DECLARE
    duplicate RECORD;
    candidate TEXT;
    suffix TEXT;
    attempt BIGINT;
BEGIN
    CREATE TEMP TABLE reserved_migration_usernames (name TEXT PRIMARY KEY) ON COMMIT DROP;
    INSERT INTO reserved_migration_usernames
        SELECT DISTINCT LOWER(username) FROM users
        WHERE deleted_at IS NULL AND username <> '';

    FOR duplicate IN
        SELECT id, username FROM (
            SELECT id, username,
                ROW_NUMBER() OVER (PARTITION BY LOWER(username) ORDER BY id) AS rn
            FROM users WHERE deleted_at IS NULL AND username <> ''
        ) ranked WHERE rn > 1 ORDER BY id
    LOOP
        attempt := 0;
        LOOP
            suffix := '_' || duplicate.id::text || CASE WHEN attempt = 0 THEN '' ELSE '_' || attempt::text END;
            candidate := LEFT(duplicate.username, 100 - LENGTH(suffix)) || suffix;
            INSERT INTO reserved_migration_usernames VALUES (LOWER(candidate)) ON CONFLICT DO NOTHING;
            EXIT WHEN FOUND;
            attempt := attempt + 1;
        END LOOP;
        UPDATE users SET username = candidate WHERE id = duplicate.id;
    END LOOP;
END $$;

-- 4. 建立活跃非空用户名的大小写无关部分唯一索引
CREATE UNIQUE INDEX IF NOT EXISTS users_username_lower_unique_active
    ON users (LOWER(username))
    WHERE deleted_at IS NULL AND username <> '';
