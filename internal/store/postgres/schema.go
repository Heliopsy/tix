// SPDX-License-Identifier: AGPL-3.0-or-later

package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/heliopsy/tix/internal/clock"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store/migrations"
	sqlb "github.com/heliopsy/tix/internal/store/sql"
)

// appRoleName is the non-superuser role every transaction runs as, because
// row-level security has no effect on a superuser or on a table's owner.
const appRoleName = "tix_app"

// tenantSetting is the per-transaction setting the isolation policies read.
const tenantSetting = "tix.tenant_id"

// isolationPolicy is the name given to every tenant isolation policy.
const isolationPolicy = "tix_tenant_isolation"

// sshAuthSetting is the per-transaction flag that admits the one cross-tenant
// read in the store: resolving a public key fingerprint before any tenant is
// known. sshAuthPolicy grants it on ssh_keys alone, for SELECT alone, so the
// flag can widen a read and can never become a write path.
const (
	sshAuthSetting = "tix.ssh_auth"
	sshAuthOn      = "on"
	sshAuthPolicy  = "tix_ssh_auth_lookup"
)

// domainAuthSetting is the per-transaction flag that admits the other
// cross-tenant read: mapping a request's hostname to the tenant serving it,
// which necessarily runs before any tenant is known. domainAuthPolicy grants it
// on tenant_domains alone, for SELECT alone, on the same terms as the SSH one.
const (
	domainAuthSetting = "tix.domain_auth"
	domainAuthOn      = "on"
	domainAuthPolicy  = "tix_domain_resolve_lookup"
)

// accountLookupSetting is the per-transaction flag that admits listing an
// account's memberships across tenants: an account is global, and whether a
// change to it reaches past the caller's tenant depends on all of them. The
// global admin's listing of every tenant's people goes through it too.
// accountLookupPolicy grants it on actors and tenant_members alone, for SELECT
// alone, on the same terms as the SSH and domain ones.
const (
	accountLookupSetting = "tix.account_lookup"
	accountLookupOn      = "on"
	accountLookupPolicy  = "tix_account_lookup"
	// accountLookupMigration names the migration the policy arrives with.
	accountLookupMigration = "account_memberships"
)

// credentialLookupSetting is the per-transaction flag that admits finding the
// tenant a presented session or API token belongs to, on a host that serves
// several tenants and so cannot name one before the credential is read.
// credentialLookupPolicy grants it on sessions and api_tokens alone, for
// SELECT alone, on the same terms as the SSH, domain and account ones. The
// account lookup policy also reaches tenant_domains from the same migration,
// so a membership can say which address its tenant is served on.
// #nosec G101 -- a setting and a policy name, not credentials.
const (
	credentialLookupSetting = "tix.credential_lookup"
	credentialLookupOn      = "on"
	credentialLookupPolicy  = "tix_credential_lookup"
	// sharedHostsMigration names the migration both policies arrive with.
	sharedHostsMigration = "shared_hosts"
)

// migratingSetting is the transaction-local flag the migration runner, and
// nothing else, sets on every migration transaction. migratingPolicy admits it
// on every forced table, for every command, so a data step reaches each
// tenant's rows with no tix.tenant_id set; without it the step sees none and
// reports success. The policy also refuses tix_app, the role every runtime
// transaction enters where it can, so the flag cannot widen one of those even
// if it were set.
const (
	migratingSetting = "tix.migrating"
	migratingOn      = "on"
	migratingPolicy  = "tix_migrating"
	// migratingMigration names the migration the policy arrives with on the
	// tables that predate it; a table created later brings its own.
	migratingMigration = "repair_actor_links"
)

// partitionMonthsBack and partitionMonthsAhead bound the partitions created up
// front, so writes never wait on partition creation.
const (
	partitionMonthsBack  = 12
	partitionMonthsAhead = 24
)

