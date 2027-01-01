-- Times are Unix seconds.
CREATE TABLE users (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    name            TEXT    NOT NULL,
    email           TEXT    NOT NULL UNIQUE,
    password        TEXT    NOT NULL,
    session_version INTEGER NOT NULL DEFAULT 1,
    created_at      INTEGER NOT NULL,
    updated_at      INTEGER NOT NULL
) STRICT;

-- commitment is in euros, multiple in hundredths (170 is 1.70x), horizon and
-- delay in years.
CREATE TABLE scenarios (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name       TEXT    NOT NULL,
    commitment INTEGER NOT NULL,
    vintages   INTEGER NOT NULL,
    horizon    INTEGER NOT NULL,
    multiple   INTEGER NOT NULL,
    delay      INTEGER NOT NULL,
    created_at INTEGER NOT NULL
) STRICT;

CREATE INDEX scenarios_user_created ON scenarios (user_id, created_at);
