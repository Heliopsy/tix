// SPDX-License-Identifier: AGPL-3.0-or-later

// Package store defines the persistence boundary.
package store

import (
	"context"
	"time"

	"github.com/heliopsy/tix/internal/core"
)

// Store opens transactions and reports on the database.
type Store interface {
	// Begin starts a read-write transaction scoped to one tenant.
	Begin(ctx context.Context, scope core.TenantScope) (Tx, error)
	// View runs fn in a read-only transaction.
	View(ctx context.Context, scope core.TenantScope, fn func(Tx) error) error
	// Update runs fn in a read-write transaction, committing on success.
	Update(ctx context.Context, scope core.TenantScope, fn func(Tx) error) error
	// Unscoped runs fn without a tenant in a read-write transaction, for
	// administering tenants and the installation's own rows.
	Unscoped(ctx context.Context, fn func(UnscopedTx) error) error
	// ViewUnscoped runs fn without a tenant in a read-only transaction. A
	// cross-tenant read that writes nothing belongs here rather than in
	// Unscoped, which on SQLite takes the single writer connection: host
	// resolution runs on every request, and taking the write lock for it made
	// one open write stall every request on the server.
	ViewUnscoped(ctx context.Context, fn func(UnscopedTx) error) error

	Migrate(ctx context.Context) error
	SchemaVersion(ctx context.Context) (int, error)
	Health(ctx context.Context) error
	Dialect() Dialect
	Close() error
}

// Dialect names a database engine.
type Dialect string

// Dialects.
const (
	SQLite   Dialect = "sqlite"
	Postgres Dialect = "postgres"
)

// Tx is a tenant-scoped transaction. Every method is confined to the tenant the
// transaction was opened for.
type Tx interface {
	Scope() core.TenantScope

	TenantTx
	ProjectTx
	WorkflowTx
	TaskTx
	ClaimTx
	AuthTx
	TOTPTx
	EventTx
	WebhookTx
	SyncTx
	StatsTx
	ViewTx
	SavedFilterTx
	CalendarTx
	DAVTx
	InviteTx
	InboxTx
	InboxChannelTx
	TemplateTx
	HousekeepingTx
	TimePrefsTx
	IdempotencyTx
	SSOTx
	SCIMTx
	PairingTx
	LevelTx
	VisibilityTx

	Commit() error
	Rollback() error
}

// LevelTx covers task access levels and the ceilings that decide who reads
// them. An empty level passed as a ceiling clears it.
type LevelTx interface {
	// SetTaskLevel changes a task's level, and the level kept with every
	// audit entry and event about it.
	SetTaskLevel(ctx context.Context, taskID string, level core.AccessLevel) error
	// ProjectDefaultLevel returns the level a project gives a new task.
	ProjectDefaultLevel(ctx context.Context, projectID string) (core.AccessLevel, error)
	// SetProjectDefaultLevel changes the level a project gives a new task.
	SetProjectDefaultLevel(ctx context.Context, projectID string, level core.AccessLevel) error
	// RoleCeilings returns the ceilings the tenant set for its roles.
	RoleCeilings(ctx context.Context) (map[core.Role]core.AccessLevel, error)
	// SetRoleCeiling sets or clears the tenant's ceiling for a role.
	SetRoleCeiling(ctx context.Context, role core.Role, level core.AccessLevel, by string) error
	// MemberCeiling returns a member's own ceiling, empty when unset.
	MemberCeiling(ctx context.Context, actorID string) (core.AccessLevel, error)
	// SetMemberCeiling sets or clears a member's own ceiling.
	SetMemberCeiling(ctx context.Context, actorID string, level core.AccessLevel) error
	// TokenCeiling returns a token's own ceiling, empty when unset.
	TokenCeiling(ctx context.Context, tokenID string) (core.AccessLevel, error)
	// SetTokenCeiling sets or clears a token's own ceiling.
	SetTokenCeiling(ctx context.Context, tokenID string, level core.AccessLevel) error
}

// VisibilityTx covers the visibility modes of agents and tokens, and where a
// member's ceiling came from.
type VisibilityTx interface {
	// ActorVisibility returns an actor's own visibility mode, grant when unset.
	ActorVisibility(ctx context.Context, actorID string) (core.VisibilityMode, error)
	// SetActorVisibility sets an actor's own visibility mode.
	SetActorVisibility(ctx context.Context, actorID string, mode core.VisibilityMode) error
	// TokenVisibility returns a token's visibility mode, grant when unset.
	TokenVisibility(ctx context.Context, tokenID string) (core.VisibilityMode, error)
	// SetTokenVisibility sets a token's visibility mode.
	SetTokenVisibility(ctx context.Context, tokenID string, mode core.VisibilityMode) error
	// TaskFacts reads what a sight decides each of the given tasks by, at
	// the store's now, keyed by task ID. An unknown ID is left out.
	TaskFacts(ctx context.Context, taskIDs []string) (map[string]core.SightFacts, error)
	// MemberCeilingSource returns a member's own ceiling and what wrote it:
	// empty for a tenant admin by hand, else the mapping that wrote it.
	MemberCeilingSource(ctx context.Context, actorID string) (core.AccessLevel, string, error)
	// SetMappedCeiling sets or clears a member's ceiling on behalf of a
	// mapping, recording the mapping as its source.
	SetMappedCeiling(ctx context.Context, actorID string, level core.AccessLevel, source string) error
}

// UnscopedTx reaches across tenants. It exists only for resolving a hostname to
// a tenant before the scope is known, and for administering tenants themselves.
type UnscopedTx interface {
	ResolveDomain(ctx context.Context, hostname string) (*core.Tenant, error)
	// ResolveHost is ResolveDomain with whether the domain is marked shared.
	ResolveHost(ctx context.Context, hostname string) (*core.Tenant, bool, error)
	// TenantAddress returns a tenant's own address, its first domain not
	// marked shared, or the empty string when it has none.
	TenantAddress(ctx context.Context, tenantID string) (string, error)
	// CredentialTenant returns the tenant a session or API token belongs to,
	// by the hash of its secret. A shared host reads it before it knows the
	// tenant; the credential is then verified inside that tenant as anywhere.
	CredentialTenant(ctx context.Context, tokenHash string) (string, error)
	GetTenantByKey(ctx context.Context, key string) (*core.Tenant, error)
	GetTenantByID(ctx context.Context, id string) (*core.Tenant, error)
	ListTenants(ctx context.Context, page core.Page) ([]core.Tenant, error)
	CreateTenant(ctx context.Context, t *core.Tenant) error
	UpdateTenant(ctx context.Context, t *core.Tenant) error
	DeleteTenant(ctx context.Context, id string) error
	// PutTenantIcon, GetTenantIcon and DeleteTenantIcon keep a tenant's icon
	// image on its row. They reach across tenants because a person's
	// switcher draws the icon of every tenant they belong to.
	PutTenantIcon(ctx context.Context, img *core.TenantIconImage) error
	GetTenantIcon(ctx context.Context, tenantID string) (*core.TenantIconImage, error)
	DeleteTenantIcon(ctx context.Context, tenantID string) error
	GetUserByEmail(ctx context.Context, email string) (*core.User, string, error)
	// ListMemberships returns every tenant an account holds a membership in.
	// An account is global, so deciding whether a change to it reaches past
	// the caller's tenant needs all of them; it reads the account's actors
	// and memberships and nothing they own.
	ListMemberships(ctx context.Context, userID string) ([]core.AccountMembership, error)
	// ListAccounts lists the people of every live tenant, one row per
	// membership, ordered by handle and actor, through the same door as
	// ListMemberships. A global admin picks a new tenant's first admins from
	// it, and a handle names one of them only when it is held once.
	ListAccounts(ctx context.Context, q AccountQuery) ([]core.TenantAccount, error)
	// FindSSHKeysByFingerprint returns every live enrolment of a fingerprint,
	// across tenants. An SSH client proves a key before any tenant is known, so
	// this is the one lookup that cannot be scoped; the caller narrows to a
	// single tenant, or refuses, before anything else happens.
	FindSSHKeysByFingerprint(ctx context.Context, fingerprint string) ([]core.SSHKey, error)

	// The five server methods reach the installation's own registry of running
	// processes. A server serves every tenant, so its row belongs to none of
	// them and there is no scope to build with; this is the same door
	// FindSSHKeysByFingerprint goes through, for the neighbouring reason.
	//
	// internal/presence/confinement_test.go names the files that may call
	// them and fails the build anywhere else.

	// RegisterServer records a running process, replacing any earlier row with
	// the same identifier.
	RegisterServer(ctx context.Context, s *core.Server) error
	// HeartbeatServer refreshes a server's last seen instant. A row that is no
	// longer there is not an error: the process is being told it has been
	// forgotten, and it will register again.
	HeartbeatServer(ctx context.Context, serverID string, at time.Time) error
	// DeregisterServer removes a server's row, for a graceful shutdown. A
	// process that ends any other way leaves it, which is what a reader judging
	// staleness exists for.
	DeregisterServer(ctx context.Context, serverID string) error
	// ListServers returns registered servers, keyset-paged like every other
	// listing.
	ListServers(ctx context.Context, page core.Page) ([]core.Server, error)
	// ForgetServersBefore deletes rows unseen since the cutoff, so an
	// installation cycling through identifiers does not accumulate them.
	// Nothing a reader sees depends on it having run.
	ForgetServersBefore(ctx context.Context, cutoff time.Time) (int, error)

	Commit() error
	Rollback() error
}

