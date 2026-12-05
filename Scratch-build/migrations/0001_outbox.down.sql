-- Down migration for 0001, for local development and test resets
-- only. The runner never executes .down.sql files. Production
-- rollbacks are compensating migrations, never a down migration
-- against live data.
DROP TABLE IF EXISTS outbox_events;
