-- Temporary passwords (0: the user chose the password) and the time of the last sign-in.
ALTER TABLE users ADD COLUMN temporary_until INTEGER NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN last_sign_in INTEGER NOT NULL DEFAULT 0;
