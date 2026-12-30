-- SPDX-License-Identifier: AGPL-3.0-or-later

-- An agent's visibility mode: '' or grant sees what its grants allow,
-- claimable the tasks open to a claim, assigned the tasks assigned to it.
-- Either way it also sees the tasks it holds a claim on and those it created.
ALTER TABLE actors ADD COLUMN visibility TEXT NOT NULL DEFAULT '';

-- A token's own visibility mode, kept beside its agent's: both apply.
ALTER TABLE api_tokens ADD COLUMN visibility TEXT NOT NULL DEFAULT '';

-- What wrote a member's own ceiling: '' a tenant admin by hand, which no
-- mapping changes, or the mapping that wrote it ('scim', 'sso:<provider>'),
-- which the member's current groups recompute. A ceiling written by a mapping
-- before this column existed reads as set by hand.
ALTER TABLE tenant_members ADD COLUMN ceiling_source TEXT NOT NULL DEFAULT '';
