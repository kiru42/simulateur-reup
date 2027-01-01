-- What the holding receives each year, in euros. Scenarios kept before it
-- existed had none.
ALTER TABLE scenarios ADD COLUMN dividends INTEGER NOT NULL DEFAULT 0;