// AccountQuery selects a page of ListAccounts: the rows after the (handle,
// actor) position, at most Limit of them, narrowed to one lowercased handle
// when Handle is set.
type AccountQuery struct {
	Handle      string
	AfterHandle string
	AfterActor  string
	Limit       int
}

// TenantTx covers domains and membership within one tenant.
type TenantTx interface {
	GetTenant(ctx context.Context) (*core.Tenant, error)
	AddDomain(ctx context.Context, d *core.Domain) error
	ListDomains(ctx context.Context) ([]core.Domain, error)
	RemoveDomain(ctx context.Context, hostname string) error
	// SetDomainShared marks or unmarks one of this tenant's domains as shared.
	SetDomainShared(ctx context.Context, hostname string, shared bool) error
	AddMember(ctx context.Context, m *core.Membership) error
	GetMember(ctx context.Context, actorID string) (*core.Membership, error)
	ListMembers(ctx context.Context) ([]core.Membership, error)
	RemoveMember(ctx context.Context, actorID string) error
}

// ProjectTx covers projects and custom field definitions.
type ProjectTx interface {
	CreateProject(ctx context.Context, p *core.Project) error
	GetProject(ctx context.Context, ref string) (*core.Project, error)
	ListProjects(ctx context.Context, f core.ProjectFilter) ([]core.Project, error)
	UpdateProject(ctx context.Context, p *core.Project) error
	DeleteProject(ctx context.Context, id string) error
	PutProjectIcon(ctx context.Context, img *core.ProjectIconImage) error
	GetProjectIcon(ctx context.Context, projectID string) (*core.ProjectIconImage, error)
	DeleteProjectIcon(ctx context.Context, projectID string) error

	// ListProjectGrants returns a project's grants, with ActorID or Group
	// set and Subject left for the caller to name.
	ListProjectGrants(ctx context.Context, projectID string) ([]core.ProjectGrant, error)
	// GetProjectGrant returns the grant to one subject on a project.
	GetProjectGrant(ctx context.Context, projectID string, subject GrantSubject) (*core.ProjectGrant, error)
	// PutProjectGrant creates or replaces the grant to its subject.
	PutProjectGrant(ctx context.Context, g *core.ProjectGrant) error
	// DeleteProjectGrant removes the grant to one subject on a project,
	// reporting whether there was one.
	DeleteProjectGrant(ctx context.Context, projectID string, subject GrantSubject) (bool, error)
	// ProjectStanding returns the tenant's restricted projects and the roles
	// granted to the actor and to the groups it is in.
	ProjectStanding(ctx context.Context, actorID string) (*ProjectStanding, error)
	// SetSSOGroups replaces the groups a provider named for an actor at
	// sign-in, as lowercased names.
	SetSSOGroups(ctx context.Context, actorID, providerID string, keys []string) error
	// GroupOrigins lists the groups an actor is in by lowercased name, each
	// with where it came from: scim, or sso:<provider id> for a group a
	// provider named at sign-in. A group from both is listed once for each.
	GroupOrigins(ctx context.Context, actorID string) ([]GroupOrigin, error)

	// AddProjectAlias keeps a key a project was renamed from.
	AddProjectAlias(ctx context.Context, key, projectID string) error
	// DeleteProjectAlias drops a kept key, reporting whether there was one.
	DeleteProjectAlias(ctx context.Context, key string) (bool, error)
	// ProjectAliasTarget returns the project a kept key belongs to.
	ProjectAliasTarget(ctx context.Context, key string) (string, error)

	PutFieldDef(ctx context.Context, d *core.FieldDef) error
	ListFieldDefs(ctx context.Context, projectID string) ([]core.FieldDef, error)
	DeleteFieldDef(ctx context.Context, projectID, key string) error
}

// WorkflowTx covers state machine definitions.
type WorkflowTx interface {
	PutWorkflow(ctx context.Context, w *core.Workflow) error
	GetWorkflow(ctx context.Context, key string) (*core.Workflow, error)
	GetWorkflowByID(ctx context.Context, id string) (*core.Workflow, error)
	ListWorkflows(ctx context.Context) ([]core.Workflow, error)
	DeleteWorkflow(ctx context.Context, key string) error
	CountTasksInStates(ctx context.Context, workflowID string, states []string) (map[string]int, error)
}

// TaskTx covers tasks and everything attached to them.
type TaskTx interface {
	CreateTask(ctx context.Context, t *core.Task) error
	GetTask(ctx context.Context, ref core.TaskRef) (*core.Task, error)
	ListTasks(ctx context.Context, f core.TaskFilter) ([]core.Task, error)
	// CountTasks counts what ListTasks would select under f, stopping at
	// limit; the page, its cursor and its ordering are ignored.
	CountTasks(ctx context.Context, f core.TaskFilter, limit int) (int, error)
	// TallyTasks counts what ListTasks would select under f, per project and
	// status; the page, its cursor and its ordering are ignored.
	TallyTasks(ctx context.Context, f core.TaskFilter) ([]core.StateCount, error)
	// SeekTask returns the n-th task, from one, of f's walk from its cursor,
	// without its relations or body, or nil when the walk holds fewer than n.
	SeekTask(ctx context.Context, f core.TaskFilter, n int) (*core.Task, error)
	UpdateTask(ctx context.Context, t *core.Task) error
	DeleteTask(ctx context.Context, id string, hard bool) error
	RestoreTask(ctx context.Context, id string) error
	// MoveTask puts a task into another project under a new number and status.
	MoveTask(ctx context.Context, id, projectID string, seq int64, status string) error
	// AddTaskAlias keeps a number a task had in a project it moved out of, so
	// GetTask still resolves the old reference.
	AddTaskAlias(ctx context.Context, projectID string, seq int64, taskID string) error
	// NextSeq reserves the next per-project task number.
	NextSeq(ctx context.Context, projectID string) (int64, error)
	Children(ctx context.Context, parentID string) ([]core.Task, error)

	AddDependency(ctx context.Context, d *core.Dependency) error
	RemoveDependency(ctx context.Context, taskID, dependsOn string) error
	ListDependencies(ctx context.Context, taskID string) ([]core.Dependency, error)
	// ListDependents returns the edges arriving at a task, the tasks that wait
	// on it, ordered by the waiting task and capped at limit.
	ListDependents(ctx context.Context, taskID string, limit int) ([]core.Dependency, error)
	// DependencyPathExists reports whether following dependencies from one task
	// reaches another, which is how a cycle is detected before it is created.
	DependencyPathExists(ctx context.Context, from, to string) (bool, error)

	PutTag(ctx context.Context, l *core.Tag) error
	ListTags(ctx context.Context) ([]core.Tag, error)
	// ListProjectTags returns the tags scoped to a project or carried by any
	// of its tasks, by name.
	ListProjectTags(ctx context.Context, projectID string) ([]core.Tag, error)
	AttachTag(ctx context.Context, taskID, tagID string) error
	DetachTag(ctx context.Context, taskID, tagID string) error

	CreateComment(ctx context.Context, c *core.Comment) error
	GetComment(ctx context.Context, id string) (*core.Comment, error)
	ListComments(ctx context.Context, taskID string) ([]core.Comment, error)
	UpdateComment(ctx context.Context, c *core.Comment) error
	DeleteComment(ctx context.Context, id string) error
	// AddReaction records an actor's emoji on a comment, reporting whether it
	// was new.
	AddReaction(ctx context.Context, commentID, actorID, emoji string) (bool, error)
	// RemoveReaction removes an actor's emoji on a comment, reporting whether
	// there was one.
	RemoveReaction(ctx context.Context, commentID, actorID, emoji string) (bool, error)
	// ClearReactions removes every reaction on a comment.
	ClearReactions(ctx context.Context, commentID string) error
	// ListReactions returns the reactions on the given comments, oldest first.
	ListReactions(ctx context.Context, commentIDs []string) ([]core.CommentReaction, error)

	PutArtifact(ctx context.Context, a *core.Artifact) error
	ListArtifacts(ctx context.Context, taskID string) ([]core.Artifact, error)

	// StarTask records an actor's star on a task, reporting whether it was new.
	StarTask(ctx context.Context, actorID, taskID string) (bool, error)
	// UnstarTask removes an actor's star, reporting whether there was one.
	UnstarTask(ctx context.Context, actorID, taskID string) (bool, error)
	// SetSnooze writes a task's wake time and who set it, or clears both
	// when until is nil. It touches neither the version nor any other field.
	SetSnooze(ctx context.Context, taskID string, until *time.Time, by string) error
	// ExpiredSnoozes returns live tasks whose wake time has passed.
	ExpiredSnoozes(ctx context.Context, now time.Time, limit int) ([]core.Task, error)
	// WakeSnooze clears a passed snooze only if the task still carries the
	// wake time the caller read, reporting whether it did.
	WakeSnooze(ctx context.Context, taskID string, until time.Time) (bool, error)
	// StarredTasks reports which of the given tasks the actor has starred.
	StarredTasks(ctx context.Context, actorID string, taskIDs []string) (map[string]bool, error)
	// TaskHomes reports the project and reference of each of the given tasks,
	// deleted ones included, keyed by task ID. An unknown ID is left out.
	TaskHomes(ctx context.Context, taskIDs []string) (map[string]TaskHome, error)
}

