-- What went wrong and for how long. One row from the start to the end of a problem.
CREATE TABLE incidents (
  id         INTEGER PRIMARY KEY,
  code       TEXT NOT NULL,             -- such as SITE_DOWN; see package watch
  severity   TEXT NOT NULL,
  kind       TEXT NOT NULL,             -- of the object: sites, hosts, ...
  object     TEXT NOT NULL,             -- its ID
  name       TEXT NOT NULL,
  message    TEXT NOT NULL,
  started_at INTEGER NOT NULL,
  ended_at   INTEGER NOT NULL DEFAULT 0 -- 0: goes on
);
CREATE INDEX incidents_open ON incidents (ended_at);
