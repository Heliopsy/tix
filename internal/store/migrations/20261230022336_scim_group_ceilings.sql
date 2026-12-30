-- SPDX-License-Identifier: AGPL-3.0-or-later

-- A SCIM group mapping can give the group's members a task access level
-- ceiling as well as a role, written as their member ceiling. -1 is none.
ALTER TABLE scim_group_roles ADD COLUMN ceiling INTEGER NOT NULL DEFAULT -1;
