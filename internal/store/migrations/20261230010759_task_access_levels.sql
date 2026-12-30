-- SPDX-License-Identifier: AGPL-3.0-or-later

-- Task access levels. A level is stored as its rank: 0 public, 1 internal,
-- 2 confidential, 3 restricted. Every existing task is public, the lowest,
-- so turning the feature on hides nothing. A ceiling of -1 is unset.
ALTER TABLE tasks ADD COLUMN access_level INTEGER NOT NULL DEFAULT 0;

-- The level a project gives a new task while the feature is on: internal.
ALTER TABLE projects ADD COLUMN default_level INTEGER NOT NULL DEFAULT 1;

-- A grant's ceiling replaces its subject's in the project; -1 keeps theirs.
ALTER TABLE project_grants ADD COLUMN ceiling INTEGER NOT NULL DEFAULT -1;

-- A member's own ceiling, in place of the role's default; -1 is the role's.
ALTER TABLE tenant_members ADD COLUMN ceiling INTEGER NOT NULL DEFAULT -1;

-- A token's own cap, below whatever its actor reaches; -1 is no cap.
ALTER TABLE api_tokens ADD COLUMN ceiling INTEGER NOT NULL DEFAULT -1;

-- A tenant's default ceiling for a role. Without a row viewer reaches
-- internal and member confidential; admin reaches every level.
CREATE TABLE tenant_role_ceilings (
  tenant_id  TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  role       TEXT NOT NULL,
  ceiling    INTEGER NOT NULL,
  updated_by TEXT NOT NULL DEFAULT '',
  updated_at TEXT NOT NULL,
  PRIMARY KEY (tenant_id, role)
);

-- Audit entries and events keep the level of their task, so readers filter
-- on them without the task, and an entry whose task was purged keeps the
-- level it last had. Events gain the task they are about, which a level
-- change rewrites them by.
ALTER TABLE audit_entries ADD COLUMN access_level INTEGER NOT NULL DEFAULT 0;
ALTER TABLE events ADD COLUMN access_level INTEGER NOT NULL DEFAULT 0;
ALTER TABLE events ADD COLUMN task_id TEXT NOT NULL DEFAULT '';

UPDATE events SET task_id = subject_id WHERE subject_type = 'task';

UPDATE events SET task_id = COALESCE((
  SELECT c.task_id FROM comments c
  WHERE c.tenant_id = events.tenant_id AND c.id = events.subject_id
), '')
WHERE subject_type = 'comment';

UPDATE events SET task_id = COALESCE((
  SELECT a.task_id FROM artifacts a
  WHERE a.tenant_id = events.tenant_id AND a.id = events.subject_id
), '')
WHERE subject_type = 'artifact';

CREATE INDEX idx_events_task ON events(tenant_id, task_id);

-- Who registered a webhook endpoint, whose sight decides the task events it
-- is sent. Older endpoints keep '' and are sent every event, as before.
ALTER TABLE webhook_endpoints ADD COLUMN created_by TEXT NOT NULL DEFAULT '';
