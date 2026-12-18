-- SPDX-License-Identifier: AGPL-3.0-or-later

-- The task an audit entry is about: the task itself, or the task a comment or
-- an artifact hangs off. It is what "everything about INFRA-5" selects, and
-- it is a column because a comment's entry names the comment, not the task,
-- and the task is otherwise only inside the snapshot. Entries written before
-- are given it from their subject or their snapshot. A comment or artifact
-- whose snapshot names no task keeps NULL and is found by nothing.
ALTER TABLE audit_entries ADD COLUMN task_id TEXT;

UPDATE audit_entries SET task_id = subject_id WHERE subject_type = 'task';

UPDATE audit_entries SET task_id = COALESCE(after_state ->> 'task_id', before_state ->> 'task_id')
WHERE subject_type IN ('comment', 'artifact');

CREATE INDEX idx_audit_task ON audit_entries(tenant_id, task_id, seq);

-- The facets listing reads the token names the log holds.
CREATE INDEX idx_audit_token ON audit_entries(tenant_id, via_token);
