-- SPDX-License-Identifier: AGPL-3.0-or-later

-- Per-project permissions. A restricted project is seen only by tenant admins
-- and the subjects of its grants. A grant gives one actor, or every member of
-- one group, a project role that replaces what their tenant role gives them
-- in that project, upwards or downwards. A project nobody restricted or
-- granted anything on is decided by the tenant role alone, as before, so
-- existing tenants are unchanged.
ALTER TABLE projects ADD COLUMN restricted INTEGER NOT NULL DEFAULT 0;

-- subject_key is the actor's identifier for an actor grant and the lowercased
-- group name for a group grant, so a subject holds one grant per project.
CREATE TABLE project_grants (
  tenant_id    TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  project_id   TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  subject_kind TEXT NOT NULL,
  subject_key  TEXT NOT NULL,
  actor_id     TEXT REFERENCES actors(id) ON DELETE CASCADE,
  group_name   TEXT NOT NULL DEFAULT '',
  role         TEXT NOT NULL,
  created_by   TEXT NOT NULL DEFAULT '',
  updated_at   TEXT NOT NULL,
  PRIMARY KEY (tenant_id, project_id, subject_kind, subject_key)
);
CREATE INDEX idx_project_grants_subject ON project_grants(tenant_id, subject_kind, subject_key);

-- The groups a single sign-on provider named for a person at their last
-- sign-in through it, so a grant to a group reaches people the provider puts
-- in that group as well as SCIM members of it.
CREATE TABLE actor_sso_groups (
  tenant_id   TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  actor_id    TEXT NOT NULL REFERENCES actors(id) ON DELETE CASCADE,
  provider_id TEXT NOT NULL REFERENCES sso_providers(id) ON DELETE CASCADE,
  name_key    TEXT NOT NULL,
  PRIMARY KEY (tenant_id, actor_id, provider_id, name_key)
);
CREATE INDEX idx_actor_sso_groups_name ON actor_sso_groups(tenant_id, name_key);

-- An audit entry records the project of the record it changed, so a reader
-- kept from a project is kept from its history as well. Entries written
-- before are given the project of their task, comment, artifact, field or
-- template. One whose record was purged since is marked '?', and only a reader
-- who sees every project reads it.
ALTER TABLE audit_entries ADD COLUMN project_id TEXT NOT NULL DEFAULT '';

UPDATE audit_entries SET project_id = subject_id WHERE subject_type = 'project';

UPDATE audit_entries SET project_id = COALESCE((
  SELECT t.project_id FROM tasks t
  WHERE t.tenant_id = audit_entries.tenant_id AND t.id = audit_entries.subject_id
), '?')
WHERE subject_type = 'task';

UPDATE audit_entries SET project_id = COALESCE((
  SELECT t.project_id FROM comments c
  JOIN tasks t ON t.tenant_id = c.tenant_id AND t.id = c.task_id
  WHERE c.tenant_id = audit_entries.tenant_id AND c.id = audit_entries.subject_id
), '?')
WHERE subject_type = 'comment';

UPDATE audit_entries SET project_id = COALESCE((
  SELECT t.project_id FROM artifacts a
  JOIN tasks t ON t.tenant_id = a.tenant_id AND t.id = a.task_id
  WHERE a.tenant_id = audit_entries.tenant_id AND a.id = audit_entries.subject_id
), '?')
WHERE subject_type = 'artifact';

UPDATE audit_entries SET project_id = COALESCE((
  SELECT d.project_id FROM field_defs d
  WHERE d.tenant_id = audit_entries.tenant_id AND d.id = audit_entries.subject_id
), '')
WHERE subject_type IN ('field', 'field_def');

UPDATE audit_entries SET project_id = COALESCE((
  SELECT p.project_id FROM task_templates p
  WHERE p.tenant_id = audit_entries.tenant_id AND p.id = audit_entries.subject_id
), '')
WHERE subject_type = 'template';

CREATE INDEX idx_audit_entries_project ON audit_entries(tenant_id, project_id);
