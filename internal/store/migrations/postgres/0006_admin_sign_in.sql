-- Administrators who sign in with a provider: its issuer and their subject there. Empty: with a password.
ALTER TABLE users ADD COLUMN identity TEXT NOT NULL DEFAULT '';
CREATE UNIQUE INDEX users_identity ON users (identity) WHERE identity <> '';
