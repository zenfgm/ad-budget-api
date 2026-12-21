CREATE TABLE IF NOT EXISTS campaigns (
    id     INTEGER PRIMARY KEY AUTOINCREMENT,
    name   TEXT NOT NULL CHECK (length(trim(name)) BETWEEN 1 AND 80),
    budget INTEGER NOT NULL CHECK (budget BETWEEN 1 AND 1000000000000)
) STRICT;

CREATE TABLE IF NOT EXISTS expenses (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    campaign_id INTEGER NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
    description TEXT NOT NULL CHECK (length(trim(description)) BETWEEN 1 AND 120),
    amount      INTEGER NOT NULL CHECK (amount BETWEEN 1 AND 1000000000000)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_expenses_campaign ON expenses(campaign_id);
