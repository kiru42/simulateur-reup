-- Percent of the holding, cash and shares, to keep in cash.
ALTER TABLE scenarios ADD COLUMN reserve INTEGER NOT NULL DEFAULT 0;
