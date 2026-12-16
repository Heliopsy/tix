-- SPDX-License-Identifier: AGPL-3.0-or-later

-- The one-time codes the tix mobile app scans to connect. The code itself is
-- never stored, only its SHA-256, bound to the tenant, the actor the app acts
-- as and, for a sign-in pairing, the account it signs in. A token pairing
-- keeps what the token it mints will carry. Redeeming deletes the row, and
-- the delete that finds it is the only one that wins. A code lives ten
-- minutes; each write deletes the tenant's expired rows.

CREATE TABLE pairings (
  id               TEXT PRIMARY KEY,
  tenant_id        TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  code_hash        TEXT NOT NULL,
  kind             TEXT NOT NULL,
  actor_id         TEXT NOT NULL REFERENCES actors(id) ON DELETE CASCADE,
  user_id          TEXT REFERENCES users(id) ON DELETE CASCADE,
  created_by       TEXT NOT NULL,
  method           TEXT NOT NULL DEFAULT '',
  token_name       TEXT NOT NULL DEFAULT '',
  scopes           TEXT NOT NULL DEFAULT '[]',
  project_id       TEXT,
  token_expires_at TEXT,
  require_claim    INTEGER NOT NULL DEFAULT 0,
  issued_by        TEXT,
  created_at       TEXT NOT NULL,
  expires_at       TEXT NOT NULL,
  UNIQUE (tenant_id, code_hash)
);
CREATE INDEX idx_pairings_expiry ON pairings(tenant_id, expires_at);