// TaskHome is where a task lives: its project and its reference there.
type TaskHome struct {
	ProjectID string
	Ref       string
	Level     core.AccessLevel
}

// ViewTx covers each actor's own arrangement of the groups a view draws.
type ViewTx interface {
	// GroupPrefs lists an actor's preferences on one view.
	GroupPrefs(ctx context.Context, actorID, view string) ([]core.GroupPref, error)
	// SaveGroupPref inserts or replaces an actor's preference on one group.
	SaveGroupPref(ctx context.Context, actorID string, p core.GroupPref) error
	// DeleteGroupPrefs removes an actor's preference on one group, or on every
	// group of the view when group is empty, reporting how many it removed.
	DeleteGroupPrefs(ctx context.Context, actorID, view, group string) (int64, error)
}

// Idempotency key states. A row is reserved while its request runs, executed
// once that request's write has committed, and done once its response is kept.
const (
	IdempotencyReserved = "reserved"
	IdempotencyExecuted = "executed"
	IdempotencyDone     = "done"
)

// IdempotencyRecord is one client retry key and what its request answered.
type IdempotencyRecord struct {
	ID          string
	ActorID     string
	Key         string
	Fingerprint string
	State       string
	Status      int
	ContentType string
	Body        []byte
	CreatedAt   time.Time
	// LeaseExpiresAt bounds how long a reserved or executed row counts as
	// still running.
	LeaseExpiresAt time.Time
	// ExpiresAt is when the key stops answering and may be pruned.
	ExpiresAt time.Time
}

// IdempotencyTx covers the keys clients send to retry a write safely.
type IdempotencyTx interface {
	// GetIdempotencyKey returns an actor's row for a key, or not found.
	GetIdempotencyKey(ctx context.Context, actorID, key string) (*IdempotencyRecord, error)
	// CreateIdempotencyKey inserts a row, assigning its identifier when empty.
	// A key the actor already holds is a conflict.
	CreateIdempotencyKey(ctx context.Context, r *IdempotencyRecord) error
	// MarkIdempotencyExecuted moves a reserved row to executed. A row in any
	// other state, or no row, is left alone.
	MarkIdempotencyExecuted(ctx context.Context, id string) error
	// FinishIdempotencyKey writes a row's state, response and expiry.
	FinishIdempotencyKey(ctx context.Context, r *IdempotencyRecord) error
	// DeleteIdempotencyKey removes one row.
	DeleteIdempotencyKey(ctx context.Context, id string) error
	// PruneIdempotencyKeys deletes at most limit rows that expired before the
	// cutoff, oldest expiry first.
	PruneIdempotencyKeys(ctx context.Context, before time.Time, limit int) (int64, error)
	// CountExpiredIdempotencyKeys counts the rows that expired before the cutoff.
	CountExpiredIdempotencyKeys(ctx context.Context, before time.Time) (int, error)
}

// SavedFilterTx covers each actor's named task filters.
type SavedFilterTx interface {
	// SavedFilters lists the filters an actor owns and the ones shared with
	// the tenant, at most MaxListedFilters of them.
	SavedFilters(ctx context.Context, actorID string) ([]core.SavedFilter, error)
	// CreateSavedFilter inserts a filter, assigning its identifier.
	CreateSavedFilter(ctx context.Context, f *core.SavedFilter) error
	// UpdateSavedFilter writes a filter's name, expression, view, sort,
	// sharing and position.
	UpdateSavedFilter(ctx context.Context, f core.SavedFilter) error
	// DeleteSavedFilter removes a filter, reporting how many rows it removed.
	DeleteSavedFilter(ctx context.Context, id string) (int64, error)
}

// MaxListedFilters bounds one SavedFilters read: a reader's own, at most
// core.MaxSavedFilters, and the tenant's shared ones.
const MaxListedFilters = 2000

// DAVTx covers app passwords and the CalDAV sync tokens answered for them.
type DAVTx interface {
	// CreateDAVPassword stores what an app password exposes, beside the
	// api_tokens row whose identifier is p.ID.
	CreateDAVPassword(ctx context.Context, p *core.DAVPassword) error
	// GetDAVPassword returns the settings of the app password behind a token.
	GetDAVPassword(ctx context.Context, tokenID string) (*core.DAVPassword, error)
	// ListDAVPasswords returns an actor's app password settings, oldest first.
	// Revocation, expiry and last use are the tokens', read separately.
	ListDAVPasswords(ctx context.Context, actorID string) ([]core.DAVPassword, error)
	// GetDAVSyncState returns the snapshot a sync token names.
	GetDAVSyncState(ctx context.Context, tokenID, collection, setHash string) (*DAVSyncState, error)
	// PutDAVSyncState stores a snapshot, replacing the one of the same set.
	PutDAVSyncState(ctx context.Context, s *DAVSyncState) error
	// PruneDAVSyncStates removes an app password's snapshots of a collection
	// seen before the given instant, except the keep most recently seen.
	PruneDAVSyncStates(ctx context.Context, tokenID, collection string, keep int, before time.Time) (int64, error)
	// InvalidateDAVSyncStates spends the "nothing changed" short cut of every
	// snapshot an actor's app passwords hold, so the next sync lists again.
	InvalidateDAVSyncStates(ctx context.Context, actorID string) error

	// CreateDAVObject records the UID and resource name a client gave a task
	// it created. A UID or a name already in the tenant is a conflict.
	CreateDAVObject(ctx context.Context, o *DAVObjectName) error
	// GetDAVObjectByName and GetDAVObjectByUID find a client-created task.
	GetDAVObjectByName(ctx context.Context, name string) (*DAVObjectName, error)
	GetDAVObjectByUID(ctx context.Context, uid string) (*DAVObjectName, error)
	// ListDAVObjects returns the client names of those of the tasks that have one.
	ListDAVObjects(ctx context.Context, taskIDs []string) ([]DAVObjectName, error)
	// GetDAVProps returns what is kept for an actor, by task, for those of
	// the tasks that have any.
	GetDAVProps(ctx context.Context, actorID string, taskIDs []string) (map[string]string, error)
	// PutDAVProps replaces what is kept for an actor and a task; empty props
	// removes it.
	PutDAVProps(ctx context.Context, actorID, taskID, props string, at time.Time) error
}