// boolColumns are stored as INTEGER in the portable schema and BOOLEAN here.
// field_defs.indexed stays listed because 0001 still creates it on a fresh
// database, before 0029 drops it.
var boolColumns = map[string]bool{
	"workflows.builtin":              true,
	"field_defs.required":            true,
	"field_defs.indexed":             true,
	"webhook_endpoints.active":       true,
	"tenants.require_totp_web":       true,
	"dav_passwords.read_only":        true,
	"tenants.require_totp_cli":       true,
	"tenants.require_totp_ssh":       true,
	"tenants.trash_off":              true,
	"users.global_admin":             true,
	"users.require_password_change":  true,
	"user_invites.existing_account":  true,
	"user_invites.grants_membership": true,
	"account_log.by_global_admin":    true,
	"tenant_domains.shared":          true,
	"sessions.second_factor":         true,
	"sessions.remembered":            true,
	"api_tokens.require_claim":       true,
	"projects.restricted":            true,
	"sso_providers.enabled":          true,
	"sso_providers.auto_create":      true,
	"sso_providers.trust_mfa":        true,
	"sso_handoffs.second_factor":     true,
	"pairings.require_claim":         true,
	"tenant_features.enabled":        true,
	"instance_sso_providers.enabled": true,
}

// jsonColumns are stored as TEXT in the portable schema and JSONB here.
var jsonColumns = map[string]bool{
	"workflows.definition":          true,
	"field_defs.enum_options":       true,
	"field_defs.default_value":      true,
	"tasks.custom_fields":           true,
	"api_tokens.scopes":             true,
	"artifacts.payload":             true,
	"events.payload":                true,
	"audit_entries.before_state":    true,
	"audit_entries.after_state":     true,
	"webhook_endpoints.event_types": true,
	"sync_sources.config":           true,
	"pairings.scopes":               true,
}

// partitionedTables maps a high-volume table to the column it is ranged on, so
// retention drops a month rather than deleting rows one by one.
var partitionedTables = map[string]string{
	"events":        "occurred_at",
	"audit_entries": "occurred_at",
}

// constraintKeywords open a table constraint rather than a column definition.
var constraintKeywords = map[string]bool{
	"PRIMARY": true, "UNIQUE": true, "CHECK": true, "FOREIGN": true, "CONSTRAINT": true,
}

// runMigrations applies every migration the database has not recorded, translating
// the portable schema to PostgreSQL types and adding the engine-specific
// partitioning, search vector and row-level security within the same step.
//
// It runs as the login role with no tix.tenant_id set, under the forced
// policies, so each migration transaction sets tix.migrating, which
// migratingPolicy admits on every forced table. Before that policy existed a
// data step saw no rows on a role without BYPASSRLS; README.md, "Migrations
// run outside the policies they create", has what that cost.
func runMigrations(ctx context.Context, db *sql.DB, clk clock.Clock) error {
	if err := ensureVersionTable(ctx, db); err != nil {
		return err
	}
	pending, err := migrations.Pending(ctx, db)
	if err != nil {
		return core.Internal("reading migrations").Wrap(err)
	}
	for _, m := range pending {
		if err := applyMigration(ctx, db, m, clk); err != nil {
			return err
		}
	}
	return nil
}

