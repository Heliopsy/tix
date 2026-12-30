// SPDX-License-Identifier: AGPL-3.0-or-later

// Package authz is the single place where tix decides whether an actor may act.
package authz

import "github.com/heliopsy/tix/internal/core"

// Action names one authorization decision point in the product surface.
type Action string

// Actions.
const (
	ActionTaskRead       Action = "task.read"
	ActionTaskCreate     Action = "task.create"
	ActionTaskUpdate     Action = "task.update"
	ActionTaskTransition Action = "task.transition"
	ActionTaskClaim      Action = "task.claim"
	ActionTaskDelete     Action = "task.delete"
	ActionTaskReclaim    Action = "task.reclaim"
	// ActionTaskApprove crosses a workflow edge that names task:approve: a
	// sign-off rather than progress, which the worker doing the task must not
	// be able to give itself.
	ActionTaskApprove Action = "task.approve"
	// ActionTaskStar sets or clears the caller's own star. It changes nothing
	// anybody else sees in a listing, so reading the task is authority enough.
	ActionTaskStar Action = "task.star"
	// ActionTaskLevel changes a task's access level. It decides who reads the
	// task, so it needs the scope a project's manager holds, like its grants;
	// a pinned token may not, as it may not hand out its project. The service
	// also holds the level to the caller's own ceiling and lets no agent raise
	// one.
	ActionTaskLevel Action = "task.level"
	// ActionViewArrange reads and changes the caller's own arrangement of a
	// view's groups. Like a star it changes nothing anybody else sees, so it
	// needs only task:read; a view spans projects, so it is not confinable.
	ActionViewArrange Action = "view.arrange"
	// ActionFilterSave reads, saves and changes the caller's own saved
	// filters, and reads the ones shared with the tenant. A filter selects
	// nothing by itself, so reading tasks is authority enough; a filter spans
	// projects, so it is not confinable.
	ActionFilterSave Action = "filter.save"
	// ActionFilterManage changes or removes a shared filter somebody else
	// owns, which is administering what the whole tenant sees.
	ActionFilterManage Action = "filter.manage"
	// ActionCalendarFeed manages the caller's own calendar feed. The feed
	// reads no more than its owner may, so reading tasks is authority enough;
	// it lists every project the owner reads, so it is not confinable.
	ActionCalendarFeed Action = "calendar.feed"
	// ActionDAVPassword manages the caller's own app passwords. A password
	// reads no more than its owner may, so reading tasks is authority enough;
	// it reaches every project the owner reads, so it is not confinable.
	ActionDAVPassword Action = "dav.password"
	// ActionAvatarSelf sets and removes the caller's own picture. Every role
	// may, as with a calendar feed, so reading tasks is authority enough; the
	// picture shows across the tenant, so it is not confinable.
	ActionAvatarSelf Action = "avatar.self"
	// ActionInboxRead reads and changes the caller's own inbox. An inbox is
	// the caller's alone and spans projects, so it needs only task:read and
	// is not confinable.
	ActionInboxRead Action = "inbox.read"
	// ActionTemplateTenantWrite saves, edits or deletes a task template the
	// whole tenant shares. A project template needs task.create on its
	// project instead; this one reaches every project, so it is not
	// confinable.
	ActionTemplateTenantWrite Action = "template.tenant.write"

	ActionProjectRead  Action = "project.read"
	ActionProjectWrite Action = "project.write"
	// ActionProjectCreate adds a project to the tenant. It needs the scope
	// project.write does, but a new project is not the one a pinned token is
	// confined to, so it is not confinable.
	ActionProjectCreate Action = "project.create"
	// ActionProjectGrant reads and changes who may use a project: its grants
	// and whether it is restricted. A project's manager may, so a grant
	// decides it, but a pinned token may not: it would hand out the project
	// it is confined to.
	ActionProjectGrant Action = "project.grant"
	// ActionProjectDelete removes a project for good. A token pinned to the
	// project may, as it may change it, but a manager grant may not: only
	// the tenant-wide project:write decides it.
	ActionProjectDelete Action = "project.delete"

	ActionWorkflowRead  Action = "workflow.read"
	ActionWorkflowWrite Action = "workflow.write"

	ActionFieldWrite    Action = "field.write"
	ActionCommentWrite  Action = "comment.write"
	ActionArtifactWrite Action = "artifact.write"

	ActionEventSubscribe Action = "event.subscribe"
	ActionAuditRead      Action = "audit.read"

	ActionUserAdmin  Action = "user.admin"
	ActionTOTPAdmin  Action = "totp.admin"
	ActionTokenAdmin Action = "token.admin"
	// ActionAgentCreate adds an agent the caller then owns. It needs the
	// scope that writes tasks, so a member may and a viewer may not: an agent
	// exists to do work. It reaches the tenant's directory, so it is not
	// confinable.
	ActionAgentCreate  Action = "agent.create"
	ActionWebhookAdmin Action = "webhook.admin"
	ActionTenantAdmin  Action = "tenant.admin"
	ActionSyncAdmin    Action = "sync.admin"
	ActionSSOAdmin     Action = "sso.admin"
	// ActionFeatureAdmin lists and changes the tenant's feature flags. Flags
	// decide what the whole tenant can do, so it is tenant administration.
	ActionFeatureAdmin Action = "feature.admin"
	// ActionGlobalAdmin administers the installation across tenants: creating
	// tenants and granting global admin. It is decided by Policy.CanGlobal,
	// never by Can, because a scope alone does not carry it.
	ActionGlobalAdmin Action = "global.admin"
	// ActionAccountRead reads the caller's own account log, which names every
	// tenant the person belongs to. It is decided by Policy.CanReadAccount,
	// never by Can, because a browser session carries no scope for it.
	ActionAccountRead Action = "account.read"
	// ActionSCIMProvision creates, changes and removes the tenant's users and
	// groups on behalf of an identity provider.
	ActionSCIMProvision Action = "scim.provision"
	// ActionDAVSync reads tasks over CalDAV as an app password. Only a token
	// naming caldav holds it, and what it then reads is decided by its
	// owner's role, not by the token.
	ActionDAVSync Action = "dav.sync"

	// ActionServerRead reads the installation: which servers are registered,
	// what the store is, and how big the tenant's work is. It is not confinable
	// to a project, because a server serves every project there is.
	ActionServerRead Action = "server.read"

	// ActionTaskExport writes one project's tasks out as a file. Unlike a
	// snapshot it reaches a single project, so a pinned token may do it for
	// its own.
	ActionTaskExport Action = "task.export"
	// ActionTaskImport reads a file of tasks into one project, so like the
	// export a pinned token may do it for its own project.
	ActionTaskImport Action = "task.import"

	ActionExport         Action = "export"
	ActionImport         Action = "import"
	ActionRetentionWrite Action = "retention.write"
)