// DAVObjectName is a client's UID and resource name for a task it created
// over CalDAV.
type DAVObjectName struct {
	TaskID    string
	UID       string
	Name      string
	CreatedAt time.Time
}

// DAVSyncState is one snapshot a CalDAV sync token stands for. It is a cache
// of what was answered, not domain state, so writing it is never audited.
type DAVSyncState struct {
	TokenID    string
	ActorID    string
	Collection string
	// SetHash names the set of members, and is the sync token.
	SetHash string
	// Members are the names and entity tags the collection held.
	Members []core.DAVMember
	// EventSeq is the tenant's latest event sequence when it was taken, and
	// EventMark the count of events in the span below it that the short cut
	// compares, so a write committing out of sequence order is not missed.
	EventSeq  int64
	EventMark int64
	// Config names what else the rendering depended on.
	Config string
	// ValidUntil is the first moment the set could change with no event: a
	// finished task ageing out of the window, or a snooze passing.
	ValidUntil time.Time
	SeenAt     time.Time
}

// CalendarTx covers each actor's calendar feed.
type CalendarTx interface {
	// CreateCalendarFeed stores a feed and the hash of its secret.
	CreateCalendarFeed(ctx context.Context, f *core.CalendarFeed, tokenHash string) error
	// LiveCalendarFeed returns an actor's unrevoked feed.
	LiveCalendarFeed(ctx context.Context, actorID string) (*core.CalendarFeed, error)
	// CalendarFeedByHash returns the unrevoked feed behind a secret's hash.
	CalendarFeedByHash(ctx context.Context, tokenHash string) (*core.CalendarFeed, error)
	// SetCalendarFeedFilter replaces a live feed's filter.
	SetCalendarFeedFilter(ctx context.Context, id, filter string) error
	// RevokeCalendarFeed marks a live feed unusable from the given instant.
	RevokeCalendarFeed(ctx context.Context, id string, at time.Time) error
}

// InviteTx covers invite links. Every lookup returns the row whatever its
// state, so the service alone decides what a used or expired invite answers.
type InviteTx interface {
	// CreateInvite stores an invite and the hash of its secret.
	CreateInvite(ctx context.Context, inv *core.Invite, tokenHash string) error
	// GetInvite returns an invite by identifier.
	GetInvite(ctx context.Context, id string) (*core.Invite, error)
	// InviteByHash returns the invite behind a secret's hash and the stored hash.
	InviteByHash(ctx context.Context, tokenHash string) (*core.Invite, string, error)
	// PendingInviteFor returns a user's unaccepted, unrevoked invite.
	PendingInviteFor(ctx context.Context, userID string) (*core.Invite, error)
	// ListPendingInvites returns the unaccepted, unrevoked invites, oldest
	// first, at most core.MaxPageLimit of them.
	ListPendingInvites(ctx context.Context) ([]core.Invite, error)
	// AcceptInvite marks a pending invite used from the given instant.
	AcceptInvite(ctx context.Context, id string, at time.Time) error
	// RevokeInvite marks a pending invite unusable from the given instant.
	RevokeInvite(ctx context.Context, id string, at time.Time) error
}

// InboxTx covers each actor's inbox. Every method but CreateInboxItem and
// InboxMutesOf is confined to the one recipient it names.
type InboxTx interface {
	// CreateInboxItem inserts an item, filling its identifier when empty.
	CreateInboxItem(ctx context.Context, item *core.InboxItem) error
	// ListInbox returns one page of a recipient's items, newest first.
	ListInbox(ctx context.Context, recipientID string, f core.InboxFilter) ([]core.InboxItem, error)
	// CountUnreadInbox counts a recipient's unread items.
	CountUnreadInbox(ctx context.Context, recipientID string, hidden []string, ceilings *core.LevelCeilings, sight *core.Sight) (int, error)
	// GetInboxItem returns one of a recipient's items.
	GetInboxItem(ctx context.Context, recipientID, id string) (*core.InboxItem, error)
	// SetInboxRead sets or clears when an item was read, reporting whether
	// the row changed.
	SetInboxRead(ctx context.Context, recipientID, id string, at *time.Time) (bool, error)
	// ReadAllInbox marks every unread item of a recipient read, reporting
	// how many it marked.
	ReadAllInbox(ctx context.Context, recipientID string, at time.Time) (int64, error)
	// InboxMutesOf returns the kinds each of the given actors muted.
	InboxMutesOf(ctx context.Context, actorIDs []string) (map[string][]core.InboxKind, error)
	// SetInboxMutes replaces the kinds an actor muted.
	SetInboxMutes(ctx context.Context, actorID string, kinds []core.InboxKind) error
	// TaskStarrers lists the actors who starred a task.
	TaskStarrers(ctx context.Context, taskID string) ([]string, error)
}

// InboxChannelTx covers each person's own notification channels and their
// delivery queue, which the webhook dispatcher drains beside its own.
type InboxChannelTx interface {
	CreateInboxChannel(ctx context.Context, c *core.InboxChannel) error
	UpdateInboxChannel(ctx context.Context, c *core.InboxChannel) error
	GetInboxChannel(ctx context.Context, id string) (*core.InboxChannel, error)
	// ListInboxChannels returns the channels of the given actors, by name.
	ListInboxChannels(ctx context.Context, actorIDs []string) ([]core.InboxChannel, error)
	DeleteInboxChannel(ctx context.Context, id string) error

	EnqueueChannelDelivery(ctx context.Context, d *core.ChannelDelivery) error
	// ClaimChannelDeliveries locks due deliveries, as ClaimDeliveries does.
	ClaimChannelDeliveries(ctx context.Context, owner string, now, until time.Time, limit int) ([]core.ChannelDelivery, error)
	MarkChannelDelivered(ctx context.Context, id string, statusCode int, at time.Time) error
	MarkChannelFailed(ctx context.Context, id string, statusCode int, errMsg string, nextAttempt time.Time, terminal bool) error
	GetChannelDelivery(ctx context.Context, id string) (*core.ChannelDelivery, error)
	// ListChannelDeliveries returns a page of one channel's deliveries, newest first.
	ListChannelDeliveries(ctx context.Context, f core.ChannelDeliveryFilter) ([]core.ChannelDelivery, error)
}

// TemplateTx covers task templates.
type TemplateTx interface {
	CreateTemplate(ctx context.Context, t *core.TaskTemplate) error
	// GetTemplate reads a template by identifier or, ignoring case, name.
	GetTemplate(ctx context.Context, ref string) (*core.TaskTemplate, error)
	ListTemplates(ctx context.Context, f TemplateQuery) ([]core.TaskTemplate, error)
	UpdateTemplate(ctx context.Context, t *core.TaskTemplate) error
	DeleteTemplate(ctx context.Context, id string) error
}

// TemplateQuery narrows a template listing. A ProjectID keeps that project's
// templates and the tenant-wide ones.
type TemplateQuery struct {
	ProjectID string
	Page      core.Page
	// HiddenProjectIDs are projects whose templates the reader may not see.
	HiddenProjectIDs []string
}

