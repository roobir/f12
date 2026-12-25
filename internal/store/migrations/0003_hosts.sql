-- Hosts that carry traffic for this control host, and the codes that let new ones join.
CREATE TABLE hosts (
  id         TEXT PRIMARY KEY,
  name       TEXT NOT NULL UNIQUE,
  host_group TEXT NOT NULL,
  automatic  INTEGER NOT NULL, -- joined by itself, beside the control host
  version    TEXT NOT NULL,
  engine     TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  last_seen  INTEGER NOT NULL
);
CREATE TABLE join_codes (
  name       TEXT PRIMARY KEY, -- of the future host; a new code replaces the old one
  hash       TEXT NOT NULL UNIQUE,
  host_group TEXT NOT NULL,
  automatic  INTEGER NOT NULL,
  expires_at INTEGER NOT NULL
);
