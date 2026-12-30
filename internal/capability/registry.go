// SPDX-License-Identifier: AGPL-3.0-or-later

package capability

import (
	"net/http"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/httpapi"
	"github.com/heliopsy/tix/internal/web"
	"github.com/heliopsy/tix/internal/wire"
)

// apiGet and its siblings name a route on the REST surface.
func apiGet(pattern string) Route    { return Route{Method: http.MethodGet, Pattern: pattern} }
func apiPost(pattern string) Route   { return Route{Method: http.MethodPost, Pattern: pattern} }
func apiPut(pattern string) Route    { return Route{Method: http.MethodPut, Pattern: pattern} }
func apiPatch(pattern string) Route  { return Route{Method: http.MethodPatch, Pattern: pattern} }
func apiDelete(pattern string) Route { return Route{Method: http.MethodDelete, Pattern: pattern} }

// apiDeleteWhen names a DELETE route that one query parameter picks out of
// several an operation shares. The archive branch of DELETE on a project is
// reachable only this way, and the branch without the flag destroys the
// project, so an operation that omits the discriminator is not merely
// imprecise: it addresses the deletion.
func apiDeleteWhen(pattern, query string) Route {
	return Route{Method: http.MethodDelete, Pattern: pattern, Query: query}
}

// webGet names a browser screen and the template it renders.
func webGet(pattern, tmpl string) Route {
	return Route{Method: http.MethodGet, Pattern: pattern, Template: tmpl}
}

// webAsset names a browser route answering with a file a screen embeds.
func webAsset(pattern string) Route {
	return Route{Method: http.MethodGet, Pattern: pattern, Asset: true}
}

// webPost names a browser route performing a mutation.
func webPost(pattern string) Route { return Route{Method: http.MethodPost, Pattern: pattern} }

// off records a surface an operation is genuinely inapplicable to.
func off(s Surface, reason string) Exemption { return Exemption{Surface: s, Reason: reason} }

// gap records a binding that ought to exist and does not. None stands today;
// the next operation that arrives without a binding records it here.
func gap(s Surface, reason string) Exemption {
	return Exemption{Surface: s, Reason: reason, Gap: true}
}

// transferLimits is the shortfall the six import and export bindings share:
// the terminal's transfer view reads and writes files by path, and a hosted
// session runs on the server, where the client's files are not.
var transferLimits = []Limitation{{SurfaceTUI,
	"over SSH the server has no access to the client's files, so the hosted transfer view names the " +
		"`ssh HOST ...` command that does each transfer through standard input and output instead of " +
		"reading or writing a path"}}

// ssoOverSSH is why signing in through a provider is not offered over the
// SSH listener: the session there is already signed in by its key.
const ssoOverSSH = "an ssh session is already signed in by its key, and tix login writes a token into a local configuration the server has no business touching"

// davInTUI is why app passwords are managed outside the terminal interface.
// avatarInTUI is why the terminal interface draws no picture and keeps names
// as text.
const avatarInTUI = "a terminal cannot draw a picture reliably, so the terminal interface keeps names as text"

// agentsInTUI is why agents are created and handed over outside the terminal
// interface.
const agentsInTUI = "the terminal interface has no directory view to add an actor to or hand one over from; " +
	"its account view manages the reader's own tokens"

const davInTUI = "an app password is pasted into a phone or mail client, which the terminal is neither; the cli and the settings screen manage it"

// ssoInTUI is why a provider is configured outside the terminal interface,
// which lists the tenant's providers on its tenant screen.
const ssoInTUI = "a provider is a dozen protocol settings and a client secret pasted from the identity provider's console; the tenant screen lists providers and tix tenant sso, on the same terminal, configures them"

// instanceSSOInTUI is why instance providers and a tenant's opt-ins are
// configured outside the terminal interface, as tenant providers are.
const instanceSSOInTUI = "an instance provider is a dozen protocol settings and a client secret, and an opt-in a group mapping typed as GROUP=ROLE lines; tix global-admin sso and tix tenant sso instance, on the same terminal, configure them"

// instanceSSOWebGap is the browser binding the instance providers wait for.
const instanceSSOWebGap = "GAP: the global admin screen's instance providers and the single sign-on screen's opt-ins land in the follow-up change"

// featuresInTUI is why feature flags are changed outside the terminal
// interface, which reads whoami's features to hide what is off.
const featuresInTUI = "a flag is changed rarely, by an admin, and tix tenant feature on the same terminal lists and changes them; the terminal interface reads whoami's features to hide what is off"

// Templates the browser screens render, named once so a binding cannot invent
// a file the embedded assets do not hold.
const (
	tplTenant    = "tenant.html"
	tplDomains   = "domains.html"
	tplUsers     = "users.html"
	tplInvite    = "invite.html"
	tplTokens    = "tokens.html"
	tplSSHKeys   = "sshkeys.html"
	tplProjects  = "projects.html"
	tplFields    = "fields.html"
	tplWorkflows = "workflows.html"
	tplWorkflow  = "workflow.html"
	tplTasks     = "tasks.html"
	tplTask      = "task.html"
	tplDepGraph  = "depgraph.html"
	tplActors    = "actors.html"
	tplActor     = "actor.html"
	tplActivity  = "activity.html"
	tplStats     = "stats.html"
	tplWebhooks  = "webhooks.html"
	tplSync      = "sync.html"
	tplSCIM      = "scim.html"
	tplFeatures  = "features.html"
	tplConns     = "connections.html"
	tplStatus    = "status.html"
	tplSettings  = "settings.html"
	tplProjDel   = "projectdelete.html"
	tplProjSet   = "projectsettings.html"
	tplInbox     = "inbox.html"
	tplChannel   = "channel.html"
	tplTemplates = "templates.html"
	tplTemplate  = "template.html"
	tplGlobal    = "globaladmin.html"
	tplGlobalUsr = "globalusers.html"
	tplAcctLog   = "accountlog.html"
	tplLogin     = "login.html"
	tplSSO       = "sso.html"
	tplTOTP      = "totp.html"
	tplAccess    = "access.html"
)

