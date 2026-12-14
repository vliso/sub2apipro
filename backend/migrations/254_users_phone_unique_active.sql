-- 254_users_phone_unique_active.sql
-- 为用户表增加可空唯一手机号列，支撑极验一键认证（OneLogin H5）本机号码登录与绑定。
-- 兼容策略：
--   1. 默认空字符串，完全不影响现有仅含邮箱/用户名的存量用户；
--   2. 软删除用户（deleted_at IS NOT NULL）自动释放手机号唯一性约束。

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS phone VARCHAR(32) NOT NULL DEFAULT '';

CREATE UNIQUE INDEX IF NOT EXISTS users_phone_unique_active
    ON users (phone)
    WHERE deleted_at IS NULL AND phone <> '';
