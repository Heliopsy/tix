// SPDX-License-Identifier: AGPL-3.0-or-later

package sql

// AccountMembershipsQuery renders the listing of every tenant an account
// holds a membership in, which is deliberately not scoped: an account is
// global, and deciding whether a change to it reaches beyond the caller's
// tenant needs every tenant it belongs to. It reads the account's actors and
// their memberships, never anything they own, and skips deleted tenants. Each
// row carries its tenant's own address, the first domain not marked shared,
// verified ones first, or the empty string, and the tenant's icon.
func AccountMembershipsQuery(d Dialect, userID string) (string, []any) {
	b := &Builder{dialect: d}
	q := "SELECT a.tenant_id, t.key, t.name, a.id, a.handle, m.role, " + tenantAddressColumn("a.tenant_id") + ", t.icon, t.icon_name, t.icon_image" +
		" FROM actors a" +
		" JOIN tenant_members m ON m.tenant_id = a.tenant_id AND m.actor_id = a.id" +
		" JOIN tenants t ON t.id = a.tenant_id" +
		" WHERE a.user_id = ? AND t.deleted_at IS NULL" +
		" ORDER BY t.key"
	return b.rebind(q), []any{false, userID}
}

// tenantAddressColumn is the subquery naming a tenant's own address. It takes
// one argument, false, for the shared flag.
func tenantAddressColumn(tenantID string) string {
	return "COALESCE((SELECT d.hostname FROM tenant_domains d" +
		" WHERE d.tenant_id = " + tenantID + " AND d.shared = ?" +
		" ORDER BY (d.verified_at IS NULL), d.hostname LIMIT 1), '')"
}

// AccountsQuery lists the people of every live tenant, one row per
// membership, ordered by handle and then actor, after the (handle, actor)
// position given and at most limit rows. A handle, already lowercased,
// narrows it to the memberships holding that handle. It reads accounts,
// actors and memberships and nothing they own.
func AccountsQuery(d Dialect, handle, afterHandle, afterActor string, limit int) (string, []any) {
	b := &Builder{dialect: d}
	q := "SELECT u.id, u.email, COALESCE(NULLIF(a.display_name, ''), u.display_name), a.id, a.handle, t.key, t.name" +
		" FROM actors a" +
		" JOIN tenant_members m ON m.tenant_id = a.tenant_id AND m.actor_id = a.id" +
		" JOIN tenants t ON t.id = a.tenant_id" +
		" JOIN users u ON u.id = a.user_id" +
		" WHERE t.deleted_at IS NULL"
	var args []any
	if handle != "" {
		q += " AND LOWER(a.handle) = ?"
		args = append(args, handle)
	}
	if afterActor != "" {
		q += " AND (a.handle > ? OR (a.handle = ? AND a.id > ?))"
		args = append(args, afterHandle, afterHandle, afterActor)
	}
	q += " ORDER BY a.handle, a.id LIMIT ?"
	return b.rebind(q), append(args, limit)
}
