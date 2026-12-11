-- A user's email that has been soft-deleted can be used again.
DROP INDEX IF EXISTS ux_users_email_lower;
CREATE UNIQUE INDEX ux_users_email_lower ON users (LOWER(email)) WHERE deleted_at IS NULL;
