-- Drops the durable cutoff record. Loses only cutoffs younger than the
-- access-token lifetime; the previous image never reads the table.
DROP TABLE IF EXISTS access_token_cutoffs;
