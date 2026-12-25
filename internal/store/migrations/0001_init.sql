-- Initial F12 schema. Portable to PostgreSQL apart from BLOB (BYTEA there).
CREATE TABLE objects (
  kind TEXT NOT NULL, id TEXT NOT NULL, name TEXT NOT NULL, version INTEGER NOT NULL,
  body TEXT NOT NULL, updated_at INTEGER NOT NULL,
  PRIMARY KEY (kind, id), UNIQUE (kind, name)
);
CREATE TABLE snapshots (
  seq INTEGER PRIMARY KEY, sha256 TEXT NOT NULL, config TEXT NOT NULL,
  author TEXT NOT NULL, comment TEXT NOT NULL, created_at INTEGER NOT NULL
);
CREATE TABLE certificates (
  id TEXT PRIMARY KEY, names TEXT NOT NULL, source TEXT NOT NULL, status TEXT NOT NULL,
  not_after INTEGER NOT NULL DEFAULT 0, last_error TEXT NOT NULL DEFAULT '',
  failures INTEGER NOT NULL DEFAULT 0, retry_at INTEGER NOT NULL DEFAULT 0, chain TEXT NOT NULL DEFAULT '', created_at INTEGER NOT NULL
);
CREATE TABLE secrets (name TEXT PRIMARY KEY, sealed BLOB NOT NULL, updated_at INTEGER NOT NULL);
CREATE TABLE users (
  id TEXT PRIMARY KEY, name TEXT NOT NULL UNIQUE, password TEXT NOT NULL, role TEXT NOT NULL,
  view TEXT NOT NULL DEFAULT 'quick', created_at INTEGER NOT NULL
);
CREATE TABLE sessions (
  token_hash TEXT PRIMARY KEY, user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  expires_at INTEGER NOT NULL
);
CREATE TABLE audit (
  id INTEGER PRIMARY KEY, at INTEGER NOT NULL, actor TEXT NOT NULL, client TEXT NOT NULL,
  action TEXT NOT NULL, target TEXT NOT NULL
);