// ClaimTx covers the work queue.
type ClaimTx interface {
	// ClaimTask is a conditional update that succeeds only if the task is
	// unclaimed or its lease has expired. It reports whether it claimed.
	ClaimTask(ctx context.Context, in ClaimRow) (bool, error)
	// ClaimNextTask claims the highest-priority eligible unblocked task.
	ClaimNextTask(ctx context.Context, in ClaimNextRow) (string, bool, error)
	// RenewLease extends a lease only if the token still matches.
	RenewLease(ctx context.Context, taskID, token string, until time.Time) (bool, error)
	// ReleaseLease clears a claim only if the token still matches.
	ReleaseLease(ctx context.Context, taskID, token string) (bool, error)
	// ExpiredLeases returns tasks whose lease has passed, for the sweeper.
	ExpiredLeases(ctx context.Context, now time.Time, limit int) ([]core.Task, error)
	// ClearClaim drops an expired claim and records that it expired. It
	// reports false when the row no longer carries the lapsed lease it was
	// asked to clear, which is a task another worker has legitimately taken
	// since, not a missing task.
	ClearClaim(ctx context.Context, in ExpireClaimRow) (bool, error)
	// ForceReclaim ends a live lease without its token, for an administrator
	// overriding the holder. It reports false, having written nothing, when
	// the row no longer carries the live lease the caller read: the holder it
	// names has changed, or the lease has gone. Only the lease columns move,
	// so a forced reclaim can never change a task's status.
	ForceReclaim(ctx context.Context, in ForceReclaimRow) (bool, error)
}

// ForceReclaimRow is the input to an administrative reclaim. HolderID is the
// holder the caller read, and is re-asserted inside the statement: without it
// the update is keyed on the row identifier alone and two administrators
// forcing at once, or one forcing a lease that was released and taken again
// in between, would both be told they had taken the lease the caller saw.
type ForceReclaimRow struct {
	TaskID   string
	HolderID string
	At       time.Time
}

// ExpireClaimRow is the input to clearing a lapsed claim. The holder and the
// instant travel with it rather than being read from the store clock, so the
// evidence a sweep leaves carries the sweep's own time.
type ExpireClaimRow struct {
	TaskID   string
	HolderID string
	At       time.Time
}

// ClaimRow is the input to a conditional claim.
type ClaimRow struct {
	TaskID     string
	ActorID    string
	Now        time.Time
	Until      time.Time
	LeaseToken string
}

// ClaimNextRow selects which task to claim.
type ClaimNextRow struct {
	ProjectIDs []string
	// HiddenProjectIDs are projects the claimer may not claim from.
	HiddenProjectIDs []string
	// Ceilings leave out tasks above the claimer's access level ceiling.
	Ceilings *core.LevelCeilings
	// Sight leaves out tasks the claimer's visibility modes keep from it.
	Sight    *core.Sight
	Tags     []string
	Statuses []string
	// Terminal names the finished states of every workflow a judged row may
	// belong to. A dependency may live in any project under any workflow, so
	// the query resolves each row's own workflow rather than matching a state
	// name against a union.
	Terminal   []WorkflowTerminal
	ActorID    string
	Now        time.Time
	Until      time.Time
	LeaseToken string
}

// WorkflowTerminal pairs a workflow with the states that finish work under it.
// Terminal is a property of a workflow, not of a state name: the same name may
// finish work in one workflow and be a waypoint in another.
type WorkflowTerminal struct {
	WorkflowID string
	States     []string
}

// AuthTx covers actors, users, sessions and tokens.
type AuthTx interface {
	CreateActor(ctx context.Context, a *core.Actor) error
	GetActor(ctx context.Context, id string) (*core.Actor, error)
	// AppendAccountLog records one change to an account, in the transaction
	// that makes the change. The table is global, like users.
	AppendAccountLog(ctx context.Context, e *core.AccountLogEntry) error
	// ListAccountLog returns one account's log, keyset paginated on seq.
	ListAccountLog(ctx context.Context, userID string, page core.Page) ([]core.AccountLogEntry, error)
	// UpdateActor writes an actor's display name and disabled state.
	UpdateActor(ctx context.Context, a *core.Actor) error
	// SetActorOwner writes the person who owns an agent; empty clears it.
	SetActorOwner(ctx context.Context, actorID, ownerID string) error
	// SetActorHandle writes an actor's handle, which the caller has checked
	// is free.
	SetActorHandle(ctx context.Context, actorID, handle string) error
	// CountOwnedAgents counts the agents a person owns.
	CountOwnedAgents(ctx context.Context, ownerID string) (int, error)
	// GetActorByUser returns this tenant's actor for an account.
	GetActorByUser(ctx context.Context, userID string) (*core.Actor, error)
	GetActorByHandle(ctx context.Context, handle string) (*core.Actor, error)
	ListActors(ctx context.Context, page core.Page) ([]core.Actor, error)
	// PutActorAvatar stores an actor's picture, replacing any it had, and
	// sets its digest on the actor.
	PutActorAvatar(ctx context.Context, img *core.AvatarImage) error
	// GetActorAvatar reads an actor's picture.
	GetActorAvatar(ctx context.Context, actorID string) (*core.AvatarImage, error)
	// DeleteActorAvatar removes an actor's picture, if it has one, and clears
	// its digest on the actor.
	DeleteActorAvatar(ctx context.Context, actorID string) error

	CreateUser(ctx context.Context, u *core.User, passwordHash string) error
	GetUser(ctx context.Context, id string) (*core.User, error)
	ListUsers(ctx context.Context, page core.Page) ([]core.User, error)
	UpdateUser(ctx context.Context, u *core.User, passwordHash string) error
	SetUserGlobalAdmin(ctx context.Context, userID string, on bool) error
	DeleteUser(ctx context.Context, id string) error

	// CreateSession stores a session token hash for an actor, with how the
	// sign-in that minted it went. Its created_at is origin.SignedInAt when
	// set.
	CreateSession(ctx context.Context, actorID, tokenHash string, expiresAt time.Time, origin core.SessionOrigin) error
	// GetSessionOrigin returns how the session behind a hash was minted,
	// SignedInAt being its created_at.
	GetSessionOrigin(ctx context.Context, tokenHash string) (core.SessionOrigin, error)
	// DeleteActorSessions ends every session an actor holds, so removing or
	// disabling a user takes effect immediately rather than at expiry.
	DeleteActorSessions(ctx context.Context, actorID string) (int64, error)
	// ListActorSessions returns a page of an actor's sessions that expire
	// after now, each with its token hash so the caller can tell which one
	// was presented.
	ListActorSessions(ctx context.Context, actorID string, now time.Time, page core.Page) ([]SessionRecord, error)
	// DeleteActorSession removes one of an actor's sessions by identifier. A
	// session of another actor, or none, is not found.
	DeleteActorSession(ctx context.Context, actorID, id string) error
	GetSessionByHash(ctx context.Context, tokenHash string) (actorID string, expiresAt time.Time, err error)
	// GetSessionLastSeen returns when the session behind a hash last
	// authenticated a request, its sign-in time when it never has since.
	GetSessionLastSeen(ctx context.Context, tokenHash string) (time.Time, error)
	// TouchSession records that the session behind a hash authenticated a
	// request at the given time and, when expiresAt is not zero, moves its
	// expiry there.
	TouchSession(ctx context.Context, tokenHash string, at, expiresAt time.Time) error
	DeleteSession(ctx context.Context, tokenHash string) error
	DeleteExpiredSessions(ctx context.Context, now time.Time) (int64, error)

	CreateToken(ctx context.Context, t *core.APIToken, tokenHash string) error
	GetTokenByHash(ctx context.Context, tokenHash string) (*core.APIToken, error)
	// GetToken returns one token of this tenant by identifier, so a caller
	// that is about to change it can record whose it was.
	GetToken(ctx context.Context, id string) (*core.APIToken, error)
	// ListLiveTokensByName returns the unrevoked tokens of this tenant
	// carrying the name, at most one per actor, so a token can be addressed
	// the way people remember it.
	ListLiveTokensByName(ctx context.Context, name string) ([]core.APIToken, error)
	ListTokens(ctx context.Context, actorID string) ([]core.APIToken, error)
	// TokenNameInUse reports whether an unrevoked token of the actor already
	// carries the given name. Revoked names are free again, which is the same
	// window the unique index enforces.
	TokenNameInUse(ctx context.Context, actorID, name string) (bool, error)
	RevokeToken(ctx context.Context, id string, at time.Time) error
	// RevokeActorTokens revokes every token an actor holds, ending a rotated
	// token's grace window as well.
	RevokeActorTokens(ctx context.Context, actorID string, at time.Time) (int64, error)
	TouchToken(ctx context.Context, id string, at time.Time) error

	CreateSSHKey(ctx context.Context, k *core.SSHKey) error
	GetSSHKey(ctx context.Context, id string) (*core.SSHKey, error)
	ListSSHKeys(ctx context.Context, actorID string) ([]core.SSHKey, error)
	RevokeSSHKey(ctx context.Context, id string, at time.Time) error
	TouchSSHKey(ctx context.Context, id string, at time.Time) error
	// GetSSHKeyByFingerprint returns this tenant's enrolment of a fingerprint,
	// revoked or not, so a sign-in can say which of the two it was.
	GetSSHKeyByFingerprint(ctx context.Context, fingerprint string) (*core.SSHKey, error)
	// ClaimSSHKeyUse records a use of the key at the instant given, provided
	// its last use is older than issued, and reports whether it did. It is the
	// compare-and-swap that makes a sign-in challenge single use per key
	// across every process sharing the database.
	ClaimSSHKeyUse(ctx context.Context, id string, issued, at time.Time) (bool, error)
}

