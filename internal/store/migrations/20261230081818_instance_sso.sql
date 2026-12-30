-- SPDX-License-Identifier: AGPL-3.0-or-later

-- Sign-in providers the instance operator (a global admin) defines once and
-- tenants opt into. The table belongs to the installation, like users: it
-- holds the protocol settings and the sealed client secret and nothing about
-- any tenant. A tenant that opts in gets an ordinary sso_providers row naming
-- the instance provider in instance_provider_id; that row holds the tenant's
-- own switches and group mapping, and the store fills the rest from here.
CREATE TABLE instance_sso_providers (
  id              TEXT PRIMARY KEY,
  key             TEXT NOT NULL UNIQUE,
  kind            TEXT NOT NULL,
  display_name    TEXT NOT NULL,
  enabled         INTEGER NOT NULL DEFAULT 1,
  allowed_domains TEXT NOT NULL DEFAULT '[]',
  config          TEXT NOT NULL DEFAULT '{}',
  secret_sealed   TEXT NOT NULL DEFAULT '',
  secret_nonce    TEXT NOT NULL DEFAULT '',
  secret_hint     TEXT NOT NULL DEFAULT '',
  created_at      TEXT NOT NULL,
  updated_at      TEXT NOT NULL
);

-- '' for the tenant's own provider, else the instance provider it opted in to.
ALTER TABLE sso_providers ADD COLUMN instance_provider_id TEXT NOT NULL DEFAULT '';

-- What set a member's role: '' by hand (an admin, SCIM, an invitation), or
-- 'sso:<provider row>' for a provider's group mapping, with role_base the
-- role the member held before a mapping first took it over. Opting out of a
-- provider puts role_base back. Every hand change clears both.
ALTER TABLE tenant_members ADD COLUMN role_source TEXT NOT NULL DEFAULT '';
ALTER TABLE tenant_members ADD COLUMN role_base TEXT NOT NULL DEFAULT '';

-- What wrote a grant: '' by hand, or 'sso:<provider row>' for a provider's
-- project mapping at sign-in. A mapping never overwrites a hand-set grant.
ALTER TABLE project_grants ADD COLUMN source TEXT NOT NULL DEFAULT '';