// actionScopes maps every action to the one scope it requires.
var actionScopes = map[Action]core.Scope{
	ActionTaskRead:            core.ScopeTaskRead,
	ActionTaskCreate:          core.ScopeTaskWrite,
	ActionTaskUpdate:          core.ScopeTaskWrite,
	ActionTaskTransition:      core.ScopeTaskTransition,
	ActionTaskClaim:           core.ScopeTaskClaim,
	ActionTaskDelete:          core.ScopeTaskDelete,
	ActionTaskReclaim:         core.ScopeTaskReclaim,
	ActionTaskApprove:         core.ScopeTaskApprove,
	ActionTaskStar:            core.ScopeTaskRead,
	ActionViewArrange:         core.ScopeTaskRead,
	ActionFilterSave:          core.ScopeTaskRead,
	ActionFilterManage:        core.ScopeTenantAdmin,
	ActionCalendarFeed:        core.ScopeTaskRead,
	ActionDAVPassword:         core.ScopeTaskRead,
	ActionAvatarSelf:          core.ScopeTaskRead,
	ActionInboxRead:           core.ScopeTaskRead,
	ActionTemplateTenantWrite: core.ScopeTaskWrite,

	ActionProjectRead:   core.ScopeProjectRead,
	ActionProjectWrite:  core.ScopeProjectWrite,
	ActionProjectCreate: core.ScopeProjectWrite,
	ActionProjectGrant:  core.ScopeProjectWrite,
	ActionTaskLevel:     core.ScopeProjectWrite,
	ActionProjectDelete: core.ScopeProjectWrite,

	ActionWorkflowRead:  core.ScopeWorkflowRead,
	ActionWorkflowWrite: core.ScopeWorkflowWrite,

	ActionFieldWrite:    core.ScopeProjectWrite,
	ActionCommentWrite:  core.ScopeCommentWrite,
	ActionArtifactWrite: core.ScopeArtifactWrite,

	ActionEventSubscribe: core.ScopeEventSubscribe,
	ActionAuditRead:      core.ScopeAuditRead,

	ActionUserAdmin:    core.ScopeUserAdmin,
	ActionTOTPAdmin:    core.ScopeTOTPAdmin,
	ActionTokenAdmin:   core.ScopeTokenAdmin,
	ActionAgentCreate:  core.ScopeTaskWrite,
	ActionWebhookAdmin: core.ScopeWebhookAdmin,
	ActionTenantAdmin:  core.ScopeTenantAdmin,
	ActionSyncAdmin:    core.ScopeSyncAdmin,
	ActionSSOAdmin:     core.ScopeSSOAdmin,
	ActionFeatureAdmin: core.ScopeTenantAdmin,
	ActionGlobalAdmin:  core.ScopeGlobalAdmin,
	ActionAccountRead:  core.ScopeAccountRead,

	ActionSCIMProvision: core.ScopeSCIMProvision,
	ActionDAVSync:       core.ScopeCaldav,

	ActionExport:         core.ScopeExport,
	ActionTaskExport:     core.ScopeExport,
	ActionTaskImport:     core.ScopeImport,
	ActionImport:         core.ScopeImport,
	ActionRetentionWrite: core.ScopeTenantAdmin,
	// Reading the installation is administration of the installation, which is
	// what tenant:admin already means here. A scope of its own would be a
	// second name for the same authority and one more thing to grant.
	ActionServerRead: core.ScopeTenantAdmin,
}

