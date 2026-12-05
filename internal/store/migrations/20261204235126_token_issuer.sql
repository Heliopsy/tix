-- SPDX-License-Identifier: AGPL-3.0-or-later

-- The person who minted a token for another actor, such as an agent. Their
-- membership and current role bound what the token may do, so removing or
-- demoting an admin reaches the agent tokens they handed out, as it already
-- reaches their own. Absent on a person's own token and on one the shell
-- holding the database minted.
--
-- Existing tokens take their issuer from the audit entry that minted them,
-- when that entry names a person of the same tenant other than the token's
-- actor. A token with no such entry keeps the scopes it was minted with, and
-- so does the tenant's SCIM token, which outlives the admin who set it up.
ALTER TABLE api_tokens ADD COLUMN issued_by TEXT;

UPDATE api_tokens SET issued_by = (
  SELECT e.actor_id FROM audit_entries e
  JOIN actors a ON a.id = e.actor_id AND a.tenant_id = e.tenant_id
  WHERE e.tenant_id = api_tokens.tenant_id
    AND e.subject_type = 'api_token'
    AND e.subject_id = api_tokens.id
    AND e.action IN ('token.create', 'token.rotate_other')
    AND a.kind = 'user'
    AND e.actor_id <> api_tokens.actor_id
  ORDER BY e.seq
  LIMIT 1
)
WHERE api_tokens.actor_id NOT IN (
  SELECT c.agent_id FROM scim_config c WHERE c.tenant_id = api_tokens.tenant_id
);
