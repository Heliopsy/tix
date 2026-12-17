-- SPDX-License-Identifier: AGPL-3.0-or-later

-- One live token name per actor, rather than per tenant.
--
-- Names were unique across the tenant so an operator choosing which token to
-- revoke could tell them apart. Once anybody may mint their own tokens, that
-- made every name a probe ("is there a token called deploy?") and a squat (a
-- viewer taking "ci" before the admin wanted it). The listing that reaches
-- other people's tokens now names the owner beside each, which is what tells
-- two tokens called ci apart.
--
-- Every row the old index allowed is allowed by this one, so nothing is
-- renamed. Rewinding restores the old index, which succeeds only while no two
-- actors share a live name; a database that has used the new freedom has to
-- rename one of each pair first.
--
-- rewind: DROP INDEX idx_tokens_actor_name_live
-- rewind: CREATE UNIQUE INDEX idx_tokens_name_live ON api_tokens(tenant_id, name) WHERE revoked_at IS NULL
DROP INDEX IF EXISTS idx_tokens_name_live;

CREATE UNIQUE INDEX idx_tokens_actor_name_live ON api_tokens(tenant_id, actor_id, name) WHERE revoked_at IS NULL;