// ensureVersionTable creates schema_migrations with a BIGINT version, and
// widens one created as INTEGER before timestamped versions existed: here
// INTEGER is 32 bits, and a version such as 20261107153000 does not fit.
func ensureVersionTable(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
  version    BIGINT PRIMARY KEY,
  applied_at TEXT NOT NULL
)`); err != nil {
		return core.Internal("creating schema_migrations").Wrap(err)
	}
	var kind string
	if err := db.QueryRowContext(ctx, `SELECT data_type FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = 'schema_migrations' AND column_name = 'version'`,
	).Scan(&kind); err != nil {
		return core.Internal("reading the schema_migrations version type").Wrap(err)
	}
	if kind == "bigint" {
		return nil
	}
	if _, err := db.ExecContext(ctx, `ALTER TABLE schema_migrations ALTER COLUMN version TYPE BIGINT`); err != nil {
		return core.Internal("widening schema_migrations.version").Wrap(err)
	}
	return nil
}

// firstMigration is the version that creates the portable schema; the
// Postgres-only adjustments over it are layered on with that migration.
const firstMigration = 1

// introducedIn returns the migration that creates a table, or zero when none
// does. It is read from the migrations themselves rather than kept as a list,
// so a migration adding a table needs no entry here and cannot get one wrong.
//
// This exists because the row-level security policies are not idempotent and so
// run exactly once. Bundling them all into migration 1 would give a fresh
// database policies on every table and an existing database no policy at all on
// a table added later: the isolation would hold on a developer's laptop and
// fail on the deployment that has been running for months. Attaching each
// policy to the migration that creates its table keeps the two paths identical.
func introducedIn(table string) int {
	return tableIntroductions()[table]
}

var createTable = regexp.MustCompile(`(?is)^\s*CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?(\w+)`)

var tableIntroductions = sync.OnceValue(func() map[string]int {
	out := map[string]int{}
	all, err := migrations.All()
	if err != nil {
		return out
	}
	for _, m := range all {
		for _, stmt := range migrations.Split(m.SQL) {
			if c := createTable.FindStringSubmatch(stmt); c != nil {
				if _, seen := out[c[1]]; !seen {
					out[c[1]] = m.Version
				}
			}
		}
	}
	return out
})

func applyMigration(ctx context.Context, db *sql.DB, m migrations.Migration, clk clock.Clock) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return core.Internal("migration %d: begin", m.Version).Wrap(err)
	}
	defer func() { _ = tx.Rollback() }()

	stmts, err := translate(m.SQL)
	if err != nil {
		return err
	}
	// The adjustments add Postgres-only structure over the portable schema:
	// search columns, partitions and row-level security policies. None of them
	// is idempotent, so running them after every migration makes the second
	// migration fail on a column that already exists.
	stmts = append(migrationPreamble(m.Version), stmts...)
	stmts = append(stmts, adjustmentsFor(m.Version, clk.Now())...)
	for _, stmt := range stmts {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return core.Internal("migration %d (%s): %s", m.Version, m.Name, truncate(stmt)).Wrap(err)
		}
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO schema_migrations (version, applied_at) VALUES ($1, $2)`,
		m.Version, time.Now().UTC().Format(time.RFC3339Nano),
	); err != nil {
		return core.Internal("migration %d: recording version", m.Version).Wrap(err)
	}
	if err := tx.Commit(); err != nil {
		return core.Internal("migration %d: commit", m.Version).Wrap(err)
	}
	return nil
}

// translate rewrites the portable schema into PostgreSQL DDL.
func translate(body string) ([]string, error) {
	var out []string
	for _, stmt := range migrations.Split(body) {
		upper := strings.ToUpper(strings.TrimSpace(stmt))
		switch {
		case strings.HasPrefix(upper, "CREATE TABLE"):
			translated, err := translateTable(stmt)
			if err != nil {
				return nil, err
			}
			out = append(out, translated)
		case addColumn.MatchString(stmt):
			out = append(out, translateAddColumn(stmt))
		default:
			out = append(out, stmt)
		}
	}
	return out, nil
}

// addColumn matches a portable ALTER TABLE that appends one column.
var addColumn = regexp.MustCompile(`(?is)^\s*ALTER\s+TABLE\s+(\w+)\s+ADD\s+COLUMN\s+(\w+)\s+(.*)$`)

// translateAddColumn maps a portable column definition added after the initial
// schema onto its PostgreSQL type.
//
// Without this an ALTER passed through verbatim, so a later migration adding a
// TEXT column named with the _at convention got TEXT here while every column of
// the same kind created in migration 1 got TIMESTAMPTZ. The scan layer reads
// instants as TIMESTAMPTZ, so the divergence only shows up on a deployment that
// upgraded rather than on one built fresh.
func translateAddColumn(stmt string) string {
	m := addColumn.FindStringSubmatch(stmt)
	table, col, rest := m[1], m[2], strings.Join(strings.Fields(m[3]), " ")
	return "ALTER TABLE " + table + " ADD COLUMN " + col + " " + rewriteColumn(table, col, rest)
}