// TimePrefsTx covers a person's own date format and timezone, which sit on
// the global users row for the reason TOTPTx gives: one person, one setting,
// in every tenant.
type TimePrefsTx interface {
	// UserTimePrefs returns a user's choice; a caller with no users row is a
	// not-found error.
	UserTimePrefs(ctx context.Context, userID string) (core.TimePrefs, error)
	// SetUserTimePrefs replaces a user's choice.
	SetUserTimePrefs(ctx context.Context, userID string, p core.TimePrefs) error
}

// TOTPTx covers the enrolled second factor and its recovery codes.
//
// Both tables key on users(id) and carry no tenant column, for the reason
// internal/store/sql names them in the unscoped allow-list: a second factor is
// part of a credential set, and tix keeps one credential set per human rather
// than one per tenant actor. They sit on the tenant-scoped transaction anyway,
// beside the user rows they hang off, because every caller already holds one
// and a second door into the store would be a door with no scope on it.
type TOTPTx interface {
	// GetUserTOTP returns the enrolment, confirmed or not. An absent
	// enrolment is a not-found error, like every other single-row read.
	GetUserTOTP(ctx context.Context, userID string) (*core.UserTOTP, error)
	// PutUserTOTP writes an enrolment, replacing any the user already holds.
	// Re-enrolment is a replacement rather than a second row: the primary key
	// is the user, and the previous secret has to stop being accepted.
	PutUserTOTP(ctx context.Context, e *core.UserTOTP) error
	// SaveUserTOTPAttempt writes back the verification state a code attempt
	// left: the high-water step, the consecutive failure count and the lock.
	// It is separate from PutUserTOTP because it runs on the failure path,
	// where nothing else about the enrolment may move.
	SaveUserTOTPAttempt(ctx context.Context, userID string, a core.UserTOTP) error
	// ConfirmUserTOTP marks an enrolment proved. Until it runs the enrolment
	// satisfies no requirement to hold a second factor.
	ConfirmUserTOTP(ctx context.Context, userID string, at time.Time) error
	// DeleteUserTOTP removes an enrolment. The recovery codes beside it are
	// not cascaded, because their foreign key is on users rather than on this
	// row; a caller clearing an enrolment deletes both.
	DeleteUserTOTP(ctx context.Context, userID string) error
	// CountConfirmedTOTP counts confirmed enrolments across the installation,
	// because the key that opens them is installation-wide.
	CountConfirmedTOTP(ctx context.Context) (int, error)

	// ReplaceRecoveryCodes drops every code the user holds, spent or not, and
	// writes the given set. Regeneration invalidates what was issued before.
	ReplaceRecoveryCodes(ctx context.Context, userID string, codes []core.RecoveryCode) error
	// ListRecoveryCodes returns the user's codes, spent ones included, oldest
	// first. A spent code is kept so an audit entry can name which one.
	ListRecoveryCodes(ctx context.Context, userID string) ([]core.RecoveryCode, error)
	// SpendRecoveryCode marks one code used. It reports false, having written
	// nothing, when the code was already spent, so two attempts racing on one
	// code cannot both be told they spent it.
	SpendRecoveryCode(ctx context.Context, id string, at time.Time) (bool, error)
	// DeleteRecoveryCodes removes every code a user holds.
	DeleteRecoveryCodes(ctx context.Context, userID string) (int64, error)
}

// EventTx covers the outbox, the audit log and retention.
type EventTx interface {
	// AppendEvent writes to the outbox. It runs in the same transaction as the
	// rows it describes, which is what makes events durable without a server.
	AppendEvent(ctx context.Context, e *core.Event) error
	ReadEvents(ctx context.Context, sinceSeq int64, limit int) ([]core.Event, error)
	LatestEventSeq(ctx context.Context) (int64, error)
	// CountEventsAfter counts this tenant's events with a sequence number
	// above afterSeq.
	CountEventsAfter(ctx context.Context, afterSeq int64) (int64, error)

	AppendAudit(ctx context.Context, e *core.AuditEntry) error
	ListAudit(ctx context.Context, f core.AuditFilter) ([]core.AuditEntry, error)
	// ListAuditValues lists the distinct non-empty values of one audit column,
	// actor_id or via_token, over the entries outside the hidden projects,
	// sorted and at most limit of them.
	ListAuditValues(ctx context.Context, column string, hiddenProjectIDs []string, ceilings *core.LevelCeilings, sight *core.Sight, limit int) ([]string, error)

	// ListFeatureOverrides returns the tenant's feature flag overrides, by
	// name, including any for a flag the code no longer declares.
	ListFeatureOverrides(ctx context.Context) ([]core.FeatureOverride, error)
	// PutFeatureOverride creates or replaces the tenant's override of a flag.
	PutFeatureOverride(ctx context.Context, o *core.FeatureOverride) error
	// DeleteFeatureOverride removes the tenant's override of a flag,
	// reporting whether there was one.
	DeleteFeatureOverride(ctx context.Context, name core.Feature) (bool, error)

	GetRetention(ctx context.Context) (*core.RetentionPolicy, error)
	PutRetention(ctx context.Context, p *core.RetentionPolicy) error
	PruneEvents(ctx context.Context, before time.Time, floorSeq int64, limit int) (int64, error)
	PruneAudit(ctx context.Context, before time.Time, limit int) (int64, error)
	PruneDeliveries(ctx context.Context, before time.Time, limit int) (int64, error)
}

// HousekeepingTx covers the housekeeping policy and the tasks it acts on.
// Every statement that acts is conditional on what selected the row, so a
// second worker that selected the same task affects nothing.
type HousekeepingTx interface {
	// HousekeepingPolicies returns every stored level; the tenant default is
	// the one with no project.
	HousekeepingPolicies(ctx context.Context) ([]core.HousekeepingPolicy, error)
	// PutHousekeepingPolicy stores one level, removing a project row whose
	// every rule inherits.
	PutHousekeepingPolicy(ctx context.Context, p *core.HousekeepingPolicy) error
	// FinishedTasks returns live tasks of a project in one of the statuses,
	// completed before the cutoff and with no live child, oldest first.
	FinishedTasks(ctx context.Context, q FinishedQuery, limit int) ([]core.Task, error)
	CountFinishedTasks(ctx context.Context, q FinishedQuery) (int, error)
	// TrashFinished soft deletes one task if it still matches the query.
	TrashFinished(ctx context.Context, taskID string, q FinishedQuery) (bool, error)
	// ExpiredTrash returns tasks of a project soft deleted before the
	// cutoff, oldest first.
	ExpiredTrash(ctx context.Context, projectID string, before time.Time, limit int) ([]core.Task, error)
	CountExpiredTrash(ctx context.Context, projectID string, before time.Time) (int, error)
	// TrashedChildren returns a task's children soft deleted before the
	// cutoff, or at any time when the cutoff is zero.
	TrashedChildren(ctx context.Context, parentID string, before time.Time) ([]core.Task, error)
	// PurgeTrashed permanently deletes one task if it is still in the trash
	// and was deleted before the cutoff, or at any time when it is zero.
	PurgeTrashed(ctx context.Context, taskID string, before time.Time) (bool, error)
}

// FinishedQuery selects the finished tasks one housekeeping rule covers.
type FinishedQuery struct {
	ProjectID string
	Statuses  []string
	Before    time.Time
}

