-- When each triaged group last received a trace, so its state and note outlive
-- the traces themselves and expire only after a quiet retention period. Starts
-- at the time of the change, which also keeps later updates the same size.
ALTER TABLE group_states ADD COLUMN active_ns INTEGER NOT NULL DEFAULT 0;
ALTER TABLE group_notes ADD COLUMN active_ns INTEGER NOT NULL DEFAULT 0;
UPDATE group_states SET active_ns = changed_ns;
UPDATE group_notes SET active_ns = changed_ns;