func translateTable(stmt string) (string, error) {
	open := strings.Index(stmt, "(")
	shut := strings.LastIndex(stmt, ")")
	if open < 0 || shut < open {
		return "", core.Internal("cannot read the column list of %q", truncate(stmt))
	}
	head := strings.Fields(stmt[:open])
	if len(head) < 3 {
		return "", core.Internal("cannot read the table name of %q", truncate(stmt))
	}
	table := head[2]
	partCol := partitionedTables[table]

	var defs, extra []string
	for _, def := range splitTopLevel(stmt[open+1 : shut]) {
		def = strings.Join(strings.Fields(def), " ")
		if def == "" {
			continue
		}
		if constraintKeywords[strings.ToUpper(strings.Fields(def)[0])] {
			defs = append(defs, def)
			continue
		}
		col := strings.Fields(def)[0]
		rest := strings.TrimSpace(strings.TrimPrefix(def, col))
		if partCol != "" {
			if strings.Contains(strings.ToUpper(rest), "PRIMARY KEY AUTOINCREMENT") {
				defs = append(defs, col+" BIGSERIAL NOT NULL")
				extra = append(extra, "PRIMARY KEY ("+col+", "+partCol+")")
				continue
			}
			if before, found := dropWord(rest, "UNIQUE"); found {
				rest = before
				extra = append(extra, "UNIQUE ("+col+", "+partCol+")")
			}
		}
		defs = append(defs, col+" "+rewriteColumn(table, col, rest))
	}
	defs = append(defs, extra...)

	out := "CREATE TABLE " + table + " (\n  " + strings.Join(defs, ",\n  ") + "\n)"
	if partCol != "" {
		out += " PARTITION BY RANGE (" + partCol + ")"
	}
	return out, nil
}

func rewriteColumn(table, col, rest string) string {
	fields := strings.Fields(rest)
	if len(fields) == 0 {
		return rest
	}
	base := strings.ToUpper(fields[0])
	tail := strings.TrimSpace(strings.TrimPrefix(rest, fields[0]))
	if base == "INTEGER" && strings.HasPrefix(strings.ToUpper(tail), "PRIMARY KEY AUTOINCREMENT") {
		rem := strings.TrimSpace(tail[len("PRIMARY KEY AUTOINCREMENT"):])
		return strings.TrimSpace("BIGSERIAL PRIMARY KEY " + rem)
	}
	pg := columnType(table, col, base)
	if pg == "BOOLEAN" {
		tail = strings.ReplaceAll(tail, "DEFAULT 0", "DEFAULT FALSE")
		tail = strings.ReplaceAll(tail, "DEFAULT 1", "DEFAULT TRUE")
	}
	return strings.TrimSpace(pg + " " + tail)
}

func columnType(table, col, base string) string {
	switch {
	case isTimestampColumn(col):
		return "TIMESTAMPTZ"
	case boolColumns[table+"."+col]:
		return "BOOLEAN"
	case jsonColumns[table+"."+col]:
		return "JSONB"
	}
	switch base {
	case "INTEGER":
		return "BIGINT"
	case "BLOB":
		return "BYTEA"
	}
	return base
}

// isTimestampColumn names the convention the portable schema follows: every
// instant is a column ending in _at, plus the one lock expiry called _until.
func isTimestampColumn(col string) bool {
	return strings.HasSuffix(col, "_at") || strings.HasSuffix(col, "_until")
}

// dropWord removes a standalone keyword from a column definition.
func dropWord(def, word string) (string, bool) {
	fields := strings.Fields(def)
	out := make([]string, 0, len(fields))
	found := false
	for _, f := range fields {
		if strings.EqualFold(f, word) {
			found = true
			continue
		}
		out = append(out, f)
	}
	return strings.Join(out, " "), found
}

// splitTopLevel splits on commas that are outside parentheses and string literals.
func splitTopLevel(body string) []string {
	var (
		out   []string
		cur   strings.Builder
		depth int
		inStr bool
	)
	for i := 0; i < len(body); i++ {
		c := body[i]
		switch {
		case inStr:
			if c == '\'' {
				inStr = false
			}
		case c == '\'':
			inStr = true
		case c == '(':
			depth++
		case c == ')':
			depth--
		case c == ',' && depth == 0:
			out = append(out, cur.String())
			cur.Reset()
			continue
		}
		cur.WriteByte(c)
	}
	out = append(out, cur.String())
	return out
}

