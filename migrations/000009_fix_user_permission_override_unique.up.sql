-- A UNIQUE constraint per column means a single user can have only one override, and a
-- single permission can be used by only one user. The correct approach: unique per pair.
ALTER TABLE user_permission_overrides
    DROP CONSTRAINT IF EXISTS user_permission_overrides_user_id_key,
    DROP CONSTRAINT IF EXISTS user_permission_overrides_permission_id_key;
