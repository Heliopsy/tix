-- SPDX-License-Identifier: AGPL-3.0-or-later

-- An actor can carry an uploaded picture, a person's or an agent's.
--
-- avatar_image is the picture's digest, empty for none, which is all the
-- directory, the user listing and WhoAmI need to build an address for it. The
-- bytes live in actor_avatars, a tenant-scoped table, so a listing never reads
-- them, and they go with the actor and with the tenant. The service stores
-- only the 128x128 PNG it re-encoded, never the upload itself.

ALTER TABLE actors ADD COLUMN avatar_image TEXT NOT NULL DEFAULT '';

CREATE TABLE actor_avatars (
  actor_id     TEXT PRIMARY KEY REFERENCES actors(id) ON DELETE CASCADE,
  tenant_id    TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  content_type TEXT NOT NULL,
  digest       TEXT NOT NULL,
  data         BLOB NOT NULL,
  updated_at   TEXT NOT NULL
);
CREATE INDEX idx_actor_avatars_tenant ON actor_avatars(tenant_id);
