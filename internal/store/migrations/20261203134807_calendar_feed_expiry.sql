-- SPDX-License-Identifier: AGPL-3.0-or-later

-- When a calendar feed stops answering, absent when it does not expire. A feed
-- minted with an expiring API token ends when that token does, so the address
-- cannot outlive the credential that asked for it. A feed minted from a
-- session, as the web and the command line do, still never expires.
ALTER TABLE calendar_feeds ADD COLUMN expires_at TEXT;