// projectConfinable enumerates the actions a project-pinned API token may
// still perform, because everything they reach belongs to one project and the
// policy can hold the token inside its own.
//
// It is an allow list on purpose. Confinement used to depend on each call site
// remembering to name a project, which made it opt-in and left a pinned token
// able to export the tenant, read the tenant's audit log and mint itself an
// unpinned token. Anything absent here reaches tenant-wide state, so a pinned
// token is refused it outright rather than trusted to have been passed a
// project identifier.
//
// Workflow definitions are tenant-wide configuration a pinned agent must read
// to drive its own project's tasks, so reading them is confinable while
// rewriting them, which changes every project, is not.
var projectConfinable = map[Action]bool{
	ActionTaskRead:       true,
	ActionTaskCreate:     true,
	ActionTaskUpdate:     true,
	ActionTaskTransition: true,
	ActionTaskClaim:      true,
	ActionTaskDelete:     true,
	// A forced reclaim reaches one task, so a token pinned to a project can
	// be trusted with it the way it is trusted with claiming: the policy
	// holds it inside its own project on the way through.
	ActionTaskReclaim: true,
	// An approval reaches one task, inside the token's own project.
	ActionTaskApprove: true,
	ActionTaskStar:    true,

	ActionProjectRead:   true,
	ActionProjectWrite:  true,
	ActionProjectDelete: true,

	ActionWorkflowRead: true,

	ActionFieldWrite:    true,
	ActionCommentWrite:  true,
	ActionArtifactWrite: true,

	ActionTaskExport: true,
	ActionTaskImport: true,

	// Every event transport narrows a pinned token to its own project and
	// refuses one naming another, which the WebSocket always did on its own
	// and the service now does for the poll and the direct subscription.
	ActionEventSubscribe: true,
}

// ProjectConfinable reports whether a project-pinned token may perform the
// action at all. An unknown action is not confinable.
func (a Action) ProjectConfinable() bool { return projectConfinable[a] }

// ProjectGranted reports whether a project grant decides the action on a
// project: every confinable action, and administering the project's grants,
// which a pinned token is refused but a project's manager is not.
func (a Action) ProjectGranted() bool {
	return (projectConfinable[a] && a != ActionProjectDelete) || a == ActionProjectGrant || a == ActionTaskLevel
}

// allActions is the action vocabulary in a stable order.
var allActions = []Action{
	ActionTaskRead, ActionTaskCreate, ActionTaskUpdate, ActionTaskTransition,
	ActionTaskClaim, ActionTaskDelete, ActionTaskReclaim, ActionTaskApprove, ActionTaskStar, ActionTaskLevel,
	ActionViewArrange,
	ActionFilterSave, ActionFilterManage, ActionCalendarFeed, ActionDAVPassword, ActionAvatarSelf, ActionInboxRead,
	ActionTemplateTenantWrite,
	ActionProjectRead, ActionProjectWrite, ActionProjectCreate, ActionProjectGrant, ActionProjectDelete,
	ActionWorkflowRead, ActionWorkflowWrite,
	ActionFieldWrite, ActionCommentWrite, ActionArtifactWrite,
	ActionEventSubscribe, ActionAuditRead,
	ActionUserAdmin, ActionTOTPAdmin, ActionTokenAdmin, ActionAgentCreate, ActionWebhookAdmin, ActionTenantAdmin,
	ActionSyncAdmin,
	ActionSSOAdmin,
	ActionFeatureAdmin,
	ActionGlobalAdmin, ActionAccountRead, ActionSCIMProvision, ActionDAVSync,
	ActionExport, ActionImport, ActionRetentionWrite,
	ActionServerRead, ActionTaskExport, ActionTaskImport,
}

// Actions returns every known action in a stable order.
func Actions() []Action { return append([]Action(nil), allActions...) }

// Scope returns the scope the action requires, and whether the action is known.
func (a Action) Scope() (core.Scope, bool) {
	s, ok := actionScopes[a]
	return s, ok
}

// String returns the action name.
func (a Action) String() string { return string(a) }
