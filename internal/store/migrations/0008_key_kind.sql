-- The kind of key a certificate is ordered with. Empty: ECDSA P-256, as before there was a choice.
ALTER TABLE certificates ADD COLUMN key_kind TEXT NOT NULL DEFAULT '';
