-- One-time codes for sign-in. The shared secret itself is in the secrets table, encrypted.
ALTER TABLE users ADD COLUMN second_factor INTEGER NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN code_step INTEGER NOT NULL DEFAULT 0; -- the newest 30-second step used, as each code works once
CREATE TABLE recovery_codes (
  hash    TEXT PRIMARY KEY,
  user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE
);
CREATE INDEX recovery_codes_user ON recovery_codes (user_id);