// WebhookTx covers delivery endpoints and their queue.
type WebhookTx interface {
	PutWebhook(ctx context.Context, e *core.WebhookEndpoint) error
	GetWebhook(ctx context.Context, id string) (*core.WebhookEndpoint, error)
	ListWebhooks(ctx context.Context) ([]core.WebhookEndpoint, error)
	DeleteWebhook(ctx context.Context, id string) error
	// SealStoredSecrets seals the webhook and channel signing secrets this
	// tenant still stores in plaintext, returning how many. A store given no
	// sealer seals nothing.
	SealStoredSecrets(ctx context.Context) (int, error)

	EnqueueDelivery(ctx context.Context, d *core.WebhookDelivery) error
	// ClaimDeliveries locks pending deliveries so concurrent processes do not
	// double-deliver.
	ClaimDeliveries(ctx context.Context, owner string, now, until time.Time, limit int) ([]core.WebhookDelivery, error)
	MarkDelivered(ctx context.Context, id string, statusCode int, at time.Time) error
	MarkFailed(ctx context.Context, id string, statusCode int, errMsg string, nextAttempt time.Time, terminal bool) error
	GetDelivery(ctx context.Context, id string) (*core.WebhookDelivery, error)
	ListDeliveries(ctx context.Context, f core.DeliveryFilter) ([]core.WebhookDelivery, error)
}

// SyncTx covers external import bookkeeping.
type SyncTx interface {
	PutSyncSource(ctx context.Context, s *core.SyncSource) error
	GetSyncSource(ctx context.Context, id string) (*core.SyncSource, error)
	ListSyncSources(ctx context.Context) ([]core.SyncSource, error)
	DeleteSyncSource(ctx context.Context, id string) error

	PutExternalRef(ctx context.Context, r *core.ExternalRef) error
	GetExternalRef(ctx context.Context, system, externalID, entityType string) (*core.ExternalRef, error)
	ListExternalRefs(ctx context.Context, system string) ([]core.ExternalRef, error)
}

// StatsTx covers the aggregates behind a statistics read.
type StatsTx interface {
	// TaskStats answers one statistics read with the smallest set of rows the
	// figures can be derived from.
	TaskStats(ctx context.Context, q StatsQuery) (*StatsRows, error)
	// WorkCounts totals what this tenant holds, as counts rather than rows. A
	// status report wants the size of the thing, and listing a tenant's tasks
	// to learn how many there are would make the cheapest question in the
	// product the most expensive.
	//
	// now decides which claims are still claims: a lease past its expiry reads
	// as unclaimed whether or not the sweeper has been, which is the same
	// judgement Task.ClaimedAtTime makes on a single row.
	WorkCounts(ctx context.Context, now time.Time) (WorkCounts, error)
	// CountTrashed counts the soft-deleted tasks, in one project when
	// projectID is set.
	CountTrashed(ctx context.Context, projectID string, hidden []string, ceilings *core.LevelCeilings, sight *core.Sight) (int, error)
	// NumberingBehind lists the projects, by key, whose task number counter
	// reads below the highest number one of their tasks holds.
	NumberingBehind(ctx context.Context) ([]core.NumberingLag, error)
}

// WorkCounts totals one tenant's work.
type WorkCounts struct {
	Projects int
	Tasks    int
	Claimed  int
	// LeasesExpiredUnswept are claims past their expiry that the sweeper has
	// not cleared yet. They already read as unclaimed; the figure says how far
	// behind the sweeper is.
	LeasesExpiredUnswept int
	WebhooksPending      int
	WebhooksFailed       int
}

// StatsQuery bounds one statistics read. Statuses is supplied by the caller
// because which statuses exist is a workflow question, and the store does not
// answer workflow questions.
type StatsQuery struct {
	ProjectID string
	// HiddenProjectIDs are projects the reader may not see, left out.
	HiddenProjectIDs []string
	// Ceilings leave out tasks above the reader's access level ceiling.
	Ceilings *core.LevelCeilings
	// Sight leaves out tasks the reader's visibility modes keep from it.
	Sight    *core.Sight
	Since    time.Time
	Until    time.Time
	Statuses []string
	Oldest   int
}

// CompletedTask is one task that reached a terminal state inside the window.
// ActorID is empty when the transition that terminated it is no longer in the
// audit trail, because the tasks table records when a task was completed and
// never by whom.
type CompletedTask struct {
	TaskID      string
	ProjectID   string
	ActorID     string
	CreatedAt   time.Time
	CompletedAt time.Time
}

// StatsRows are the raw aggregates a statistics read is derived from. Soft
// deleted tasks are absent from every field.
type StatsRows struct {
	Completed    []CompletedTask
	Created      int
	StatusCounts map[string]int
	Oldest       []core.Task
}

// SessionRecord is a stored session as a listing reads it: what a person may
// see of it, and the token hash that never leaves the service.
type SessionRecord struct {
	core.SessionInfo
	TokenHash string
}

// SSOTx covers the tenant's single sign-on providers and the identities linked
// through them.
type SSOTx interface {
	// ListSSOProviders returns the tenant's providers, its opt-ins to
	// instance providers among them, each filled from its instance provider.
	ListSSOProviders(ctx context.Context) ([]core.SSOProvider, error)
	// GetSSOProvider finds a provider by identifier or key.
	GetSSOProvider(ctx context.Context, ref string) (*core.SSOProvider, error)
	CreateSSOProvider(ctx context.Context, p *core.SSOProvider) error
	UpdateSSOProvider(ctx context.Context, p *core.SSOProvider) error
	// RecordSSOProviderRefresh rewrites a provider's settings after a read of
	// its IdP metadata without touching updated_at.
	RecordSSOProviderRefresh(ctx context.Context, p *core.SSOProvider) error
	DeleteSSOProvider(ctx context.Context, id string) error
	GetUserIdentity(ctx context.Context, providerID, subject string) (*core.UserIdentity, error)
	// GetUserIdentityByUser finds the identity a provider links to a user.
	GetUserIdentityByUser(ctx context.Context, providerID, userID string) (*core.UserIdentity, error)
	CreateUserIdentity(ctx context.Context, i *core.UserIdentity) error
	// TouchUserIdentity records a sign-in and the email it reported.
	TouchUserIdentity(ctx context.Context, id, email string, at time.Time) error
	// ConsumeSSOAssertion records a SAML assertion id as used until
	// expiresAt, after deleting the tenant's rows that expired before now. An
	// id already recorded for the provider is a conflict.
	ConsumeSSOAssertion(ctx context.Context, providerID, assertionID string, expiresAt, now time.Time) error
	// CreateSSOHandoff records the code an app sign-in hands the app, after
	// deleting the tenant's rows that expired before now.
	CreateSSOHandoff(ctx context.Context, h *SSOHandoff, now time.Time) error
	// TakeSSOHandoff deletes and returns the code whose hash is codeHash,
	// after deleting the tenant's rows that expired before now. A code that
	// is unknown, already taken or expired at now is not found; of two takes
	// of one code, only one finds it.
	TakeSSOHandoff(ctx context.Context, codeHash string, now time.Time) (*SSOHandoff, error)

	// ListInstanceSSOProviders returns the installation's instance
	// providers, by key. The table belongs to no tenant.
	ListInstanceSSOProviders(ctx context.Context) ([]core.InstanceSSOProvider, error)
	// GetInstanceSSOProvider finds an instance provider by identifier or key.
	GetInstanceSSOProvider(ctx context.Context, ref string) (*core.InstanceSSOProvider, error)
	CreateInstanceSSOProvider(ctx context.Context, i *core.InstanceSSOProvider) error
	UpdateInstanceSSOProvider(ctx context.Context, i *core.InstanceSSOProvider) error
	DeleteInstanceSSOProvider(ctx context.Context, id string) error
	// GetSSOOptIn returns the tenant's provider row opted in to an instance
	// provider, not found when the tenant has not opted in.
	GetSSOOptIn(ctx context.Context, instanceID string) (*core.SSOProvider, error)

	// MemberRoleSource returns what set a member's role, empty by hand, and
	// the role it held before a mapping took it over.
	MemberRoleSource(ctx context.Context, actorID string) (string, core.Role, error)
	// SetMemberRoleSource records what set a member's role; an empty source
	// clears the base too.
	SetMemberRoleSource(ctx context.Context, actorID, source string, base core.Role) error
	// SourcedMembers lists the members whose role or ceiling source is source.
	SourcedMembers(ctx context.Context, source string) ([]SourcedMember, error)
	// ActorGrantsFrom returns the direct grants to an actor source wrote.
	ActorGrantsFrom(ctx context.Context, actorID, source string) ([]core.ProjectGrant, error)
	// DeleteGrantsFrom removes every grant source wrote, counting them.
	DeleteGrantsFrom(ctx context.Context, source string) (int, error)
}

