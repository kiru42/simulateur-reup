-- The last year the holding receives dividends; 0 when they don't stop.
ALTER TABLE scenarios ADD COLUMN dividends_end INTEGER NOT NULL DEFAULT 0;