// adjustmentsFor are the statements that exist only on this engine, for the
// migration they belong with: the monthly partitions, the search vector and the
// row-level security policies.
//
// None of them is idempotent, so each runs with exactly one migration. A table
// that arrives later brings its own policy, rather than relying on a bundle that
// already ran.
func adjustmentsFor(version int, now time.Time) []string {
	var out []string
	if version == firstMigration {
		for table := range partitionedTables {
			out = append(out, partitionStatements(table, now)...)
		}
		out = append(out,
			"ALTER TABLE tasks ADD COLUMN search_tsv tsvector GENERATED ALWAYS AS "+
				"(to_tsvector('simple', coalesce(title, '') || ' ' || coalesce(body, ''))) STORED",
			"CREATE INDEX idx_tasks_search ON tasks USING GIN (search_tsv)",
		)
	}
	out = append(out, rowLevelSecurity(version)...)
	out = append(out, sshAuthLookup(version)...)
	out = append(out, domainResolveLookup(version)...)
	out = append(out, accountMembershipLookup(version)...)
	return append(out, sharedHostLookups(version)...)
}

// sharedHostLookups returns the policies the shared host rests on: reading the
// tenant of a credential by its hash, and reading a tenant's own addresses
// for the membership listing. Every table predates the migration, so each
// policy is dropped first for a test that rewinds past it and migrates again.
func sharedHostLookups(version int) []string {
	if versionNamed(sharedHostsMigration) != version {
		return nil
	}
	var out []string
	for _, table := range []string{"sessions", "api_tokens"} {
		out = append(out,
			fmt.Sprintf("DROP POLICY IF EXISTS %s ON %s", credentialLookupPolicy, table),
			fmt.Sprintf("CREATE POLICY %s ON %s FOR SELECT USING (current_setting('%s', true) = '%s')",
				credentialLookupPolicy, table, credentialLookupSetting, credentialLookupOn))
	}
	return append(out,
		fmt.Sprintf("DROP POLICY IF EXISTS %s ON tenant_domains", accountLookupPolicy),
		fmt.Sprintf("CREATE POLICY %s ON tenant_domains FOR SELECT USING (current_setting('%s', true) = '%s')",
			accountLookupPolicy, accountLookupSetting, accountLookupOn))
}

// accountMembershipLookup returns the policies that let the membership listing
// read an account's actors and memberships across tenants in one statement.
//
// Both tables predate the migration this arrives with, so a test that rewinds
// past it and migrates again meets the policies already there; each is dropped
// first rather than failing on the second run.
func accountMembershipLookup(version int) []string {
	if versionNamed(accountLookupMigration) != version {
		return nil
	}
	var out []string
	for _, table := range []string{"actors", "tenant_members"} {
		out = append(out,
			fmt.Sprintf("DROP POLICY IF EXISTS %s ON %s", accountLookupPolicy, table),
			fmt.Sprintf("CREATE POLICY %s ON %s FOR SELECT USING (current_setting('%s', true) = '%s')",
				accountLookupPolicy, table, accountLookupSetting, accountLookupOn))
	}
	return out
}

// versionNamed returns the version of the migration with this name, or 0.
func versionNamed(name string) int {
	all, err := migrations.All()
	if err != nil {
		return 0
	}
	for _, m := range all {
		if m.Name == name {
			return m.Version
		}
	}
	return 0
}

// sshAuthLookup returns the policy that lets the authentication path read
// ssh_keys across tenants in one statement.
//
// PostgreSQL ORs permissive policies, so this sits beside the isolation policy
// rather than replacing it: without the flag the table behaves exactly as
// before. It is emitted with the migration that introduces ssh_keys, for the
// same reason the isolation policy is.
func sshAuthLookup(version int) []string {
	if introducedIn("ssh_keys") != version {
		return nil
	}
	return []string{
		fmt.Sprintf("CREATE POLICY %s ON ssh_keys FOR SELECT USING (current_setting('%s', true) = '%s')",
			sshAuthPolicy, sshAuthSetting, sshAuthOn),
	}
}