// registry declares every operation the product offers. Every exported method
// of core.Service appears exactly once; the parity tests fail the build when
// one does not.
var registry = []Operation{
	{
		Name: "identity.whoami", Method: "WhoAmI",
		CLI:  "tix whoami",
		HTTP: apiGet(wire.RouteWhoAmI),
		// The Profile section of the settings screen.
		Web: webGet(web.RouteSettings, tplSettings),
		// The tenant view asks the tenant it is switching to who the actor is
		// there, which is the only way to tell a tenant that does not exist
		// from one this actor cannot see.
		TUI: "tenant",
	},
	{
		Name: "access.explain", Method: "ExplainAccess", Contract: Contract{Query: httpapi.AccessExplainQuery{}},
		// No scope: anybody explains their own access, and the service decides
		// who may explain somebody else's.
		CLI:  "tix access explain",
		HTTP: apiGet(wire.RouteAccessExplain),
		// The task screen and the actor screen lead to it.
		Web: webGet(web.RouteAccessExplain, tplAccess),
		Exempt: []Exemption{
			off(SurfaceTUI, "an explanation is a long ordered trace read once while chasing one refusal; "+
				"tix access explain, over the same ssh connection too, prints it, and the browser screen draws it"),
		},
	},
	{
		Name: "service.close", Method: "Close",
		Exempt: []Exemption{
			off(SurfaceCLI, "closing the service is process lifecycle, not an operation an operator invokes"),
			off(SurfaceHTTP, "closing the service is process lifecycle; the server owns its own shutdown"),
			off(SurfaceWeb, "closing the service is process lifecycle, not a screen"),
			off(SurfaceTUI, "closing the service is process lifecycle, not a view"),
		},
	},

	{
		Name: "tenant.create", Method: "CreateTenant", Contract: Contract{Status: http.StatusCreated},
		Scope: core.ScopeGlobalAdmin,
		CLI:   "tix tenant create",
		HTTP:  apiPost(wire.RouteTenants),
		Web:   webPost(web.RouteGlobalTenants),
		TUI:   "globaladmin",
	},
	{
		Name: "tenant.show", Method: "GetTenant",
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix tenant show",
		HTTP:  apiGet(wire.RouteTenant),
		Web:   webGet(web.RouteTenant, tplTenant),
		TUI:   "tenant",
	},
	{
		Name: "tenant.list", Method: "ListTenants",
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix tenant ls",
		HTTP:  apiGet(wire.RouteTenants),
		Web:   webGet(web.RouteTenant, tplTenant),
		TUI:   "tenant",
	},
	{
		Name: "tenant.update", Method: "UpdateTenant",
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix tenant edit",
		HTTP:  apiPatch(wire.RouteTenant),
		Web:   webPost(web.RouteTenant),
		TUI:   "tenant",
	},
	{
		Name: "tenant.icon", Method: "GetTenantIcon", Contract: Contract{Resp: None{}, Status: http.StatusOK, Content: contentImage, Also: map[int]any{http.StatusNotModified: None{}}},
		// No scope: any member of the tenant reads its icon, from a credential
		// in any tenant they belong to, because the switcher draws them all.
		CLI:  "tix tenant icon",
		HTTP: apiGet(wire.RouteTenantIcon),
		Web:  webAsset(web.RouteTenantIcon),
		Exempt: []Exemption{
			off(SurfaceTUI, "a terminal draws no image; the tenant view lists each tenant behind a text stand-in for its icon"),
		},
	},
	{
		Name: "tenant.feature.list", Method: "ListTenantFeatures",
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix tenant feature ls",
		HTTP:  apiGet(wire.RouteTenantFeatures),
		Web:   webGet(web.RouteFeatures, tplFeatures),
		Exempt: []Exemption{
			off(SurfaceTUI, featuresInTUI),
		},
	},
	{
		Name: "tenant.feature.set", Method: "SetTenantFeature",
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix tenant feature set",
		HTTP:  apiPut(wire.RouteTenantFeature),
		Web:   webPost(web.RouteFeatureSet),
		Exempt: []Exemption{
			off(SurfaceTUI, featuresInTUI),
		},
	},
	{
		Name: "tenant.feature.unset", Method: "UnsetTenantFeature",
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix tenant feature unset",
		HTTP:  apiDelete(wire.RouteTenantFeature),
		Web:   webPost(web.RouteFeatureUnset),
		Exempt: []Exemption{
			off(SurfaceTUI, featuresInTUI),
		},
	},
	{
		Name: "tenant.delete", Method: "DeleteTenant",
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix tenant rm",
		HTTP:  apiDelete(wire.RouteTenant),
		Web:   webPost(web.RouteGlobalTenantDelete),
		TUI:   "globaladmin",
		Limits: []Limitation{{SurfaceTUI,
			"the tenant the session is pinned to is not deleted from the terminal, because it would end " +
				"the session's own access; tix tenant rm deletes it"}},
	},
	{
		Name: "domain.add", Method: "AddDomain", Contract: Contract{Status: http.StatusCreated},
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix domain add",
		HTTP:  apiPost(wire.RouteDomains),
		Web:   webPost(web.RouteDomains),
		TUI:   "tenant",
		Limits: []Limitation{
			{SurfaceTUI, "the tenant screen adds a hostname carrying no certificate of its own; a file certificate is a pair of paths on the server, which tix domain add and the API take"},
		},
	},
	{
		Name: "domain.list", Method: "ListDomains",
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix domain ls",
		HTTP:  apiGet(wire.RouteDomains),
		Web:   webGet(web.RouteDomains, tplDomains),
		TUI:   "tenant",
	},
	{
		Name: "domain.remove", Method: "RemoveDomain",
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix domain rm",
		HTTP:  apiDelete(wire.RouteDomain),
		Web:   webPost(web.RouteDomainRemove),
		TUI:   "tenant",
	},
	{
		Name: "domain.update", Method: "UpdateDomain",
		Scope: core.ScopeGlobalAdmin,
		CLI:   "tix domain edit",
		HTTP:  apiPatch(wire.RouteDomain),
		Web:   webPost(web.RouteGlobalDomain),
		Exempt: []Exemption{
			off(SurfaceTUI, "global admin is installation administration, and a terminal session is pinned to one tenant"),
		},
	},
	{
		Name: "tenant.domain.list", Method: "ListTenantDomains",
		Scope: core.ScopeGlobalAdmin,
		CLI:   "tix tenant domain ls",
		HTTP:  apiGet(wire.RouteTenantDomains),
		Web:   webGet(web.RouteGlobalTenant, tplGlobalUsr),
		Exempt: []Exemption{
			off(SurfaceTUI, "global admin is installation administration, and a terminal session is pinned to one tenant"),
		},
	},
	{
		Name: "domain.resolve", Method: "ResolveDomain",
		HTTP: apiGet(wire.RouteDomain),
		Exempt: []Exemption{
			off(SurfaceCLI, "hostname resolution runs in the server request path; an operator inspects the mappings with tix domain ls"),
			off(SurfaceWeb, "hostname resolution runs before any screen is chosen and is not an operator action"),
			off(SurfaceTUI, "hostname resolution runs in the server request path and is not an operator action"),
		},
	},
	{
		Name: "member.add", Method: "AddMember", Contract: Contract{Body: httpapi.AddMemberRequest{}, Status: http.StatusCreated},
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix member add",
		HTTP:  apiPost(wire.RouteMembers),
		Web:   webPost(web.RouteMembers),
		TUI:   "tenant",
	},
	{
		Name: "member.list", Method: "ListMembers",
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix member ls",
		HTTP:  apiGet(wire.RouteMembers),
		Web:   webGet(web.RouteTenant, tplTenant),
		TUI:   "tenant",
	},
	{
		Name: "member.ceiling", Method: "SetMemberCeiling",
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix member ceiling",
		HTTP:  apiPut(wire.RouteMemberCeiling),
		Web:   webPost(web.RouteMemberCeiling),
		Exempt: []Exemption{
			off(SurfaceTUI, "a ceiling is set rarely, by an admin, with tix member ceiling on the same terminal or on the tenant screen in the browser; the terminal's tenant view lists members without editing them"),
		},
	},
	{
		Name: "member.remove", Method: "RemoveMember",
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix member rm",
		HTTP:  apiDelete(wire.RouteMember),
		Web:   webPost(web.RouteMemberRemove),
		TUI:   "tenant",
	},

	{
		Name: "project.create", Method: "CreateProject", Contract: Contract{Status: http.StatusCreated},
		Scope: core.ScopeProjectWrite,
		CLI:   "tix project create",
		HTTP:  apiPost(wire.RouteProjects),
		Web:   webPost(web.RouteProjects),
		TUI:   "projects",
	},
	{
		Name: "project.show", Method: "GetProject",
		Scope: core.ScopeProjectRead,
		CLI:   "tix project show",
		HTTP:  apiGet(wire.RouteProject),
		Web:   webGet(web.RouteProject, tplTasks),
		// The project screen fetches the project it renders rather than reusing
		// the row the listing held. It is the read that answers "this project,
		// now", which a screen that edits and archives one has to show: an
		// archive returns nothing, so the listing's copy would be stale the
		// moment the screen acted on it.
		TUI: "project",
	},
	{
		Name: "project.icon", Method: "GetProjectIcon", Contract: Contract{Resp: None{}, Status: http.StatusOK, Content: contentImage, Also: map[int]any{http.StatusNotModified: None{}}},
		Scope: core.ScopeProjectRead,
		CLI:   "tix project icon",
		HTTP:  apiGet(wire.RouteProjectIcon),
		Web:   webAsset(web.RouteProjectIcon),
		Exempt: []Exemption{
			off(SurfaceTUI, "a terminal draws no image; the project view names an uploaded icon and draws a fixed mark in its place"),
		},
	},
	{
		Name: "project.list", Method: "ListProjects", Contract: Contract{Query: httpapi.ProjectListQuery{}},
		Scope: core.ScopeProjectRead,
		CLI:   "tix project ls",
		HTTP:  apiGet(wire.RouteProjects),
		Web:   webGet(web.RouteProjects, tplProjects),
		TUI:   "projects",
	},
	{
		Name: "project.starred", Method: "ListStarredProjects",
		Scope: core.ScopeProjectRead,
		CLI:   "tix project ls",
		HTTP:  apiGet(wire.RouteStarredProjects),
		Web:   webGet(web.RouteProjects, tplProjects),
		TUI:   "projects",
	},
	{
		Name: "project.star", Method: "StarProject",
		Scope: core.ScopeProjectRead,
		CLI:   "tix project star",
		HTTP:  apiPut(wire.RouteProjectStar),
		Web:   webPost(web.RouteProjectStar),
		TUI:   "projects",
	},
	{
		Name: "project.unstar", Method: "UnstarProject",
		Scope: core.ScopeProjectRead,
		CLI:   "tix project unstar",
		HTTP:  apiDelete(wire.RouteProjectStar),
		Web:   webPost(web.RouteProjectUnstar),
		TUI:   "projects",
	},
	{
		Name: "project.access", Method: "GetProjectAccess",
		Scope: core.ScopeProjectWrite,
		CLI:   "tix project access",
		HTTP:  apiGet(wire.RouteProjectAccess),
		Web:   webGet(web.RouteProjectSettings, tplProjSet),
		TUI:   "project",
	},
	{
		Name: "project.grant", Method: "PutProjectGrant",
		Scope: core.ScopeProjectWrite,
		CLI:   "tix project grant",
		HTTP:  apiPut(wire.RouteProjectGrants),
		Web:   webPost(web.RouteProjectGrant),
		TUI:   "project",
	},
	{
		Name: "project.ungrant", Method: "RemoveProjectGrant",
		Scope: core.ScopeProjectWrite,
		CLI:   "tix project ungrant",
		HTTP:  apiDelete(wire.RouteProjectGrant),
		Web:   webPost(web.RouteProjectUngrant),
		TUI:   "project",
	},
	{
		Name: "project.restrict", Method: "SetProjectRestricted",
		Scope: core.ScopeProjectWrite,
		CLI:   "tix project restrict",
		HTTP:  apiPut(wire.RouteProjectRestriction),
		Web:   webPost(web.RouteProjectRestrict),
		TUI:   "project",
	},
	{
		Name: "project.update", Method: "UpdateProject",
		Scope: core.ScopeProjectWrite,
		CLI:   "tix project edit",
		HTTP:  apiPatch(wire.RouteProject),
		Web:   webPost(web.RouteProjectEdit),
		// Every attribute the input accepts: the colour and the workflow from
		// the form's own lists, the name, the key, the description and the icon
		// from the single-line prompt the form hands over to.
		TUI: "project",
	},
	{
		Name: "project.archive", Method: "ArchiveProject", Contract: Contract{Query: httpapi.ProjectDeleteQuery{}},
		Scope: core.ScopeProjectWrite,
		CLI:   "tix project archive",
		HTTP:  apiDeleteWhen(wire.RouteProject, "archive=true"),
		Web:   webPost(web.RouteProjectArch),
		TUI:   "project",
	},
	{
		Name: "project.delete", Method: "DeleteProject", Contract: Contract{Query: httpapi.ProjectDeleteQuery{}},
		Scope: core.ScopeProjectWrite,
		CLI:   "tix project rm",
		HTTP:  apiDelete(wire.RouteProject),
		Web:   webPost(web.RouteProjectDel),
		TUI:   "project",
	},
	{
		// The plan behind every deletion confirmation: the task count and,
		// for a move, the status mapping the target's workflow implies.
		Name: "project.delete-plan", Method: "PlanProjectDeletion", Contract: Contract{Query: httpapi.DeletionPlanQuery{}},
		Scope: core.ScopeProjectRead,
		CLI:   "tix project rm",
		HTTP:  apiGet(wire.RouteProjectDeletion),
		Web:   webGet(web.RouteProjectDel, tplProjDel),
		TUI:   "project",
	},
	{
		Name: "field.put", Method: "PutFieldDef",
		Scope: core.ScopeProjectWrite,
		CLI:   "tix field put",
		HTTP:  apiPut(wire.RouteProjectFields),
		Web:   webPost(web.RouteFields),
		TUI:   "project",
	},
	{
		Name: "field.list", Method: "ListFieldDefs",
		Scope: core.ScopeProjectRead,
		CLI:   "tix field ls",
		HTTP:  apiGet(wire.RouteProjectFields),
		Web:   webGet(web.RouteFields, tplFields),
		TUI:   "detail",
	},
	{
		Name: "field.delete", Method: "DeleteFieldDef",
		Scope: core.ScopeProjectWrite,
		CLI:   "tix field rm",
		HTTP:  apiDelete(wire.RouteProjectField),
		Web:   webPost(web.RouteFieldDelete),
		TUI:   "project",
	},

	{
		Name: "workflow.put", Method: "PutWorkflow",
		Scope: core.ScopeWorkflowWrite,
		CLI:   "tix workflow put",
		HTTP:  apiPut(wire.RouteWorkflows),
		Web:   webPost(web.RouteWorkflows),
		Exempt: []Exemption{
			off(SurfaceTUI, "a workflow is a state machine: states with categories and terminal flags, the edges between them, what each edge requires, a default lease, and a migration for the tasks already in a state that is going away. The terminal reads one on the project screen and does not edit one, because the only inputs a terminal has are a single line of free text and a form whose every field picks from a fixed list, and neither can gather a graph. A form over an arbitrary state machine would be a worse editor than the file tix workflow put already takes, so the project screen names that command instead"),
		},
	},
	{
		Name: "workflow.get", Method: "GetWorkflow",
		Scope: core.ScopeWorkflowRead,
		CLI:   "tix workflow get",
		HTTP:  apiGet(wire.RouteWorkflow),
		Web:   webGet(web.RouteWorkflow, tplWorkflow),
		// The project screen fetches the workflow by the identifier the project
		// carries, which this operation accepts as readily as a key, so the
		// state machine it renders costs one read rather than a listing of every
		// workflow the tenant has.
		TUI: "project",
	},
	{
		Name: "workflow.list", Method: "ListWorkflows",
		Scope: core.ScopeWorkflowRead,
		CLI:   "tix workflow ls",
		HTTP:  apiGet(wire.RouteWorkflows),
		Web:   webGet(web.RouteWorkflows, tplWorkflows),
		TUI:   "board",
	},
	{
		Name: "workflow.delete", Method: "DeleteWorkflow",
		Scope: core.ScopeWorkflowWrite,
		CLI:   "tix workflow rm",
		HTTP:  apiDelete(wire.RouteWorkflow),
		Web:   webPost(web.RouteWorkflowDel),
		Exempt: []Exemption{
			off(SurfaceTUI, "the only workflow the terminal names is the one the open project runs on, and the service refuses to delete a workflow a project is still assigned to. The one place a terminal could offer this is the one place it would always be refused, and an entry leading to a refusal is worse than no entry. Deleting a workflow needs a listing of every workflow with none of its projects, which is tix workflow ls and tix workflow rm"),
		},
	},

	{
		Name: "workflow.template.list", Method: "ListWorkflowTemplates",
		Scope: core.ScopeWorkflowRead,
		CLI:   "tix workflow template ls",
		HTTP:  apiGet(wire.RouteWorkflowTemplates),
		// The Workflows screen's Add from template dialog and the New project
		// dialog's workflow picker both read the templates.
		Web: webGet(web.RouteWorkflows, tplWorkflows),
		// The project list's new project form offers the templates beside the
		// tenant's workflows, each with its purpose first.
		TUI: "projects",
	},
	{
		Name: "workflow.template.apply", Method: "ApplyWorkflowTemplate", Contract: Contract{Status: http.StatusCreated},
		Scope: core.ScopeWorkflowWrite,
		CLI:   "tix workflow template apply",
		HTTP:  apiPost(wire.RouteWorkflowTemplateApply),
		Web:   webPost(web.RouteWorkflowTemplateApply),
		TUI:   "projects",
		Limits: []Limitation{{SurfaceTUI,
			"the terminal applies a template only while creating a project, under the template's own key " +
				"and reusing the workflow when the tenant already holds it; another key or a collision policy " +
				"is tix workflow template apply --as and --on-collision"}},
	},

	{
		Name: "task.create", Method: "CreateTask", Contract: Contract{Body: httpapi.CreateTaskRequest{}, Status: http.StatusCreated},
		Scope: core.ScopeTaskWrite,
		CLI:   "tix task add",
		HTTP:  apiPost(wire.RouteTasks),
		Web:   webPost(web.RouteTasks),
		TUI:   "board",
	},
	{
		Name: "task.show", Method: "GetTask",
		Scope: core.ScopeTaskRead,
		CLI:   "tix task show",
		// tix task link prints the task's web_url, or the link under a
		// remote context's server, in the forms the Share menu copies.
		Formats: []string{"tix task link"},
		HTTP:    apiGet(wire.RouteTask),
		Web:     webGet(web.RouteTask, tplTask),
		TUI:     "detail",
	},
	{
		Name: "task.list", Method: "ListTasks", Contract: Contract{Query: httpapi.TaskListQuery{}, Resp: wire.Page[core.Task]{}, Alt: []string{wire.ContentCSV}},
		Scope: core.ScopeTaskRead,
		CLI:   "tix task ls",
		HTTP:  apiGet(wire.RouteTasks),
		Web:   webGet(web.RouteTasks, tplTasks),
		TUI:   "board",
	},
	{
		Name: "task.update", Method: "UpdateTask",
		Scope: core.ScopeTaskWrite,
		CLI:   "tix task edit",
		HTTP:  apiPatch(wire.RouteTask),
		Web:   webPost(web.RouteTask),
		TUI:   "board",
	},
	{
		Name: "task.transition", Method: "TransitionTask",
		Scope: core.ScopeTaskTransition,
		CLI:   "tix task mv",
		HTTP:  apiPost(wire.RouteTaskTransition),
		Web:   webPost(web.RouteTaskComplete),
		TUI:   "board",
	},
	// Multi-hop is its own operation rather than a flag on the one above,
	// which is what stopped the registry noticing that exactly one control in
	// the product offered routes while three bound TransitionTask and offered
	// none. An operation the registry names is an operation every surface has
	// to bind or exempt in writing.
	{
		Name: "task.route", Method: "TransitionRoute",
		Scope: core.ScopeTaskTransition,
		CLI:   "tix task mv",
		HTTP:  apiPost(wire.RouteTaskRoute),
		Web:   webPost(web.RouteTaskMove),
		TUI:   "board",
	},
	{
		Name: "task.delete", Method: "DeleteTask", Contract: Contract{Query: httpapi.DeleteTaskQuery{}},
		Scope: core.ScopeTaskDelete,
		CLI:   "tix task rm",
		HTTP:  apiDelete(wire.RouteTask),
		Web:   webPost(web.RouteTaskDelete),
		TUI:   "board",
	},
	{
		Name: "task.restore", Method: "RestoreTask",
		Scope: core.ScopeTaskDelete,
		CLI:   "tix task restore",
		HTTP:  apiPost(wire.RouteTaskRestore),
		Web:   webPost(web.RouteTaskRestore),
		// The board's own filter reveals the deleted tasks, through the same
		// is:deleted term `tix task ls --filter` takes, and a deleted card is
		// marked. The restore key is offered on that card and nowhere else.
		TUI: "board",
	},
	{
		Name: "task.purge", Method: "PurgeTask",
		Scope: core.ScopeTaskDelete,
		CLI:   "tix task purge",
		HTTP:  apiDelete(wire.RouteTaskTrash),
		Web:   webPost(web.RouteTaskPurge),
		Exempt: []Exemption{
			off(SurfaceTUI, "the board reveals deleted cards and offers restore on them, but a permanent delete there would need its own confirmation flow; purging is on the web Trash, the command line and the API"),
		},
	},
	{
		Name: "trash.status", Method: "TrashStatus",
		Scope: core.ScopeTaskRead,
		CLI:   "tix task trash",
		HTTP:  apiGet(wire.RouteTrash),
		// Every screen reads it for the sidebar's Trash entry and the delete
		// confirmation; the task list is the one whose Trash it decides.
		Web: webGet(web.RouteTasks, tplTasks),
		Exempt: []Exemption{
			off(SurfaceTUI, "the board never asks ahead: a delete is permanent and a restore or is:trashed is refused by the service when the trash is off, and the board shows that refusal"),
		},
	},
	{
		Name: "task.copy", Method: "CopyTask", Contract: Contract{OptionalBody: true, Status: http.StatusCreated},
		Scope: core.ScopeTaskWrite,
		CLI:   "tix task copy",
		HTTP:  apiPost(wire.RouteTaskCopy),
		Web:   webPost(web.RouteTaskCopy),
		TUI:   "board",
	},
	{
		Name: "task.move", Method: "MoveTask",
		Scope: core.ScopeTaskWrite,
		CLI:   "tix task move",
		HTTP:  apiPost(wire.RouteTaskMove),
		Web:   webPost(web.RouteTaskRehome),
		TUI:   "board",
	},
	{
		Name: "task.bulk", Method: "BulkTasks",
		CLI:  "tix task bulk",
		HTTP: apiPost(wire.RouteTaskBulk),
		Web:  webPost(web.RouteTasksBulk),
		Exempt: []Exemption{off(SurfaceTUI, "the board acts on the one card under the cursor and has no "+
			"selection of many; every action a bulk request applies is bound there for that card")},
	},
	{
		Name: "template.list", Method: "ListTemplates", Contract: Contract{Query: httpapi.TemplateListQuery{}},
		Scope: core.ScopeTaskRead,
		CLI:   "tix template ls",
		HTTP:  apiGet(wire.RouteTemplates),
		Web:   webGet(web.RouteTemplates, tplTemplates),
		TUI:   "board",
	},
	{
		Name: "template.show", Method: "GetTemplate",
		Scope: core.ScopeTaskRead,
		CLI:   "tix template show",
		HTTP:  apiGet(wire.RouteTemplate),
		Web:   webGet(web.RouteTemplate, tplTemplate),
		TUI:   "board",
	},
	{
		Name: "template.save", Method: "SaveTemplate", Contract: Contract{Status: http.StatusCreated},
		Scope: core.ScopeTaskWrite,
		CLI:   "tix template save",
		HTTP:  apiPost(wire.RouteTemplates),
		Web:   webPost(web.RouteTaskTemplate),
		TUI:   "board",
	},
	{
		Name: "template.update", Method: "UpdateTemplate",
		Scope: core.ScopeTaskWrite,
		CLI:   "tix template edit",
		HTTP:  apiPatch(wire.RouteTemplate),
		Web:   webPost(web.RouteTemplateEdit),
		TUI:   "board",
	},
	{
		Name: "template.delete", Method: "DeleteTemplate",
		Scope: core.ScopeTaskWrite,
		CLI:   "tix template rm",
		HTTP:  apiDelete(wire.RouteTemplate),
		Web:   webPost(web.RouteTemplateDel),
		TUI:   "board",
	},
	{
		Name: "template.use", Method: "UseTemplate", Contract: Contract{OptionalBody: true, Status: http.StatusCreated},
		Scope: core.ScopeTaskWrite,
		CLI:   "tix template use",
		HTTP:  apiPost(wire.RouteTemplateUse),
		Web:   webPost(web.RouteTemplateNew),
		TUI:   "board",
	},
	{
		Name: "task.tree", Method: "TaskTree", Contract: Contract{Query: httpapi.TreeQuery{}},
		Scope: core.ScopeTaskRead,
		CLI:   "tix task tree",
		HTTP:  apiGet(wire.RouteTaskTree),
		Web:   webGet(web.RouteTask, tplTask),
		TUI:   "detail",
	},
	{
		Name: "dependency.add", Method: "AddDependency", Contract: Contract{Body: httpapi.DependencyRequest{}},
		Scope: core.ScopeTaskWrite,
		CLI:   "tix dep add",
		HTTP:  apiPost(wire.RouteTaskDeps),
		Web:   webPost(web.RouteTaskDeps),
		TUI:   "detail",
	},
	{
		Name: "dependency.remove", Method: "RemoveDependency",
		Scope: core.ScopeTaskWrite,
		CLI:   "tix dep rm",
		HTTP:  apiDelete(wire.RouteTaskDep),
		Web:   webPost(web.RouteTaskDepDel),
		TUI:   "detail",
	},
	{
		Name: "dependency.list", Method: "ListDependencies",
		Scope: core.ScopeTaskRead,
		CLI:   "tix dep ls",
		HTTP:  apiGet(wire.RouteTaskDeps),
		Web:   webGet(web.RouteTask, tplTask),
		TUI:   "detail",
	},
	{
		Name: "dependency.graph", Method: "DependencyGraph",
		Scope: core.ScopeTaskRead,
		CLI:   "tix dep graph",
		HTTP:  apiGet(wire.RouteTaskDepGraph),
		Web:   webGet(web.RouteTaskDepGraph, tplDepGraph),
		Exempt: []Exemption{off(SurfaceTUI, "the detail pane lists what a task waits on in text, and a terminal "+
			"cell grid has no room for a layered drawing; tix dep graph prints the same graph as a tree")},
	},
	{
		Name: "tag.add", Method: "AddTag", Contract: Contract{Body: httpapi.TagRequest{}},
		Scope: core.ScopeTaskWrite,
		CLI:   "tix tag add",
		HTTP:  apiPost(wire.RouteTaskLabels),
		Web:   webPost(web.RouteTaskTags),
		TUI:   "detail",
	},
	{
		Name: "tag.remove", Method: "RemoveTag",
		Scope: core.ScopeTaskWrite,
		CLI:   "tix tag rm",
		HTTP:  apiDelete(wire.RouteTaskLabel),
		Web:   webPost(web.RouteTaskTagDel),
		TUI:   "detail",
	},
	{
		Name: "task.star", Method: "StarTask",
		Scope: core.ScopeTaskRead,
		CLI:   "tix task star",
		HTTP:  apiPut(wire.RouteTaskStar),
		Web:   webPost(web.RouteTaskStar),
		TUI:   "board",
	},
	{
		Name: "task.check", Method: "CheckTaskItem",
		Scope: core.ScopeTaskWrite,
		CLI:   "tix task check",
		HTTP:  apiPost(wire.RouteTaskChecklist),
		Web:   webPost(web.RouteTaskChecklist),
		TUI:   "board",
	},
	{
		Name: "task.unstar", Method: "UnstarTask",
		Scope: core.ScopeTaskRead,
		CLI:   "tix task unstar",
		HTTP:  apiDelete(wire.RouteTaskStar),
		Web:   webPost(web.RouteTaskUnstar),
		TUI:   "board",
	},
	{
		Name: "task.snooze", Method: "SnoozeTask",
		Scope: core.ScopeTaskWrite,
		CLI:   "tix task snooze",
		HTTP:  apiPut(wire.RouteTaskSnooze),
		Web:   webPost(web.RouteTaskSnooze),
		TUI:   "board",
	},
	{
		Name: "task.level", Method: "SetTaskLevel",
		Scope: core.ScopeProjectWrite,
		CLI:   "tix task level",
		HTTP:  apiPut(wire.RouteTaskLevel),
		Web:   webPost(web.RouteTaskLevel),
		TUI:   "board",
	},
	{
		Name: "task.unsnooze", Method: "UnsnoozeTask",
		Scope: core.ScopeTaskWrite,
		CLI:   "tix task unsnooze",
		HTTP:  apiDelete(wire.RouteTaskSnooze),
		Web:   webPost(web.RouteTaskUnsnooze),
		TUI:   "board",
	},
	{
		Name: "task.wake", Method: "WakeSnoozed", Contract: Contract{Body: httpapi.SweepRequest{}, OptionalBody: true, Resp: httpapi.WakeResult{}},
		Scope: core.ScopeTaskWrite,
		CLI:   "tix task wake",
		HTTP:  apiPost(wire.RouteSnoozeWake),
		Exempt: []Exemption{
			off(SurfaceWeb, "waking snoozed tasks is a background loop beside the lease sweep, not an operator action"),
			off(SurfaceTUI, "waking snoozed tasks is a background loop beside the lease sweep, not an operator action"),
		},
	},
	{
		Name: "view.groups", Method: "ListGroupPrefs",
		Scope: core.ScopeTaskRead,
		CLI:   "tix view ls",
		HTTP:  apiGet(wire.RouteViewGroups),
		Web:   webGet(web.RouteTasks, tplTasks),
		TUI:   "board",
	},
	{
		Name: "view.group.set", Method: "SetGroupPref",
		Scope: core.ScopeTaskRead,
		CLI:   "tix view set",
		HTTP:  apiPatch(wire.RouteViewGroup),
		Web:   webPost(web.RouteViewGroup),
		TUI:   "board",
	},
	{
		Name: "view.order", Method: "OrderGroups",
		Scope: core.ScopeTaskRead,
		CLI:   "tix view order",
		HTTP:  apiPut(wire.RouteViewOrder),
		Web:   webPost(web.RouteViewOrder),
		TUI:   "board",
	},
	{
		Name: "view.reset", Method: "ResetGroupPrefs", Contract: Contract{Query: httpapi.GroupQuery{}},
		Scope: core.ScopeTaskRead,
		CLI:   "tix view reset",
		HTTP:  apiDelete(wire.RouteViewGroups),
		Web:   webPost(web.RouteViewReset),
		TUI:   "board",
	},
	{
		Name: "filter.list", Method: "ListSavedFilters",
		Scope: core.ScopeTaskRead,
		CLI:   "tix filter ls",
		HTTP:  apiGet(wire.RouteFilters),
		Web:   webGet(web.RouteTasks, tplTasks),
		TUI:   "board",
	},
	{
		Name: "filter.show", Method: "GetSavedFilter",
		Scope: core.ScopeTaskRead,
		CLI:   "tix filter show",
		HTTP:  apiGet(wire.RouteFilter),
		Web:   webGet(web.RouteFilterOpen, tplTasks),
		Exempt: []Exemption{
			off(SurfaceTUI, "the picker applies a filter from the list it already read; one filter by name is tix filter show"),
		},
	},
	{
		Name: "filter.save", Method: "CreateSavedFilter", Contract: Contract{Status: http.StatusCreated},
		Scope: core.ScopeTaskRead,
		CLI:   "tix filter save",
		HTTP:  apiPost(wire.RouteFilters),
		Web:   webPost(web.RouteFilters),
		TUI:   "board",
	},
	{
		Name: "filter.update", Method: "UpdateSavedFilter",
		Scope: core.ScopeTaskRead,
		CLI:   "tix filter set",
		HTTP:  apiPatch(wire.RouteFilter),
		Web:   webPost(web.RouteFilterEdit),
		Exempt: []Exemption{
			off(SurfaceTUI, "the terminal applies and saves filters; renaming, sharing and editing one is done in the browser sidebar or with tix filter set"),
		},
	},
	{
		Name: "filter.order", Method: "OrderSavedFilters",
		Scope: core.ScopeTaskRead,
		CLI:   "tix filter order",
		HTTP:  apiPut(wire.RouteFilterOrder),
		Web:   webPost(web.RouteFilterMove),
		Exempt: []Exemption{
			off(SurfaceTUI, "the terminal's picker lists filters in the order kept elsewhere; ordering them is done in the browser sidebar or with tix filter order"),
		},
	},
	{
		Name: "filter.delete", Method: "DeleteSavedFilter",
		Scope: core.ScopeTaskRead,
		CLI:   "tix filter rm",
		HTTP:  apiDelete(wire.RouteFilter),
		Web:   webPost(web.RouteFilterDelete),
		Exempt: []Exemption{
			off(SurfaceTUI, "removing a saved filter is done in the browser sidebar or with tix filter rm; the terminal applies and saves them"),
		},
	},
	{
		Name: "inbox.list", Method: "ListInbox", Contract: Contract{Query: httpapi.InboxQuery{}},
		Scope: core.ScopeTaskRead,
		CLI:   "tix inbox ls",
		HTTP:  apiGet(wire.RouteInbox),
		Web:   webGet(web.RouteInbox, tplInbox),
		TUI:   "inbox",
	},
	{
		Name: "inbox.count", Method: "CountInbox",
		Scope: core.ScopeTaskRead,
		CLI:   "tix inbox count",
		HTTP:  apiGet(wire.RouteInboxCount),
		Web:   webGet(web.RouteInboxBadge, tplInbox),
		TUI:   "inbox",
	},
	{
		Name: "inbox.read", Method: "ReadInboxItem",
		Scope: core.ScopeTaskRead,
		CLI:   "tix inbox read",
		HTTP:  apiPut(wire.RouteInboxRead),
		Web:   webPost(web.RouteInboxRead),
		TUI:   "inbox",
	},
	{
		Name: "inbox.unread", Method: "UnreadInboxItem",
		Scope: core.ScopeTaskRead,
		CLI:   "tix inbox unread",
		HTTP:  apiDelete(wire.RouteInboxRead),
		Web:   webPost(web.RouteInboxUnread),
		TUI:   "inbox",
	},
	{
		Name: "inbox.read_all", Method: "ReadAllInbox",
		Scope: core.ScopeTaskRead,
		CLI:   "tix inbox read-all",
		HTTP:  apiPost(wire.RouteInboxReadAll),
		Web:   webPost(web.RouteInboxReadAll),
		TUI:   "inbox",
	},
	{
		Name: "inbox.prefs", Method: "GetInboxPrefs",
		Scope:  core.ScopeTaskRead,
		CLI:    "tix inbox prefs",
		HTTP:   apiGet(wire.RouteInboxPrefs),
		Web:    webGet(web.RouteSettings, tplSettings),
		Exempt: []Exemption{off(SurfaceTUI, "mutes are a setting, and the terminal interface has no settings screen; set them from the browser or tix inbox prefs")},
	},
	{
		Name: "inbox.prefs.set", Method: "PutInboxPrefs",
		Scope:  core.ScopeTaskRead,
		CLI:    "tix inbox prefs",
		HTTP:   apiPut(wire.RouteInboxPrefs),
		Web:    webPost(web.RouteInboxMutes),
		Exempt: []Exemption{off(SurfaceTUI, "mutes are a setting, and the terminal interface has no settings screen; set them from the browser or tix inbox prefs")},
	},
	{
		Name: "time.settings", Method: "GetTimeSettings",
		CLI:    "tix user time",
		HTTP:   apiGet(wire.RouteTimeSettings),
		Web:    webGet(web.RouteSettings, tplSettings),
		Exempt: []Exemption{off(SurfaceTUI, "read when the interface opens to choose how it draws every date; it has no view of its own, and the settings screen shows the value in force")},
	},
	{
		Name: "time.prefs.set", Method: "SetTimePrefs",
		CLI:    "tix user time",
		HTTP:   apiPatch(wire.RouteTimeSettings),
		Web:    webPost(web.RouteTimeFormat),
		Exempt: []Exemption{off(SurfaceTUI, "the terminal settings screen changes this machine's output.time_format and output.timezone, which win over the account's; set the account's own with tix user time or in the browser")},
	},
	{
		Name: "inbox.channel.list", Method: "ListInboxChannels",
		Scope:  core.ScopeTaskRead,
		CLI:    "tix inbox channel ls",
		HTTP:   apiGet(wire.RouteChannels),
		Web:    webGet(web.RouteSettings, tplSettings),
		Exempt: []Exemption{off(SurfaceTUI, "notification channels are a setting, and the terminal interface has no settings screen for the account; manage them from the browser or tix inbox channel")},
	},
	{
		Name: "inbox.channel.add", Method: "CreateInboxChannel", Contract: Contract{Status: http.StatusCreated},
		Scope:  core.ScopeTaskRead,
		CLI:    "tix inbox channel add",
		HTTP:   apiPost(wire.RouteChannels),
		Web:    webPost(web.RouteChannels),
		Exempt: []Exemption{off(SurfaceTUI, "notification channels are a setting, and the terminal interface has no settings screen for the account; manage them from the browser or tix inbox channel")},
	},
	{
		Name: "inbox.channel.edit", Method: "UpdateInboxChannel",
		Scope:  core.ScopeTaskRead,
		CLI:    "tix inbox channel edit",
		HTTP:   apiPatch(wire.RouteChannel),
		Web:    webPost(web.RouteChannelEdit),
		Exempt: []Exemption{off(SurfaceTUI, "notification channels are a setting, and the terminal interface has no settings screen for the account; manage them from the browser or tix inbox channel")},
	},
	{
		Name: "inbox.channel.rm", Method: "DeleteInboxChannel",
		Scope:  core.ScopeTaskRead,
		CLI:    "tix inbox channel rm",
		HTTP:   apiDelete(wire.RouteChannel),
		Web:    webPost(web.RouteChannelDelete),
		Exempt: []Exemption{off(SurfaceTUI, "notification channels are a setting, and the terminal interface has no settings screen for the account; manage them from the browser or tix inbox channel")},
	},
	{
		Name: "inbox.channel.test", Method: "TestInboxChannel",
		Scope:  core.ScopeTaskRead,
		CLI:    "tix inbox channel test",
		HTTP:   apiPost(wire.RouteChannelTest),
		Web:    webPost(web.RouteChannelTest),
		Exempt: []Exemption{off(SurfaceTUI, "notification channels are a setting, and the terminal interface has no settings screen for the account; manage them from the browser or tix inbox channel")},
	},
	{
		Name: "inbox.channel.deliveries", Method: "ListChannelDeliveries", Contract: Contract{Query: httpapi.PageQuery{}},
		Scope:  core.ScopeTaskRead,
		CLI:    "tix inbox channel deliveries",
		HTTP:   apiGet(wire.RouteChannelDeliveries),
		Web:    webGet(web.RouteChannel, tplChannel),
		Exempt: []Exemption{off(SurfaceTUI, "notification channels are a setting, and the terminal interface has no settings screen for the account; manage them from the browser or tix inbox channel")},
	},
	{
		Name: "inbox.channel.redeliver", Method: "RedeliverChannelDelivery",
		Scope:  core.ScopeTaskRead,
		CLI:    "tix inbox channel redeliver",
		HTTP:   apiPost(wire.RouteChannelRedeliver),
		Web:    webPost(web.RouteChannelRedeliver),
		Exempt: []Exemption{off(SurfaceTUI, "notification channels are a setting, and the terminal interface has no settings screen for the account; manage them from the browser or tix inbox channel")},
	},
	{
		Name: "tag.list", Method: "ListTags",
		Scope: core.ScopeTaskRead,
		CLI:   "tix tag ls",
		HTTP:  apiGet(wire.RouteLabels),
		Web:   webGet(web.RouteTasks, tplTasks),
		TUI:   "detail",
	},
	{
		Name: "comment.add", Method: "AddComment", Contract: Contract{Body: httpapi.CommentRequest{}, Status: http.StatusCreated},
		Scope: core.ScopeCommentWrite,
		CLI:   "tix comment add",
		HTTP:  apiPost(wire.RouteTaskComments),
		Web:   webPost(web.RouteTaskComments),
		TUI:   "detail",
	},
	{
		Name: "comment.list", Method: "ListComments",
		Scope: core.ScopeTaskRead,
		CLI:   "tix comment ls",
		HTTP:  apiGet(wire.RouteTaskComments),
		Web:   webGet(web.RouteTask, tplTask),
		TUI:   "detail",
	},
	{
		Name: "comment.edit", Method: "EditComment", Contract: Contract{Body: httpapi.CommentRequest{}},
		Scope: core.ScopeCommentWrite,
		CLI:   "tix comment edit",
		HTTP:  apiPatch(wire.RouteComment),
		Web:   webPost(web.RouteCommentEdit),
		TUI:   "detail",
	},
	{
		Name: "comment.delete", Method: "DeleteComment",
		Scope: core.ScopeCommentWrite,
		CLI:   "tix comment rm",
		HTTP:  apiDelete(wire.RouteComment),
		Web:   webPost(web.RouteCommentDel),
		TUI:   "detail",
	},
	{
		Name: "comment.react", Method: "AddReaction",
		Scope: core.ScopeCommentWrite,
		CLI:   "tix comment react",
		HTTP:  apiPut(wire.RouteCommentReaction),
		Web:   webPost(web.RouteCommentReact),
		TUI:   "detail",
	},
	{
		Name: "comment.unreact", Method: "RemoveReaction",
		Scope: core.ScopeCommentWrite,
		CLI:   "tix comment react",
		HTTP:  apiDelete(wire.RouteCommentReaction),
		Web:   webPost(web.RouteCommentUnreact),
		TUI:   "detail",
	},
	{
		Name: "artifact.put", Method: "PutArtifact",
		Scope: core.ScopeArtifactWrite,
		CLI:   "tix artifact put",
		HTTP:  apiPut(wire.RouteTaskArtifacts),
		Web:   webPost(web.RouteTaskArts),
		TUI:   "detail",
		Limits: []Limitation{{SurfaceTUI,
			"the prompt gathers a name and the form gathers a kind, which is all the service requires; a payload, a content type and an inline blob are structured input no terminal control gathers, so `tix artifact put` and the api record those"}},
	},
	{
		Name: "artifact.limits", Method: "ArtifactLimits",
		Scope: core.ScopeTaskRead,
		CLI:   "tix artifact limits",
		HTTP:  apiGet(wire.RouteArtifactLimits),
		Web:   webGet(web.RouteTask, tplTask),
		TUI:   "tenant",
	},
	{
		Name: "artifact.list", Method: "ListArtifacts",
		Scope: core.ScopeTaskRead,
		CLI:   "tix artifact ls",
		HTTP:  apiGet(wire.RouteTaskArtifacts),
		Web:   webGet(web.RouteTask, tplTask),
		TUI:   "detail",
	},

	{
		Name: "claim.task", Method: "ClaimTask", Contract: Contract{OptionalBody: true},
		Scope: core.ScopeTaskClaim,
		CLI:   "tix claim task",
		HTTP:  apiPost(wire.RouteTaskClaim),
		TUI:   "board",
		Exempt: []Exemption{
			off(SurfaceWeb, "claiming is the agent work queue; the lease token it returns belongs to the worker and is never displayed in a browser"),
		},
	},
	{
		Name: "task.lease", Method: "TaskLease",
		Scope: core.ScopeTaskRead,
		CLI:   "tix task show",
		HTTP:  apiGet(wire.RouteTaskLease),
		Web:   webGet(web.RouteTask, tplTask),
		TUI:   "detail",
	},
	{
		Name: "claim.next", Method: "ClaimNext", Contract: Contract{OptionalBody: true},
		Scope: core.ScopeTaskClaim,
		CLI:   "tix claim next",
		HTTP:  apiPost(wire.RouteClaimNext),
		TUI:   "board",
		Exempt: []Exemption{
			off(SurfaceWeb, "claiming is the agent work queue; a browser operator picks a task by name instead"),
		},
	},
	{
		Name: "claim.renew", Method: "RenewLease", Contract: Contract{Body: httpapi.RenewRequest{}},
		Scope: core.ScopeTaskClaim,
		CLI:   "tix claim renew",
		HTTP:  apiPost(wire.RouteTaskClaimRenew),
		TUI:   "board",
		Exempt: []Exemption{
			off(SurfaceWeb, "a lease is renewed by the worker holding its token, which a browser session does not hold"),
		},
	},
	{
		Name: "claim.release", Method: "ReleaseLease", Contract: Contract{Body: httpapi.ReleaseRequest{}},
		Scope: core.ScopeTaskClaim,
		CLI:   "tix claim release",
		HTTP:  apiPost(wire.RouteTaskClaimRelease),
		TUI:   "board",
		Exempt: []Exemption{
			off(SurfaceWeb, "a lease is released by the worker holding its token, which a browser session does not hold"),
		},
	},
	{
		Name: "claim.reclaim", Method: "ForceReclaim", Contract: Contract{OptionalBody: true},
		Scope: core.ScopeTaskReclaim,
		CLI:   "tix claim reclaim",
		HTTP:  apiPost(wire.RouteTaskClaimReclaim),
		Web:   webPost(web.RouteTaskReclaim),
		TUI:   "board",
	},
	{
		Name: "claim.sweep", Method: "SweepLeases", Contract: Contract{Body: httpapi.SweepRequest{}, OptionalBody: true, Resp: httpapi.SweepResult{}},
		Scope: core.ScopeTaskWrite,
		CLI:   "tix claim sweep",
		HTTP:  apiPost(wire.RouteClaimSweep),
		Exempt: []Exemption{
			off(SurfaceWeb, "lease sweeping is a background maintenance loop, not an operator action"),
			off(SurfaceTUI, "lease sweeping is a background maintenance loop, not an operator action"),
		},
	},

	{
		Name: "stats.read", Method: "Stats", Contract: Contract{Query: httpapi.StatsQuery{}},
		Scope: core.ScopeTaskRead,
		CLI:   "tix stats",
		HTTP:  apiGet(wire.RouteStats),
		Web:   webGet(web.RouteStats, tplStats),
		TUI:   "stats",
	},

	{
		Name: "audit.list", Method: "ListAudit", Contract: Contract{Query: httpapi.AuditQuery{}},
		Scope: core.ScopeAuditRead,
		CLI:   "tix audit ls",
		HTTP:  apiGet(wire.RouteAudit),
		Web:   webGet(web.RouteActivity, tplActivity),
		// The history view, which is the stored log rather than the live tail
		// the activity view draws. The two are separate screens because they
		// answer different questions from different sources, and because this
		// one is offered on audit:read where that one is offered on
		// event:subscribe.
		TUI: "history",
	},
	{
		Name: "audit.facets", Method: "AuditFacets",
		Scope: core.ScopeAuditRead,
		CLI:   "tix audit facets",
		HTTP:  apiGet(wire.RouteAuditFacets),
		// The Activity screen offers the token names and actions it lists.
		Web: webGet(web.RouteActivity, tplActivity),
		// The activity view's filter bar completes actors and tokens from it.
		TUI: "activity",
	},
	{
		Name: "event.subscribe", Method: "Subscribe", Contract: Contract{Body: None{}, Resp: None{}, Status: http.StatusSwitchingProtocols},
		Scope: core.ScopeEventSubscribe,
		CLI:   "tix watch",
		HTTP:  apiGet(wire.RouteEvents),
		// The subscription runs under every view, but the activity screen is
		// the one built to draw it, so that is where the binding belongs.
		TUI: "activity",
		Exempt: []Exemption{
			off(SurfaceWeb, "the browser consumes the event stream over the websocket route rather than calling the method from a screen"),
		},
	},
	{
		Name: "event.poll", Method: "PollEvents", Contract: Contract{Query: httpapi.EventPollQuery{}},
		Scope: core.ScopeEventSubscribe,
		CLI:   "tix events",
		HTTP:  apiGet(wire.RouteEventsPoll),
		Exempt: []Exemption{
			off(SurfaceWeb, "the browser follows events over the websocket; the poll is a fallback for clients whose network breaks websockets"),
			off(SurfaceTUI, "the terminal views subscribe to the event stream directly and have no network to fall back from"),
		},
	},
	{
		Name: "retention.prune", Method: "Prune", Contract: Contract{OptionalBody: true},
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix prune",
		HTTP:  apiPost(wire.RoutePrune),
		Web:   webPost(web.RoutePrune),
		TUI:   "integrations",
	},
	{
		Name: "retention.get", Method: "GetRetention",
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix retention show",
		HTTP:  apiGet(wire.RouteRetention),
		Web:   webGet(web.RouteTenant, tplTenant),
		TUI:   "integrations",
	},
	{
		Name: "retention.put", Method: "PutRetention",
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix retention set",
		HTTP:  apiPut(wire.RouteRetention),
		Web:   webPost(web.RouteRetention),
		TUI:   "integrations",
	},

	{
		Name: "housekeeping.get", Method: "GetHousekeeping", Contract: Contract{Query: httpapi.ProjectQuery{}},
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix cleanup show",
		HTTP:  apiGet(wire.RouteHousekeeping),
		Web:   webGet(web.RouteTenant, tplTenant),
		Exempt: []Exemption{
			off(SurfaceTUI, "cleanup rules are tenant administration, set on the Tenant screen, the command line or the API; the board only shows what they moved, in the trash"),
		},
	},
	{
		Name: "housekeeping.put", Method: "PutHousekeeping",
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix cleanup set",
		HTTP:  apiPut(wire.RouteHousekeeping),
		Web:   webPost(web.RouteHousekeeping),
		Exempt: []Exemption{
			off(SurfaceTUI, "cleanup rules are tenant administration, set on the Tenant screen, the command line or the API; the board only shows what they moved, in the trash"),
		},
	},
	{
		Name: "housekeeping.run", Method: "RunHousekeeping", Contract: Contract{OptionalBody: true},
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix cleanup run",
		HTTP:  apiPost(wire.RouteHousekeepingRun),
		Web:   webPost(web.RouteHousekeepingRun),
		Exempt: []Exemption{
			off(SurfaceTUI, "tix serve runs cleanup on the retention tick; running it by hand is an administration step for the Tenant screen or the command line"),
		},
	},

	{
		Name: "actor.list", Method: "ListActors",
		CLI:  "tix actor ls",
		HTTP: apiGet(wire.RouteActors),
		Web:  webGet(web.RouteActors, tplActors),
		// The assignee picker offers the directory this lists. It is bound to
		// the detail view rather than the board because the listing needs no
		// scope, and binding a scopeless read to the board would offer a board
		// to a reader who may read no task on it.
		TUI: "detail",
	},
	{
		Name: "actor.show", Method: "GetActor",
		CLI:  "tix actor show",
		HTTP: apiGet(wire.RouteActor),
		// The detail view resolves every identifier a task and its comments
		// name to a handle, which is this lookup and nothing else.
		TUI: "detail",
		Web: webGet(web.RouteActor, tplActor),
	},
	{
		Name: "actor.avatar.set", Method: "SetActorAvatar",
		// task:read is the least it needs: the caller's own picture. Another
		// actor's needs user:admin as well, which the service decides.
		Scope: core.ScopeTaskRead,
		CLI:   "tix account avatar set",
		HTTP:  apiPut(wire.RouteActorAvatar),
		Web:   webPost(web.RouteActorAvatar),
		Exempt: []Exemption{
			off(SurfaceTUI, avatarInTUI+"; tix account avatar set FILE uploads one, and over the same ssh connection "+
				"ssh HOST account avatar set - < FILE"),
		},
	},
	{
		Name: "actor.avatar.remove", Method: "RemoveActorAvatar",
		Scope: core.ScopeTaskRead,
		CLI:   "tix account avatar rm",
		HTTP:  apiDelete(wire.RouteActorAvatar),
		Web:   webPost(web.RouteActorAvatarRemove),
		Exempt: []Exemption{
			off(SurfaceTUI, avatarInTUI+"; tix account avatar rm removes one, from a shell or over the same ssh connection"),
		},
	},
	{
		Name: "actor.avatar", Method: "GetActorAvatar", Contract: Contract{Resp: None{}, Status: http.StatusOK, Content: contentImage, Also: map[int]any{http.StatusNotModified: None{}}},
		// No scope: the directory needs none, and a picture is part of it.
		CLI:  "tix actor avatar",
		HTTP: apiGet(wire.RouteActorAvatar),
		Web:  webAsset(web.RouteActorAvatar),
		Exempt: []Exemption{
			off(SurfaceTUI, avatarInTUI+"; tix actor avatar REF saves one"),
		},
	},
	{
		Name: "agent.create", Method: "CreateAgent", Contract: Contract{Status: http.StatusCreated},
		// task:write is what the service refuses a reader holding nothing
		// for: a member may create an agent and a viewer may not. token:admin
		// may as well, which the service decides.
		Scope: core.ScopeTaskWrite,
		CLI:   "tix actor create",
		HTTP:  apiPost(wire.RouteActors),
		Web:   webPost(web.RouteActors),
		Exempt: []Exemption{
			off(SurfaceTUI, agentsInTUI+"; tix actor create HANDLE adds one, over the same ssh connection too"),
		},
	},
	{
		Name: "agent.owner", Method: "SetAgentOwner",
		Scope: core.ScopeTokenAdmin,
		CLI:   "tix actor transfer",
		HTTP:  apiPut(wire.RouteActorOwner),
		Web:   webPost(web.RouteActorOwner),
		Exempt: []Exemption{
			off(SurfaceTUI, agentsInTUI+"; tix actor transfer HANDLE --owner PERSON hands one over, over the same ssh "+
				"connection too"),
		},
	},
	{
		Name: "agent.visibility", Method: "SetAgentVisibility",
		// The agent's owner, a member, or a tenant admin may; the service
		// decides which, as it does for creating one.
		Scope: core.ScopeTaskWrite,
		CLI:   "tix actor edit",
		HTTP:  apiPut(wire.RouteActorVisibility),
		Web:   webPost(web.RouteActorVisibility),
		Exempt: []Exemption{
			off(SurfaceTUI, agentsInTUI+"; tix actor edit HANDLE --visibility MODE sets one, over the same ssh "+
				"connection too"),
		},
	},
	{
		Name: "actor.rename", Method: "RenameActor",
		Scope: core.ScopeUserAdmin,
		CLI:   "tix actor rename",
		HTTP:  apiPut(wire.RouteActorHandle),
		Web:   webPost(web.RouteActorHandle),
		TUI:   "people",
		Limits: []Limitation{{SurfaceTUI, "the people screen's edit form renames a person; an agent has no " +
			"terminal screen, so tix actor rename OLD NEW renames one, over the same ssh connection too"}},
	},
	{
		Name: "user.create", Method: "CreateUser", Contract: Contract{Status: http.StatusCreated},
		Scope: core.ScopeUserAdmin,
		CLI:   "tix user create",
		HTTP:  apiPost(wire.RouteUsers),
		Web:   webPost(web.RouteUsers),
		TUI:   "people",
	},
	{
		Name: "user.show", Method: "GetUser",
		Scope: core.ScopeUserAdmin,
		CLI:   "tix user show",
		HTTP:  apiGet(wire.RouteUser),
		TUI:   "people",
		Exempt: []Exemption{
			off(SurfaceWeb, "the user administration list already shows every field a single user screen would show"),
		},
	},
	{
		Name: "user.list", Method: "ListUsers", Contract: Contract{Query: httpapi.UserListQuery{}},
		Scope: core.ScopeUserAdmin,
		CLI:   "tix user ls",
		HTTP:  apiGet(wire.RouteUsers),
		Web:   webGet(web.RouteUsers, tplUsers),
		TUI:   "people",
	},
	{
		Name: "user.update", Method: "UpdateUser",
		Scope: core.ScopeUserAdmin,
		CLI:   "tix user edit",
		HTTP:  apiPatch(wire.RouteUser),
		Web:   webPost(web.RouteUserUpdate),
		TUI:   "people",
	},
	{
		Name: "user.delete", Method: "DeleteUser",
		Scope: core.ScopeUserAdmin,
		CLI:   "tix user rm",
		HTTP:  apiDelete(wire.RouteUser),
		Web:   webPost(web.RouteUserDelete),
		TUI:   "people",
	},
	{
		Name: "tenant.user.list", Method: "ListTenantUsers", Contract: Contract{Query: httpapi.UserListQuery{}},
		Scope: core.ScopeGlobalAdmin,
		CLI:   "tix tenant user ls",
		HTTP:  apiGet(wire.RouteTenantUsers),
		Web:   webGet(web.RouteGlobalTenant, tplGlobalUsr),
		TUI:   "globaladmin",
	},
	{
		Name: "tenant.user.create", Method: "CreateTenantUser", Contract: Contract{Status: http.StatusCreated},
		Scope: core.ScopeGlobalAdmin,
		CLI:   "tix tenant user create",
		HTTP:  apiPost(wire.RouteTenantUsers),
		Web:   webPost(web.RouteGlobalUsers),
		TUI:   "globaladmin",
	},
	{
		Name: "account.log", Method: "GetAccountLog",
		CLI:  "tix account log",
		HTTP: apiGet(wire.RouteAccountLog),
		Web:  webGet(web.RouteAccount, tplAcctLog),
		TUI:  "account",
	},
	{
		Name: "session.list", Method: "ListSessions",
		CLI:  "tix account sessions",
		HTTP: apiGet(wire.RouteAccountSessions),
		Web:  webGet(web.RouteSettings, tplSettings),
		TUI:  "account",
	},
	{
		Name: "session.revoke", Method: "RevokeSession",
		CLI:  "tix account sessions revoke",
		HTTP: apiDelete(wire.RouteAccountSession),
		Web:  webPost(web.RouteSessionRevoke),
		TUI:  "account",
	},
	{
		Name: "account.log.any", Method: "GetAccountLogFor",
		Scope: core.ScopeGlobalAdmin,
		CLI:   "tix global-admin account-log",
		HTTP:  apiGet(wire.RouteAccountLogFor),
		Web:   webGet(web.RouteGlobalAccount, tplAcctLog),
		TUI:   "globaladmin",
	},
	{
		Name: "account.list.any", Method: "ListAccounts", Contract: Contract{Query: httpapi.AccountListQuery{}},
		Scope: core.ScopeGlobalAdmin,
		CLI:   "tix global-admin accounts",
		HTTP:  apiGet(wire.RouteAccounts),
		Web:   webGet(web.RouteGlobal, tplGlobal),
		Exempt: []Exemption{
			off(SurfaceTUI, "the listing exists to offer suggestions under the browser's First admins inputs; the global admin view's create tenant form takes a handle as well as an address, which the service resolves, and a tenant's people are already listed there"),
		},
	},
	{
		Name: "tenant.member.add", Method: "AddTenantMember", Contract: Contract{Status: http.StatusCreated},
		Scope: core.ScopeGlobalAdmin,
		CLI:   "tix tenant user add",
		HTTP:  apiPost(wire.RouteTenantMembers),
		Web:   webPost(web.RouteGlobalMembers),
		TUI:   "globaladmin",
	},
	{
		Name: "tenant.user.update", Method: "UpdateTenantUser",
		Scope: core.ScopeGlobalAdmin,
		CLI:   "tix tenant user edit",
		HTTP:  apiPatch(wire.RouteTenantUser),
		Web:   webPost(web.RouteGlobalUserUpdate),
		TUI:   "globaladmin",
	},
	{
		Name: "tenant.user.delete", Method: "DeleteTenantUser",
		Scope: core.ScopeGlobalAdmin,
		CLI:   "tix tenant user rm",
		HTTP:  apiDelete(wire.RouteTenantUser),
		Web:   webPost(web.RouteGlobalUserDelete),
		TUI:   "globaladmin",
	},
	{
		Name: "global_admin.list", Method: "ListGlobalAdmins",
		Scope: core.ScopeGlobalAdmin,
		CLI:   "tix global-admin ls",
		HTTP:  apiGet(wire.RouteGlobalAdmins),
		Web:   webGet(web.RouteGlobal, tplGlobal),
		TUI:   "globaladmin",
	},
	{
		Name: "global_admin.grant", Method: "GrantGlobalAdmin",
		Scope: core.ScopeGlobalAdmin,
		CLI:   "tix global-admin grant",
		HTTP:  apiPost(wire.RouteGlobalAdmins),
		Web:   webPost(web.RouteGlobalAdmins),
		TUI:   "globaladmin",
	},
	{
		Name: "global_admin.revoke", Method: "RevokeGlobalAdmin",
		Scope: core.ScopeGlobalAdmin,
		CLI:   "tix global-admin revoke",
		HTTP:  apiDelete(wire.RouteGlobalAdmin),
		Web:   webPost(web.RouteGlobalAdminRevoke),
		TUI:   "globaladmin",
	},
	{
		Name: "invite.create", Method: "CreateInvite", Contract: Contract{Status: http.StatusCreated},
		Scope: core.ScopeUserAdmin,
		CLI:   "tix user invite",
		HTTP:  apiPost(wire.RouteInvites),
		Web:   webPost(web.RouteInvites),
		TUI:   "people",
	},
	{
		Name: "invite.list", Method: "ListInvites",
		Scope: core.ScopeUserAdmin,
		CLI:   "tix user invite ls",
		HTTP:  apiGet(wire.RouteInvites),
		Web:   webGet(web.RouteUsers, tplUsers),
		TUI:   "people",
	},
	{
		Name: "invite.revoke", Method: "RevokeInvite",
		Scope: core.ScopeUserAdmin,
		CLI:   "tix user invite revoke",
		HTTP:  apiDelete(wire.RouteInvite),
		Web:   webPost(web.RouteInviteRevoke),
		TUI:   "people",
	},
	{
		Name: "invite.reissue", Method: "ReissueInvite", Contract: Contract{OptionalBody: true},
		Scope: core.ScopeUserAdmin,
		CLI:   "tix user invite reissue",
		HTTP:  apiPost(wire.RouteInviteReissue),
		Web:   webPost(web.RouteInviteReissue),
		TUI:   "people",
	},
	{
		Name: "invite.preview", Method: "PreviewInvite", Contract: Contract{Public: true},
		HTTP: apiGet(wire.RouteInviteToken),
		Web:  webGet(web.RouteInviteAccept, tplInvite),
		Exempt: []Exemption{
			off(SurfaceCLI, "the invited person opens the link in a browser before they have an account, let alone a configured command line"),
			off(SurfaceTUI, "the invited person has no account to reach the terminal interface with until the invite is accepted"),
		},
	},
	{
		Name: "invite.accept", Method: "AcceptInvite", Contract: Contract{Public: true},
		HTTP: apiPost(wire.RouteInviteToken),
		Web:  webPost(web.RouteInviteAccept),
		Exempt: []Exemption{
			off(SurfaceCLI, "the invited person opens the link in a browser before they have an account, let alone a configured command line"),
			off(SurfaceTUI, "the invited person has no account to reach the terminal interface with until the invite is accepted"),
		},
	},
	{
		Name: "session.login", Method: "Login", Contract: Contract{Body: httpapi.LoginRequest{}, Public: true},
		CLI:  "tix login",
		HTTP: apiPost(wire.RouteLogin),
		Web:  webPost(web.RouteLogin),
		Exempt: []Exemption{
			off(SurfaceTUI, "the interface opens on a session that already exists; tix login establishes it before the program starts"),
			off(SurfaceSSH, "an ssh session is already signed in by its key, and tix login writes a token into a local configuration the server has no business touching"),
		},
	},
	{
		Name: "session.signup", Method: "SignUp", Contract: Contract{Public: true},
		CLI:  "tix signup",
		HTTP: apiPost(wire.RouteSignUp),
		Web:  webPost(web.RouteSignUp),
		Exempt: []Exemption{
			off(SurfaceTUI, "the interface opens on a session that already exists; a person with no account signs up in the browser or with tix signup first"),
			off(SurfaceSSH, "an ssh session is signed in by a key an account already holds, and a key nobody holds is refused rather than given an account"),
		},
	},
	{
		Name: "session.policy", Method: "SessionPolicy", Contract: Contract{Public: true},
		CLI:  "tix tenant session-policy",
		HTTP: apiGet(wire.RouteSessionPolicy),
		Web:  webGet(web.RouteLogin, tplLogin),
		TUI:  "tenant",
	},
	{
		Name: "session.ssh_challenge", Method: "SSHLoginChallenge", Contract: Contract{Public: true},
		CLI:  "tix login",
		HTTP: apiPost(wire.RouteSSHChallenge),
		Exempt: []Exemption{
			off(SurfaceWeb, "a browser cannot reach ssh-agent or a private key, so it has nothing to sign a challenge with"),
			off(SurfaceTUI, "the interface opens on a session that already exists; the ssh listener has already proved the key"),
			off(SurfaceSSH, "an ssh session is already signed in by its key, and tix login writes a token into a local configuration the server has no business touching"),
		},
	},
	{
		Name: "session.ssh_login", Method: "SSHLogin", Contract: Contract{Public: true},
		CLI:  "tix login",
		HTTP: apiPost(wire.RouteSSHVerify),
		Exempt: []Exemption{
			off(SurfaceWeb, "a browser cannot reach ssh-agent or a private key, so it has nothing to sign a challenge with"),
			off(SurfaceTUI, "the interface opens on a session that already exists; the ssh listener has already proved the key"),
			off(SurfaceSSH, "an ssh session is already signed in by its key, and tix login writes a token into a local configuration the server has no business touching"),
		},
	},
	{
		Name: "sso.options", Method: "SignInOptions", Contract: Contract{Public: true},
		CLI:  "tix login",
		HTTP: apiGet(wire.RouteSignInOptions),
		Web:  webGet(web.RouteLogin, tplLogin),
		Exempt: []Exemption{
			off(SurfaceTUI, "the interface opens on a session that already exists; tix login establishes it before the program starts"),
			off(SurfaceSSH, ssoOverSSH),
		},
	},
	{
		Name: "sso.begin", Method: "BeginSSOLogin", Contract: Contract{Public: true},
		CLI:  "tix login",
		HTTP: apiPost(wire.RouteSSOBegin),
		Web:  webGet(web.RouteSSOStart, ""),
		Exempt: []Exemption{
			off(SurfaceTUI, "the interface opens on a session that already exists; tix login establishes it before the program starts"),
			off(SurfaceSSH, ssoOverSSH),
		},
	},
	{
		Name: "sso.complete", Method: "CompleteSSOLogin", Contract: Contract{Public: true},
		CLI:  "tix login",
		HTTP: apiPost(wire.RouteSSOComplete),
		Web:  webGet(web.RouteSSOCallback, tplTOTP),
		Exempt: []Exemption{
			off(SurfaceTUI, "the interface opens on a session that already exists; tix login establishes it before the program starts"),
			off(SurfaceSSH, ssoOverSSH),
		},
	},
	{
		Name: "sso.exchange", Method: "ExchangeSSOCode", Contract: Contract{Public: true},
		HTTP: apiPost(wire.RouteSSOExchange),
		Exempt: []Exemption{
			off(SurfaceCLI, "tix login --sso completes its sign-in in one step through a loopback redirect; the exchange is a native app's half of a browser sign-in"),
			off(SurfaceWeb, "the browser's own provider sign-in sets its session at the callback; the exchange is for the app the browser hands a code to"),
			off(SurfaceTUI, "the interface opens on a session that already exists; tix login establishes it before the program starts"),
		},
	},
	{
		Name: "sso.saml.metadata", Method: "SAMLMetadata",
		Contract: Contract{Body: None{}, Resp: None{}, Status: http.StatusOK, Content: wire.ContentSAMLMetadata, Public: true},
		CLI:      "tix tenant sso metadata",
		HTTP:     apiGet(wire.RouteSAMLMetadata),
		Web:      webAsset(web.RouteSAMLMetadata),
		Exempt: []Exemption{
			off(SurfaceTUI, "metadata is an XML document an identity provider imports by its address; the single sign-on screen and tix tenant sso metadata hand it out"),
		},
	},
	{
		Name: "sso.provider.list", Method: "ListSSOProviders",
		Scope: core.ScopeSSOAdmin,
		CLI:   "tix tenant sso ls",
		HTTP:  apiGet(wire.RouteSSOProviders),
		Web:   webGet(web.RouteSSO, tplSSO),
		TUI:   "tenant",
	},
	{
		Name: "sso.provider.show", Method: "GetSSOProvider",
		Scope: core.ScopeSSOAdmin,
		CLI:   "tix tenant sso show",
		HTTP:  apiGet(wire.RouteSSOProvider),
		Exempt: []Exemption{
			off(SurfaceWeb, "the single sign-on screen already shows every field of every provider, and its edit dialog each setting"),
			off(SurfaceTUI, ssoInTUI),
		},
	},
	{
		Name: "sso.provider.create", Method: "CreateSSOProvider", Contract: Contract{Status: http.StatusCreated},
		Scope: core.ScopeSSOAdmin,
		CLI:   "tix tenant sso add",
		HTTP:  apiPost(wire.RouteSSOProviders),
		Web:   webPost(web.RouteSSO),
		Exempt: []Exemption{
			off(SurfaceTUI, ssoInTUI),
		},
	},
	{
		Name: "sso.provider.update", Method: "UpdateSSOProvider",
		Scope: core.ScopeSSOAdmin,
		CLI:   "tix tenant sso edit",
		HTTP:  apiPatch(wire.RouteSSOProvider),
		Web:   webPost(web.RouteSSOUpdate),
		Exempt: []Exemption{
			off(SurfaceTUI, ssoInTUI),
		},
	},
	{
		Name: "sso.provider.delete", Method: "DeleteSSOProvider",
		Scope: core.ScopeSSOAdmin,
		CLI:   "tix tenant sso rm",
		HTTP:  apiDelete(wire.RouteSSOProvider),
		Web:   webPost(web.RouteSSODelete),
		Exempt: []Exemption{
			off(SurfaceTUI, ssoInTUI),
		},
	},
	{
		Name: "sso.instance.list", Method: "ListInstanceSSOProviders",
		Scope: core.ScopeGlobalAdmin,
		CLI:   "tix global-admin sso ls",
		HTTP:  apiGet(wire.RouteInstanceSSOProviders),
		Exempt: []Exemption{
			gap(SurfaceWeb, instanceSSOWebGap),
			off(SurfaceTUI, instanceSSOInTUI),
		},
	},
	{
		Name: "sso.instance.show", Method: "GetInstanceSSOProvider",
		Scope: core.ScopeGlobalAdmin,
		CLI:   "tix global-admin sso show",
		HTTP:  apiGet(wire.RouteInstanceSSOProvider),
		Exempt: []Exemption{
			gap(SurfaceWeb, instanceSSOWebGap),
			off(SurfaceTUI, instanceSSOInTUI),
		},
	},
	{
		Name: "sso.instance.create", Method: "CreateInstanceSSOProvider", Contract: Contract{Status: http.StatusCreated},
		Scope: core.ScopeGlobalAdmin,
		CLI:   "tix global-admin sso add",
		HTTP:  apiPost(wire.RouteInstanceSSOProviders),
		Exempt: []Exemption{
			gap(SurfaceWeb, instanceSSOWebGap),
			off(SurfaceTUI, instanceSSOInTUI),
		},
	},
	{
		Name: "sso.instance.update", Method: "UpdateInstanceSSOProvider",
		Scope: core.ScopeGlobalAdmin,
		CLI:   "tix global-admin sso edit",
		HTTP:  apiPatch(wire.RouteInstanceSSOProvider),
		Exempt: []Exemption{
			gap(SurfaceWeb, instanceSSOWebGap),
			off(SurfaceTUI, instanceSSOInTUI),
		},
	},
	{
		Name: "sso.instance.delete", Method: "DeleteInstanceSSOProvider",
		Scope: core.ScopeGlobalAdmin,
		CLI:   "tix global-admin sso rm",
		HTTP:  apiDelete(wire.RouteInstanceSSOProvider),
		Exempt: []Exemption{
			gap(SurfaceWeb, instanceSSOWebGap),
			off(SurfaceTUI, instanceSSOInTUI),
		},
	},
	{
		Name: "sso.optin.list", Method: "ListSSOOptIns",
		Scope: core.ScopeSSOAdmin,
		CLI:   "tix tenant sso instance ls",
		HTTP:  apiGet(wire.RouteSSOOptIns),
		Exempt: []Exemption{
			gap(SurfaceWeb, instanceSSOWebGap),
			off(SurfaceTUI, instanceSSOInTUI),
		},
	},
	{
		Name: "sso.optin.set", Method: "SetSSOOptIn",
		Scope: core.ScopeSSOAdmin,
		CLI:   "tix tenant sso instance opt-in",
		HTTP:  apiPut(wire.RouteSSOOptIn),
		Exempt: []Exemption{
			gap(SurfaceWeb, instanceSSOWebGap),
			off(SurfaceTUI, instanceSSOInTUI),
		},
	},
	{
		Name: "sso.optin.delete", Method: "DeleteSSOOptIn",
		Scope: core.ScopeSSOAdmin,
		CLI:   "tix tenant sso instance opt-out",
		HTTP:  apiDelete(wire.RouteSSOOptIn),
		Exempt: []Exemption{
			gap(SurfaceWeb, instanceSSOWebGap),
			off(SurfaceTUI, instanceSSOInTUI),
		},
	},
	{
		Name: "sso.provider.refresh", Method: "RefreshSAMLMetadata",
		Scope: core.ScopeSSOAdmin,
		CLI:   "tix tenant sso refresh",
		HTTP:  apiPost(wire.RouteSSOProviderRefresh),
		Web:   webPost(web.RouteSSORefresh),
		Exempt: []Exemption{
			off(SurfaceTUI, ssoInTUI),
		},
	},
	{
		Name: "session.logout", Method: "Logout",
		CLI:  "tix logout",
		HTTP: apiPost(wire.RouteLogout),
		Web:  webPost(web.RouteLogout),
		Exempt: []Exemption{
			off(SurfaceTUI, "ending the session would revoke the credential the running interface is using; tix logout is the way out"),
			off(SurfaceSSH, "an ssh session holds no token to revoke; tix logout clears a local configuration, and the way out is ending the connection"),
		},
	},
	{
		Name: "session.switch", Method: "SwitchTenant",
		HTTP: apiPost(wire.RouteSwitch),
		Web:  webPost(web.RouteSwitch),
		Exempt: []Exemption{
			off(SurfaceCLI, "a command line context holds a token, and tokens stay in the tenant they were minted for; a second tenant is a second context from tix login"),
			off(SurfaceTUI, "the interface runs on a context's token, which cannot switch; its tenant view moves between contexts instead"),
		},
	},
	{
		Name: "totp.status", Method: "TOTPStatus",
		CLI:  "tix user totp status",
		HTTP: apiGet(wire.RouteTOTP),
		Web:  webGet(web.RouteSettings, tplSettings),
		TUI:  "account",
	},
	{
		Name: "totp.enrol", Method: "BeginTOTPEnrolment", Contract: Contract{Status: http.StatusCreated},
		CLI:  "tix user totp enrol",
		HTTP: apiPost(wire.RouteTOTP),
		Web:  webPost(web.RouteTOTPSetup),
		TUI:  "account",
	},
	{
		Name: "totp.confirm", Method: "ConfirmTOTPEnrolment", Contract: Contract{Body: httpapi.TOTPCodeRequest{}},
		CLI:  "tix user totp enrol",
		HTTP: apiPost(wire.RouteTOTPConfirm),
		Web:  webPost(web.RouteTOTPConfirm),
		TUI:  "account",
	},
	{
		Name: "totp.verify", Method: "VerifySecondFactor", Contract: Contract{Body: httpapi.TOTPCodeRequest{}},
		HTTP: apiPost(wire.RouteTOTPVerify),
		Exempt: []Exemption{
			off(SurfaceCLI, "the command line proves a factor inside tix login, which carries the ticket the password step returned; a command that verified a code outside a sign-in would protect nothing"),
			off(SurfaceWeb, "the browser proves a factor on the second sign-in page, which posts the same ticket"),
			off(SurfaceTUI, "the ssh listener asks for the code before the interface starts, which is the point of it; a view inside the board would be drawn after the tenant's data"),
		},
	},
	{
		Name: "totp.remove", Method: "RemoveTOTP",
		Contract: Contract{Body: httpapi.TOTPRemoveRequest{}, OptionalBody: true},
		CLI:      "tix user totp rm",
		HTTP:     apiDelete(wire.RouteTOTP),
		Web:      webPost(web.RouteTOTPRemove),
		TUI:      "account",
	},
	{
		Name: "totp.codes", Method: "RegenerateRecoveryCodes",
		CLI:  "tix user totp codes",
		HTTP: apiPost(wire.RouteTOTPCodes),
		Web:  webPost(web.RouteTOTPCodes),
		TUI:  "account",
	},
	{
		Name: "totp.clear", Method: "ClearUserTOTP",
		Scope: core.ScopeTOTPAdmin,
		CLI:   "tix user totp clear",
		HTTP:  apiDelete(wire.RouteUserTOTP),
		Web:   webPost(web.RouteUserTOTPClear),
		TUI:   "people",
	},

	{
		Name: "calendar.show", Method: "GetCalendarFeed",
		Scope: core.ScopeTaskRead,
		CLI:   "tix calendar show",
		HTTP:  apiGet(wire.RouteCalendar),
		Web:   webGet(web.RouteSettings, tplSettings),
		Exempt: []Exemption{
			off(SurfaceTUI, "a feed address is pasted into a calendar app; the terminal has nothing to subscribe with, and the cli and the settings screen manage it"),
		},
	},
	{
		Name: "calendar.create", Method: "CreateCalendarFeed", Contract: Contract{OptionalBody: true, Status: http.StatusCreated},
		Scope: core.ScopeTaskRead,
		CLI:   "tix calendar create",
		HTTP:  apiPost(wire.RouteCalendar),
		Web:   webPost(web.RouteCalendarCreate),
		Exempt: []Exemption{
			off(SurfaceTUI, "a feed address is pasted into a calendar app; the terminal has nothing to subscribe with, and the cli and the settings screen manage it"),
		},
	},
	{
		Name: "calendar.rotate", Method: "RotateCalendarFeed",
		Scope: core.ScopeTaskRead,
		CLI:   "tix calendar rotate",
		HTTP:  apiPost(wire.RouteCalendarRotate),
		Web:   webPost(web.RouteCalendarRotate),
		Exempt: []Exemption{
			off(SurfaceTUI, "a feed address is pasted into a calendar app; the terminal has nothing to subscribe with, and the cli and the settings screen manage it"),
		},
	},
	{
		Name: "calendar.filter", Method: "SetCalendarFeedFilter",
		Scope: core.ScopeTaskRead,
		CLI:   "tix calendar filter",
		HTTP:  apiPatch(wire.RouteCalendar),
		Web:   webPost(web.RouteCalendarFilter),
		Exempt: []Exemption{
			off(SurfaceTUI, "a feed address is pasted into a calendar app; the terminal has nothing to subscribe with, and the cli and the settings screen manage it"),
		},
	},
	{
		Name: "calendar.revoke", Method: "RevokeCalendarFeed",
		Scope: core.ScopeTaskRead,
		CLI:   "tix calendar revoke",
		HTTP:  apiDelete(wire.RouteCalendar),
		Web:   webPost(web.RouteCalendarRevoke),
		Exempt: []Exemption{
			off(SurfaceTUI, "a feed address is pasted into a calendar app; the terminal has nothing to subscribe with, and the cli and the settings screen manage it"),
		},
	},
	{
		Name: "calendar.read", Method: "ReadCalendarFeed", Contract: Contract{Resp: None{}, Status: http.StatusOK, Content: contentCalendar, Also: map[int]any{http.StatusNotModified: None{}}, Public: true},
		HTTP: apiGet(wire.RouteCalendarFeed),
		Exempt: []Exemption{
			off(SurfaceCLI, "a feed is read by a calendar app at its address, with no credential; the cli prints that address"),
			off(SurfaceWeb, "a feed is iCalendar for a calendar app, not a screen; the settings screen hands out its address"),
			off(SurfaceTUI, "a feed is iCalendar for a calendar app, not a view"),
		},
	},

	{
		Name: "dav.info", Method: "GetDAVInfo",
		Scope: core.ScopeTaskRead,
		CLI:   "tix dav show",
		HTTP:  apiGet(wire.RouteDAV),
		Web:   webGet(web.RouteSettings, tplSettings),
		Exempt: []Exemption{
			off(SurfaceTUI, davInTUI),
		},
	},
	{
		Name: "dav.password.list", Method: "ListDAVPasswords",
		Scope: core.ScopeTaskRead,
		CLI:   "tix dav password list",
		HTTP:  apiGet(wire.RouteDAVPasswords),
		Web:   webGet(web.RouteSettings, tplSettings),
		Exempt: []Exemption{
			off(SurfaceTUI, davInTUI),
		},
	},
	{
		Name: "dav.password.create", Method: "CreateDAVPassword", Contract: Contract{Status: http.StatusCreated},
		Scope: core.ScopeTaskRead,
		CLI:   "tix dav password create",
		HTTP:  apiPost(wire.RouteDAVPasswords),
		Web:   webPost(web.RouteDAVPasswordCreate),
		Exempt: []Exemption{
			off(SurfaceTUI, davInTUI),
		},
	},
	{
		Name: "dav.password.revoke", Method: "RevokeDAVPassword",
		Scope: core.ScopeTaskRead,
		CLI:   "tix dav password revoke",
		HTTP:  apiDelete(wire.RouteDAVPassword),
		Web:   webPost(web.RouteDAVPasswordRevoke),
		Exempt: []Exemption{
			off(SurfaceTUI, davInTUI),
		},
	},

	{
		Name: "token.create", Method: "CreateToken", Contract: Contract{Status: http.StatusCreated},
		CLI:  "tix token create",
		HTTP: apiPost(wire.RouteTokens),
		Web:  webPost(web.RouteTokens),
		TUI:  "account",
	},
	{
		Name: "token.list", Method: "ListTokens", Contract: Contract{Query: httpapi.ActorQuery{}},
		CLI:  "tix token ls",
		HTTP: apiGet(wire.RouteTokens),
		Web:  webGet(web.RouteTokens, tplTokens),
		Limits: []Limitation{{SurfaceTUI, "the account view lists the signed-in actor's own tokens, " +
			"where the cli and the api take another actor's identifier"}},
		TUI: "account",
	},
	{
		Name: "token.revoke", Method: "RevokeToken",
		CLI:  "tix token rm",
		HTTP: apiDelete(wire.RouteToken),
		Web:  webPost(web.RouteTokenRevoke),
		TUI:  "account",
	},
	{
		Name: "token.rotate", Method: "RotateToken", Contract: Contract{Status: http.StatusCreated, OptionalBody: true},
		CLI:  "tix token rotate",
		HTTP: apiPost(wire.RouteTokenRotate),
		Web:  webPost(web.RouteTokenRotate),
		TUI:  "account",
	},
	{
		Name: "pairing.create", Method: "CreatePairing", Contract: Contract{Status: http.StatusCreated, OptionalBody: true},
		CLI:  "tix pair",
		HTTP: apiPost(wire.RoutePairings),
		Web:  webPost(web.RoutePair),
		Limits: []Limitation{{SurfaceTUI, "the account view pairs the signed-in person's own sign-in; " +
			"a token pairing for a service account takes scopes, which the cli, the api and the browser's " +
			"actor screen choose"}},
		TUI: "account",
	},
	{
		Name: "pairing.redeem", Method: "RedeemPairing", Contract: Contract{Public: true},
		HTTP: apiPost(wire.RoutePairRedeem),
		Exempt: []Exemption{
			off(SurfaceCLI, "the mobile app redeems the code it scanned; a terminal signs in with tix login"),
			off(SurfaceWeb, "the mobile app redeems the code it scanned; a browser signs in on its own sign-in screen"),
			off(SurfaceTUI, "the interface opens on a session that already exists; the code is for the mobile app"),
		},
	},

	{
		Name: "sshkey.enrol", Method: "EnrolSSHKey", Contract: Contract{Status: http.StatusCreated},
		Scope: core.ScopeTokenAdmin,
		CLI:   "tix user key add",
		HTTP:  apiPost(wire.RouteSSHKeys),
		Web:   webPost(web.RouteSSHKeys),
		TUI:   "account",
	},
	{
		Name: "sshkey.list", Method: "ListSSHKeys", Contract: Contract{Query: httpapi.ActorQuery{}},
		Scope: core.ScopeTokenAdmin,
		CLI:   "tix user key ls",
		HTTP:  apiGet(wire.RouteSSHKeys),
		Web:   webGet(web.RouteSSHKeys, tplSSHKeys),
		Limits: []Limitation{{SurfaceTUI, "the account view lists the signed-in actor's own keys, " +
			"where the cli and the api take another actor's identifier"}},
		TUI: "account",
	},
	{
		Name: "sshkey.revoke", Method: "RevokeSSHKey",
		Scope: core.ScopeTokenAdmin,
		CLI:   "tix user key rm",
		HTTP:  apiDelete(wire.RouteSSHKey),
		Web:   webPost(web.RouteSSHKeyRevoke),
		TUI:   "account",
	},

	{
		Name: "webhook.put", Method: "PutWebhook",
		Scope: core.ScopeWebhookAdmin,
		CLI:   "tix webhook put",
		HTTP:  apiPut(wire.RouteWebhooks),
		Web:   webPost(web.RouteWebhooks),
		TUI:   "integrations",
	},
	{
		Name: "webhook.list", Method: "ListWebhooks",
		Scope: core.ScopeWebhookAdmin,
		CLI:   "tix webhook ls",
		HTTP:  apiGet(wire.RouteWebhooks),
		Web:   webGet(web.RouteWebhooks, tplWebhooks),
		TUI:   "integrations",
	},
	{
		Name: "webhook.delete", Method: "DeleteWebhook",
		Scope: core.ScopeWebhookAdmin,
		CLI:   "tix webhook rm",
		HTTP:  apiDelete(wire.RouteWebhook),
		Web:   webPost(web.RouteWebhookDelete),
		TUI:   "integrations",
	},
	{
		Name: "webhook.deliveries", Method: "ListDeliveries", Contract: Contract{Query: httpapi.DeliveryListQuery{}},
		Scope: core.ScopeWebhookAdmin,
		CLI:   "tix webhook deliveries",
		HTTP:  apiGet(wire.RouteDeliveries),
		Web:   webGet(web.RouteWebhooks, tplWebhooks),
		TUI:   "integrations",
	},
	{
		Name: "webhook.redeliver", Method: "RedeliverWebhook",
		Scope: core.ScopeWebhookAdmin,
		CLI:   "tix webhook redeliver",
		HTTP:  apiPost(wire.RouteDeliveryRedeliver),
		Web:   webPost(web.RouteRedeliver),
		TUI:   "integrations",
	},
	{
		Name: "webhook.ping", Method: "PingWebhook",
		Scope: core.ScopeWebhookAdmin,
		CLI:   "tix webhook ping",
		HTTP:  apiPost(wire.RouteWebhookPing),
		Web:   webPost(web.RouteWebhookPing),
		TUI:   "integrations",
	},

	{
		Name: "snapshot.export", Method: "ExportTo", Contract: Contract{OptionalBody: true, Resp: None{}, Status: http.StatusOK, Content: wire.ContentNDJSON},
		Scope:  core.ScopeExport,
		CLI:    "tix export",
		HTTP:   apiPost(wire.RouteExport),
		Web:    webPost(web.RouteExport),
		TUI:    "transfer",
		Limits: transferLimits,
	},
	{
		Name: "snapshot.import", Method: "ImportFrom", Contract: Contract{Body: None{}, BodyContent: wire.ContentNDJSON, Query: httpapi.ImportQuery{}},
		Scope:  core.ScopeImport,
		CLI:    "tix import",
		HTTP:   apiPost(wire.RouteImport),
		Web:    webPost(web.RouteImport),
		TUI:    "transfer",
		Limits: transferLimits,
	},
	{
		Name: "task.export", Method: "ExportTasks",
		Contract: Contract{OptionalBody: true, Resp: None{}, Status: http.StatusOK, Content: wire.ContentCSV,
			Alt: []string{wire.ContentJSON, wire.ContentNDJSON, wire.ContentMarkdown}},
		Scope:  core.ScopeExport,
		CLI:    "tix export tasks",
		HTTP:   apiPost(wire.RouteProjectTaskExport),
		Web:    webPost(web.RouteProjectTaskExport),
		TUI:    "transfer",
		Limits: transferLimits,
	},
	{
		Name: "task.import", Method: "ImportTasks", Contract: Contract{Body: core.TaskImportInput{}, BodyForm: true},
		Scope:  core.ScopeImport,
		CLI:    "tix import tasks",
		HTTP:   apiPost(wire.RouteProjectTaskImport),
		Web:    webPost(web.RouteProjectImport),
		TUI:    "transfer",
		Limits: transferLimits,
	},
	{
		Name: "bundle.export", Method: "ExportBundle", Contract: Contract{OptionalBody: true, Resp: None{}, Status: http.StatusOK, Content: wire.ContentBundle},
		Scope:  core.ScopeWorkflowRead,
		CLI:    "tix bundle export",
		HTTP:   apiPost(wire.RouteBundleExport),
		Web:    webPost(web.RouteBundleExport),
		TUI:    "transfer",
		Limits: transferLimits,
	},
	{
		// The scope this needs is decided by the component kinds the bundle
		// carries, so no single one describes it. authority_test.go names it
		// rather than letting an empty scope read as "needs nothing".
		Name: "bundle.import", Method: "ImportBundle", Contract: Contract{Body: None{}, BodyContent: wire.ContentBundle, Query: httpapi.BundleImportQuery{}},
		CLI:    "tix bundle import",
		HTTP:   apiPost(wire.RouteBundleImport),
		Web:    webPost(web.RouteBundleImport),
		TUI:    "transfer",
		Limits: transferLimits,
	},

	{
		Name: "sync.source.put", Method: "PutSyncSource",
		Scope: core.ScopeSyncAdmin,
		CLI:   "tix sync source add",
		HTTP:  apiPut(wire.RouteSyncSources),
		Web:   webPost(web.RouteSyncSources),
		TUI:   "integrations",
	},
	{
		Name: "sync.source.list", Method: "ListSyncSources",
		Scope: core.ScopeSyncAdmin,
		CLI:   "tix sync source ls",
		HTTP:  apiGet(wire.RouteSyncSources),
		Web:   webGet(web.RouteSync, tplSync),
		TUI:   "integrations",
	},
	{
		Name: "sync.source.delete", Method: "DeleteSyncSource",
		Scope: core.ScopeSyncAdmin,
		CLI:   "tix sync source rm",
		HTTP:  apiDelete(wire.RouteSyncSource),
		Web:   webPost(web.RouteSyncDelete),
		TUI:   "integrations",
	},
	{
		Name: "sync.run", Method: "RunSync",
		Scope: core.ScopeSyncAdmin,
		CLI:   "tix sync run",
		HTTP:  apiPost(wire.RouteSyncRun),
		Web:   webPost(web.RouteSyncRun),
		TUI:   "integrations",
	},

	{
		Name: "status.read", Method: "Status",
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix status",
		HTTP:  apiGet(wire.RouteStatus),
		Web:   webGet(web.RouteStatus, tplStatus),
		TUI:   "server",
	},
	{
		Name: "connection.list", Method: "ListConnections",
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix connection ls",
		HTTP:  apiGet(wire.RouteConnections),
		Web:   webGet(web.RouteConnections, tplConns),
		TUI:   "server",
	},
	{
		Name: "connection.end", Method: "EndConnection",
		Scope: core.ScopeTenantAdmin,
		CLI:   "tix connection kill",
		HTTP:  apiDelete(wire.RouteConnection),
		Web:   webPost(web.RouteConnectionEnd),
		TUI:   "server",
	},

	{
		Name: "scim.get", Method: "GetSCIM",
		Scope:  core.ScopeTenantAdmin,
		CLI:    "tix tenant scim show",
		HTTP:   apiGet(wire.RouteSCIM),
		Web:    webGet(web.RouteSCIM, tplSCIM),
		Exempt: scimTUI,
	},
	{
		Name: "scim.enable", Method: "EnableSCIM",
		Scope:  core.ScopeTenantAdmin,
		CLI:    "tix tenant scim enable",
		HTTP:   apiPost(wire.RouteSCIMEnable),
		Web:    webPost(web.RouteSCIMEnable),
		Exempt: scimTUI,
	},
	{
		Name: "scim.disable", Method: "DisableSCIM",
		Scope:  core.ScopeTenantAdmin,
		CLI:    "tix tenant scim disable",
		HTTP:   apiPost(wire.RouteSCIMDisable),
		Web:    webPost(web.RouteSCIMDisable),
		Exempt: scimTUI,
	},
	{
		Name: "scim.token", Method: "RotateSCIMToken",
		Scope:  core.ScopeTenantAdmin,
		CLI:    "tix tenant scim token",
		HTTP:   apiPost(wire.RouteSCIMToken),
		Web:    webPost(web.RouteSCIMToken),
		Exempt: scimTUI,
	},
	{
		Name: "scim.group.map", Method: "MapSCIMGroup",
		Scope:  core.ScopeTenantAdmin,
		CLI:    "tix tenant scim map-group",
		HTTP:   apiPut(wire.RouteSCIMGroups),
		Web:    webPost(web.RouteSCIMGroups),
		Exempt: scimTUI,
	},
	{
		Name: "scim.group.unmap", Method: "UnmapSCIMGroup",
		Scope:  core.ScopeTenantAdmin,
		CLI:    "tix tenant scim unmap-group",
		HTTP:   apiDelete(wire.RouteSCIMGroup),
		Web:    webPost(web.RouteSCIMUnmap),
		Exempt: scimTUI,
	},
}

// scimTUI records why SCIM administration has no terminal binding.
var scimTUI = []Exemption{
	off(SurfaceTUI, "SCIM provisioning is tenant administration set up once with an identity provider, from the SCIM screen, the command line or the API; the terminal shows the people it provisions"),
}
