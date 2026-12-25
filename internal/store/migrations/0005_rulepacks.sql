-- Firewall rules. Hosts fetch them from here, so every backup is complete.
CREATE TABLE rulepacks (
  version TEXT PRIMARY KEY,
  digest  TEXT NOT NULL,    -- of the rules, see package rulepack
  source  TEXT NOT NULL,    -- image, feed or file
  used_at INTEGER NOT NULL, -- when it was added or last in use
  archive BLOB NOT NULL
);
CREATE TABLE rule_state (
  one        INTEGER PRIMARY KEY CHECK (one = 1),
  active     TEXT NOT NULL REFERENCES rulepacks(version),
  staged     TEXT REFERENCES rulepacks(version), -- on trial: reports, never blocks
  enforce_at INTEGER NOT NULL DEFAULT 0,         -- end of the trial
  accepted   TEXT NOT NULL DEFAULT '[]'          -- rules with exceptions that an administrator knows are gone
);
