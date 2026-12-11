-- Fails if an email address has been reused following a soft delete.
DROP INDEX IF EXISTS ux_users_email_lower;
CREATE UNIQUE INDEX ux_users_email_lower ON users (LOWER(email));