// domainResolveLookup returns the policy that lets host-based tenant resolution
// read tenant_domains across tenants in one statement.
//
// tenant_domains is tenant-owned and therefore forced, so without this the
// resolution read returns zero rows here while SQLite keeps working: a failure
// visible on one engine only. Like the SSH policy it is permissive and
// SELECT-only, so it can widen a read and can never become a write path.
func domainResolveLookup(version int) []string {
	if introducedIn("tenant_domains") != version {
		return nil
	}
	return []string{
		fmt.Sprintf("CREATE POLICY %s ON tenant_domains FOR SELECT USING (current_setting('%s', true) = '%s')",
			domainAuthPolicy, domainAuthSetting, domainAuthOn),
	}
}

func partitionStatements(table string, now time.Time) []string {
	start := time.Date(now.UTC().Year(), now.UTC().Month(), 1, 0, 0, 0, 0, time.UTC).
		AddDate(0, -partitionMonthsBack, 0)
	out := make([]string, 0, partitionMonthsBack+partitionMonthsAhead+2)
	for i := 0; i < partitionMonthsBack+partitionMonthsAhead; i++ {
		month := start.AddDate(0, i, 0)
		out = append(out, partitionStatement(table, month))
	}
	out = append(out, fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s_default PARTITION OF %s DEFAULT", table, table))
	return out
}

func partitionStatement(table string, month time.Time) string {
	return fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s PARTITION OF %s FOR VALUES FROM ('%s') TO ('%s')",
		partitionName(table, month), table,
		month.Format(time.RFC3339), month.AddDate(0, 1, 0).Format(time.RFC3339))
}

func partitionName(table string, month time.Time) string {
	return fmt.Sprintf("%s_p%04d%02d", table, month.Year(), int(month.Month()))
}

// rowLevelSecurity returns the policies for the scoped tables that the given
// migration creates, so each table is locked down by the migration that
// introduces it. A table created after migratingMigration also gets the
// migration policy here, since the one emitted by migrationPreamble predates it.
func rowLevelSecurity(version int) []string {
	var out []string
	predicate := fmt.Sprintf("%s = current_setting('%s', true)", sqlb.TenantColumn, tenantSetting)
	since := versionNamed(migratingMigration)
	for _, table := range sqlb.ScopedTables() {
		if introducedIn(table) != version {
			continue
		}
		out = append(out,
			"ALTER TABLE "+table+" ENABLE ROW LEVEL SECURITY",
			"ALTER TABLE "+table+" FORCE ROW LEVEL SECURITY",
			fmt.Sprintf("CREATE POLICY %s ON %s USING (%s) WITH CHECK (%s)",
				isolationPolicy, table, predicate, predicate),
		)
		if since != 0 && version > since {
			out = append(out, migratingPolicyOn(table))
		}
	}
	return out
}

// migrationPreamble opens every migration transaction: it sets tix.migrating
// for this transaction alone and, with migratingMigration, gives every table
// that predates it the policy that flag is read by, before the migration's own
// data steps run. The policy is dropped first for a test that rewinds past the
// migration and applies it again.
func migrationPreamble(version int) []string {
	out := []string{fmt.Sprintf("SELECT set_config('%s', '%s', true)", migratingSetting, migratingOn)}
	since := versionNamed(migratingMigration)
	if since == 0 || version != since {
		return out
	}
	for _, table := range sqlb.ScopedTables() {
		if v := introducedIn(table); v == 0 || v >= since {
			continue
		}
		out = append(out,
			fmt.Sprintf("DROP POLICY IF EXISTS %s ON %s", migratingPolicy, table),
			migratingPolicyOn(table))
	}
	return out
}

