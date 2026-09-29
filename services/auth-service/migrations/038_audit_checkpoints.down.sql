-- Reverses 038. Checkpoints already copied to the WORM bucket stay there
-- (Object Lock); only the local record and baseline go.
DROP INDEX IF EXISTS idx_audit_prev_hash;
DROP INDEX IF EXISTS idx_audit_current_hash;
DROP TABLE IF EXISTS audit_chain_baseline;
DROP TABLE IF EXISTS audit_checkpoints;
