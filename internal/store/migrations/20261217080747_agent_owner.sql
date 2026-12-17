-- SPDX-License-Identifier: AGPL-3.0-or-later

-- The person who owns an agent. The owner may manage the agent's tokens
-- without token:admin, and every token acting as the agent is held to the
-- owner's current role and project access on each request. Empty for a person,
-- and for an agent nobody owns, which only an admin manages: every agent that
-- existed before owners.
--
-- No foreign key on purpose. Clearing the column when the owner's actor goes
-- would turn an owned agent into an admin-managed one that answers to nobody;
-- an owner that no longer exists reads as withdrawn instead, so the agent's
-- tokens stop until an admin transfers it.
ALTER TABLE actors ADD COLUMN owner_id TEXT;
