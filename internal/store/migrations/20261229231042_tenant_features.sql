-- SPDX-License-Identifier: AGPL-3.0-or-later

-- A tenant's own choice for a feature flag the code declares. A flag with no
-- row here follows the instance default, so existing tenants are unchanged.
-- A row whose name the code no longer declares is ignored.
CREATE TABLE tenant_features (
  tenant_id  TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  name       TEXT NOT NULL,
  enabled    INTEGER NOT NULL DEFAULT 0,
  updated_by TEXT NOT NULL DEFAULT '',
  updated_at TEXT NOT NULL,
  PRIMARY KEY (tenant_id, name)
);