// SourcedMember is a member some of whose standing a mapping wrote.
type SourcedMember struct {
	ActorID       string
	Role          core.Role
	RoleSource    string
	RoleBase      core.Role
	CeilingSource string
}

// skipInstanceGroups is the context key WithoutInstanceGroups sets.
type skipInstanceGroups struct{}

// WithoutInstanceGroups asks the store to leave out, when it reads the groups
// an actor is in, those an instance provider recorded. The service asks it of
// a tenant with the instance-sso flag off.
func WithoutInstanceGroups(ctx context.Context) context.Context {
	return context.WithValue(ctx, skipInstanceGroups{}, true)
}

// InstanceGroupsSkipped reports whether WithoutInstanceGroups was asked.
func InstanceGroupsSkipped(ctx context.Context) bool {
	v, _ := ctx.Value(skipInstanceGroups{}).(bool)
	return v
}

// SSOHandoff is the one-time code an app sign-in through a provider handed
// the app, as the store holds it: hashed, bound to the PKCE challenge, the
// account and the provider.
type SSOHandoff struct {
	ID            string
	ProviderID    string
	CodeHash      string
	CodeChallenge string
	UserID        string
	// Method is the session's sign-in method, sso:KEY.
	Method string
	// SecondFactor reports that a second factor was passed in the browser,
	// or vouched for by the provider.
	SecondFactor bool
	ExpiresAt    time.Time
}

// PairingTx covers the one-time codes the tix mobile app scans to connect.
type PairingTx interface {
	// CreatePairing records a pairing, after deleting the tenant's rows that
	// expired before now.
	CreatePairing(ctx context.Context, p *Pairing, now time.Time) error
	// GetPairing returns the unexpired pairing whose code hashes to codeHash.
	// One that is unknown, taken or expired at now is not found.
	GetPairing(ctx context.Context, codeHash string, now time.Time) (*Pairing, error)
	// TakePairing deletes and returns the unexpired pairing whose code hashes
	// to codeHash, after deleting the tenant's expired rows. Of two takes of
	// one code, only one finds it.
	TakePairing(ctx context.Context, codeHash string, now time.Time) (*Pairing, error)
}

// Pairing is a pending pairing as the store holds it: the code's hash, never
// the code.
type Pairing struct {
	core.Pairing
	CodeHash string
	// UserID is the account a sign-in pairing signs in.
	UserID string
	// Method is the sign-in method a sign-in pairing's session records.
	Method string
	// IssuedBy is the person a token pairing's token answers to.
	IssuedBy string
}

// SCIMConfig is a tenant's SCIM provisioning switch as the store holds it.
type SCIMConfig struct {
	Enabled        bool
	AgentID        string
	LastActivityAt *time.Time
	UpdatedAt      time.Time
}

// SCIMUserRow is what a provider pushed about one member, keyed by actor.
type SCIMUserRow struct {
	ActorID    string
	UserName   string
	ExternalID string
	Email      string
	GivenName  string
	FamilyName string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// SCIMGroupRow is one group a provider pushed, without its members.
type SCIMGroupRow struct {
	ID          string
	DisplayName string
	ExternalID  string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// SCIMTx holds what SCIM provisioning stores: the switch, the provider's view
// of each member, its groups and the group to role mappings.
type SCIMTx interface {
	// GetSCIMConfig returns the tenant's switch, zero when it was never set.
	GetSCIMConfig(ctx context.Context) (SCIMConfig, error)
	PutSCIMConfig(ctx context.Context, c SCIMConfig) error
	// TouchSCIM records a provider's change at the given time.
	TouchSCIM(ctx context.Context, at time.Time) error

	GetSCIMUser(ctx context.Context, actorID string) (*SCIMUserRow, error)
	// SCIMUsersByName, SCIMUsersByExternalID and SCIMUsersByEmail find rows
	// by the userName ignoring case, the externalId exactly and the address
	// ignoring case.
	SCIMUsersByName(ctx context.Context, userName string) ([]SCIMUserRow, error)
	SCIMUsersByExternalID(ctx context.Context, externalID string) ([]SCIMUserRow, error)
	SCIMUsersByEmail(ctx context.Context, email string) ([]SCIMUserRow, error)
	// PutSCIMUser writes a member's row, creating it when absent.
	PutSCIMUser(ctx context.Context, r SCIMUserRow) error
	DeleteSCIMUser(ctx context.Context, actorID string) error
	CountSCIMUsers(ctx context.Context) (int, error)

	// ListSCIMGroups returns every group, ordered by identifier.
	ListSCIMGroups(ctx context.Context) ([]SCIMGroupRow, error)
	GetSCIMGroup(ctx context.Context, id string) (*SCIMGroupRow, error)
	// SCIMGroupsByName and SCIMGroupsByExternalID find groups by display name
	// ignoring case and by externalId exactly.
	SCIMGroupsByName(ctx context.Context, name string) ([]SCIMGroupRow, error)
	SCIMGroupsByExternalID(ctx context.Context, externalID string) ([]SCIMGroupRow, error)
	CreateSCIMGroup(ctx context.Context, g SCIMGroupRow) error
	UpdateSCIMGroup(ctx context.Context, g SCIMGroupRow) error
	DeleteSCIMGroup(ctx context.Context, id string) error
	// SCIMGroupMembers lists a group's members by actor, ordered.
	SCIMGroupMembers(ctx context.Context, groupID string) ([]string, error)
	// SetSCIMGroupMembers replaces a group's members.
	SetSCIMGroupMembers(ctx context.Context, groupID string, actorIDs []string) error
	// SCIMGroupsOf lists the groups an actor belongs to.
	SCIMGroupsOf(ctx context.Context, actorID string) ([]SCIMGroupRow, error)
	// DropSCIMMember removes an actor from every group.
	DropSCIMMember(ctx context.Context, actorID string) error

	// SCIMGroupRoles lists the group to role mappings by group name.
	SCIMGroupRoles(ctx context.Context) ([]core.SCIMGroupRole, error)
	// PutSCIMGroupRole maps a group name, ignoring case, to a role.
	PutSCIMGroupRole(ctx context.Context, r core.SCIMGroupRole) error
	// DeleteSCIMGroupRole removes a mapping, reporting whether there was one.
	DeleteSCIMGroupRole(ctx context.Context, group string) (bool, error)
}

// Grant subject kinds.
const (
	GrantActor = "actor"
	GrantGroup = "group"
)

// GroupOrigin is one group an actor is in and where the membership came
// from.
type GroupOrigin struct {
	// Key is the group's lowercased name, as a grant to group:NAME matches it.
	Key string
	// Source is scim, or sso:<provider id>.
	Source string
}

// GrantSubject names who a grant is for: an actor by identifier, or a group
// by its lowercased name.
type GrantSubject struct {
	Kind string
	Key  string
}

// ProjectStanding is what the store holds about one actor's projects.
type ProjectStanding struct {
	// Restricted are the tenant's restricted projects.
	Restricted []string
	// Direct are the roles granted to the actor, by project.
	Direct map[string]core.ProjectRole
	// Groups are the highest roles granted to a group the actor is in, by
	// project.
	Groups map[string]core.ProjectRole
	// DirectCeilings are the ceilings set on the actor's own grants, by
	// project. A grant without one is absent.
	DirectCeilings map[string]core.AccessLevel
	// GroupCeilings are the highest ceilings set on grants to the actor's
	// groups, by project.
	GroupCeilings map[string]core.AccessLevel
	// GroupInherits marks the projects where a grant to one of the actor's
	// groups sets no ceiling, so the actor's own ceiling counts among them.
	GroupInherits map[string]bool
}
