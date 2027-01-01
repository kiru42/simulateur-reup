-- What the holding pays its owner each year, in euros, and from which year;
-- payout_start is 0 for the earliest year its treasury can keep it up.
ALTER TABLE scenarios ADD COLUMN payout INTEGER NOT NULL DEFAULT 0;
ALTER TABLE scenarios ADD COLUMN payout_start INTEGER NOT NULL DEFAULT 0;