// migratingPolicyOn admits a migration transaction to every row of a table,
// for every command. It is permissive, so it sits beside the isolation policy,
// and without tix.migrating set, or inside tix_app, it admits nothing.
func migratingPolicyOn(table string) string {
	predicate := fmt.Sprintf("current_setting('%s', true) = '%s' AND current_user <> '%s'",
		migratingSetting, migratingOn, appRoleName)
	return fmt.Sprintf("CREATE POLICY %s ON %s USING (%s) WITH CHECK (%s)",
		migratingPolicy, table, predicate, predicate)
}

// EnsurePartitions creates the monthly partitions covering every month from now
// through the given instant, so a write never finds its month missing.
func (s *Store) EnsurePartitions(ctx context.Context, through time.Time) error {
	now := s.clock.Now().UTC()
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	for !month.After(through.UTC()) {
		for table := range partitionedTables {
			if _, err := s.db.ExecContext(ctx, partitionStatement(table, month)); err != nil {
				return mapErr(err, "creating the %s partition for %s", table, month.Format("2006-01"))
			}
		}
		month = month.AddDate(0, 1, 0)
	}
	return nil
}

// DropPartitionsBefore drops whole monthly partitions of the high-volume tables
// that end at or before the cutoff, which is what makes retention cheap here.
func (s *Store) DropPartitionsBefore(ctx context.Context, cutoff time.Time) (int, error) {
	dropped := 0
	for table := range partitionedTables {
		rows, err := s.db.QueryContext(ctx,
			`SELECT c.relname FROM pg_class c
			   JOIN pg_inherits i ON i.inhrelid = c.oid
			   JOIN pg_class p ON p.oid = i.inhparent
			  WHERE p.relname = $1 AND c.relname <> $2`, table, table+"_default")
		if err != nil {
			return dropped, mapErr(err, "listing partitions of %q", table)
		}
		var names []string
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				_ = rows.Close()
				return dropped, mapErr(err, "listing partitions of %q", table)
			}
			names = append(names, name)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return dropped, mapErr(err, "listing partitions of %q", table)
		}
		_ = rows.Close()

		for _, name := range names {
			end, ok := partitionEnd(table, name)
			if !ok || end.After(cutoff.UTC()) {
				continue
			}
			if _, err := s.db.ExecContext(ctx, "DROP TABLE "+name); err != nil {
				return dropped, mapErr(err, "dropping partition %q", name)
			}
			dropped++
		}
	}
	return dropped, nil
}

func partitionEnd(table, name string) (time.Time, bool) {
	suffix := strings.TrimPrefix(name, table+"_p")
	if len(suffix) != 6 {
		return time.Time{}, false
	}
	month, err := time.Parse("200601", suffix)
	if err != nil {
		return time.Time{}, false
	}
	return month.AddDate(0, 1, 0), true
}

// grantAppRole creates the unprivileged role transactions run as. It is best
// effort: a deployment whose login role may not create roles keeps row-level
// security through FORCE ROW LEVEL SECURITY alone.
func (s *Store) grantAppRole(ctx context.Context) {
	stmts := []string{
		`DO $$ BEGIN
		   IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '` + appRoleName + `') THEN
		     CREATE ROLE ` + appRoleName + ` NOLOGIN NOBYPASSRLS;
		   END IF;
		 END $$`,
		`GRANT ` + appRoleName + ` TO CURRENT_USER`,
		`GRANT USAGE ON SCHEMA public TO ` + appRoleName,
		`GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO ` + appRoleName,
		`GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO ` + appRoleName,
	}
	for _, stmt := range stmts {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return
		}
	}
}

// roleUsable reports whether transactions can drop into the application role.
func (s *Store) roleUsable(ctx context.Context) bool {
	var ok bool
	err := s.db.QueryRowContext(ctx,
		`SELECT COALESCE((SELECT pg_has_role(current_user, oid, 'MEMBER') FROM pg_roles WHERE rolname = $1), false)`,
		appRoleName).Scan(&ok)
	return err == nil && ok
}

func truncate(s string) string {
	const max = 200
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

// migrationsAll returns the portable schema as one body, for the translator's tests.
func migrationsAll() (string, error) {
	all, err := migrations.All()
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	for _, m := range all {
		sb.WriteString(m.SQL)
		sb.WriteString("\n")
	}
	return sb.String(), nil
}
