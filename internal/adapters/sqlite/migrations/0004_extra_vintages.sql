-- The choice has three values now: 0 one vintage a year, 1 one more when the
-- treasury allows it, 2 as many as it allows.
ALTER TABLE scenarios RENAME COLUMN second TO extra;
