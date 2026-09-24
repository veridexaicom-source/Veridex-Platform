-- V014 (Phase 3b, EG-15 dependency): make hash-chained audit writes actually
-- land. Two defects found while wiring gate-signing audit (2026-07-10):
--   1. audit_store.go wrote to "audit_log" (singular) while V003 created
--      "audit_logs" — the INSERT could never succeed against a
--      migration-built schema, and AuditService's buffered flush loop
--      discarded the error silently. Fixed in Go (store now targets
--      audit_logs); this migration handles defect 2.
--   2. V003 only created partitions for 2026-05 and 2026-06 — even with the
--      correct table name, any insert from 2026-07 onward has no partition
--      and fails.
-- Fix: monthly partitions through end of 2027 plus a DEFAULT partition so an
-- audit write can never again be dropped for lack of a partition (rows
-- landing in the default can be re-homed during scheduled maintenance).
CREATE TABLE IF NOT EXISTS audit_logs_2026_07 PARTITION OF audit_logs
    FOR VALUES FROM ('2026-07-01') TO ('2026-08-01');
CREATE TABLE IF NOT EXISTS audit_logs_2026_08 PARTITION OF audit_logs
    FOR VALUES FROM ('2026-08-01') TO ('2026-09-01');
CREATE TABLE IF NOT EXISTS audit_logs_2026_09 PARTITION OF audit_logs
    FOR VALUES FROM ('2026-09-01') TO ('2026-10-01');
CREATE TABLE IF NOT EXISTS audit_logs_2026_10 PARTITION OF audit_logs
    FOR VALUES FROM ('2026-10-01') TO ('2026-11-01');
CREATE TABLE IF NOT EXISTS audit_logs_2026_11 PARTITION OF audit_logs
    FOR VALUES FROM ('2026-11-01') TO ('2026-12-01');
CREATE TABLE IF NOT EXISTS audit_logs_2026_12 PARTITION OF audit_logs
    FOR VALUES FROM ('2026-12-01') TO ('2027-01-01');
CREATE TABLE IF NOT EXISTS audit_logs_2027_h1 PARTITION OF audit_logs
    FOR VALUES FROM ('2027-01-01') TO ('2027-07-01');
CREATE TABLE IF NOT EXISTS audit_logs_2027_h2 PARTITION OF audit_logs
    FOR VALUES FROM ('2027-07-01') TO ('2028-01-01');
CREATE TABLE IF NOT EXISTS audit_logs_default PARTITION OF audit_logs DEFAULT;
