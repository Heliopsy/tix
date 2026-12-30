// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import "net/http"

// Binding records one browser route, the service operation it exposes and the
// template it renders. It is the web half of the operation registry. Asset
// marks a GET answering with a file rather than a screen, which renders no
// template.
type Binding struct {
	Method   string
	Pattern  string
	Services []string
	Template string
	Asset    bool
}

// Exemption records an operation deliberately absent from the browser
// interface together with the reason it is absent.
type Exemption struct {
	Service string
	Reason  string
}

// route is a binding plus the function serving it.
type route struct {
	Binding
	Public bool
	// CrossSite marks a POST another site makes by design, the SAML
	// assertion consumer service, which cannot carry the CSRF token; the
	// flow cookie, the RelayState and the signed response are its proof.
	CrossSite bool
	fn        func(http.ResponseWriter, *http.Request) error
}

// Bindings returns every route the browser interface serves.
func Bindings() []Binding {
	rts := (&handler{}).routes()
	out := make([]Binding, 0, len(rts))
	for _, rt := range rts {
		out = append(out, rt.Binding)
	}
	return out
}

// Exemptions returns the operations the browser interface does not expose,
// each with the justification for its absence.
func Exemptions() []Exemption {
	return []Exemption{
		{"ListInstanceSSOProviders", "the instance provider screens land in the follow-up change; tix global-admin sso, tix tenant sso instance and the API serve it now"},
		{"GetInstanceSSOProvider", "the instance provider screens land in the follow-up change; tix global-admin sso, tix tenant sso instance and the API serve it now"},
		{"CreateInstanceSSOProvider", "the instance provider screens land in the follow-up change; tix global-admin sso, tix tenant sso instance and the API serve it now"},
		{"UpdateInstanceSSOProvider", "the instance provider screens land in the follow-up change; tix global-admin sso, tix tenant sso instance and the API serve it now"},
		{"DeleteInstanceSSOProvider", "the instance provider screens land in the follow-up change; tix global-admin sso, tix tenant sso instance and the API serve it now"},
		{"ListSSOOptIns", "the instance provider screens land in the follow-up change; tix global-admin sso, tix tenant sso instance and the API serve it now"},
		{"SetSSOOptIn", "the instance provider screens land in the follow-up change; tix global-admin sso, tix tenant sso instance and the API serve it now"},
		{"DeleteSSOOptIn", "the instance provider screens land in the follow-up change; tix global-admin sso, tix tenant sso instance and the API serve it now"},
		{"ResolveDomain", "hostname resolution runs in the request path before any screen is chosen and is not an operator action"},
		{"GetUser", "the user administration list already shows every field a single user screen would show"},
		{"ExchangeSSOCode", "the browser's own provider sign-in sets its session at the callback; the exchange is for the app the browser hands a code to"},
		{"RedeemPairing", "the mobile app redeems the code it scanned; a browser signs in on its own sign-in screen"},
		{"GetSSOProvider", "the single sign-on screen already shows every field of every provider, and its edit dialog each setting"},
		{"ClaimTask", "claiming is the agent work queue; the lease token it returns belongs to the worker and is never displayed in a browser"},
		{"ClaimNext", "claiming is the agent work queue; a browser operator picks a task by name instead"},
		{"RenewLease", "a lease is renewed by the worker holding its token, which a browser session does not hold"},
		{"ReleaseLease", "a lease is released by the worker holding its token, which a browser session does not hold"},
		{"SweepLeases", "lease sweeping is a background maintenance loop, not an operator action"},
		{"WakeSnoozed", "waking snoozed tasks is a background loop beside the lease sweep, not an operator action"},
		{"Subscribe", "the browser consumes the event stream over the WebSocket route rather than calling the method directly"},
		{"PollEvents", "the browser follows events over the WebSocket; the poll is a fallback for clients whose network breaks WebSockets"},
		{"Close", "closing the service is process lifecycle, not an operation"},
		{"ReadCalendarFeed", "a feed is iCalendar a calendar app reads at its address with no session; the settings screen hands that address out"},
		{"SSHLoginChallenge", "a browser cannot reach ssh-agent or a private key, so it has nothing to sign a challenge with"},
		{"SSHLogin", "a browser cannot reach ssh-agent or a private key, so it has nothing to sign a challenge with"},
		{"VerifySecondFactor", "the browser proves a factor on the second sign-in page, which posts the ticket the password step returned; a screen that verified a code outside a sign-in would protect nothing"},
	}
}

// routes returns every route with the function that serves it.
func (h *handler) routes() []route {
	var out []route
	out = append(out, h.sessionRoutes()...)
	out = append(out, h.ssoRoutes()...)
	out = append(out, h.switchRoutes()...)
	out = append(out, h.totpRoutes()...)
	out = append(out, h.calendarRoutes()...)
	out = append(out, h.sessionRevokeRoutes()...)
	out = append(out, h.davRoutes()...)
	out = append(out, h.activityRoutes()...)
	out = append(out, h.liveEventsRoutes()...)
	out = append(out, h.statsRoutes()...)
	out = append(out, h.statusRoutes()...)
	out = append(out, h.projectRoutes()...)
	out = append(out, h.viewRoutes()...)
	out = append(out, h.filterRoutes()...)
	out = append(out, h.myWorkRoutes()...)
	out = append(out, h.inboxRoutes()...)
	out = append(out, h.devicePrefRoutes()...)
	out = append(out, h.channelRoutes()...)
	out = append(out, h.workflowRoutes()...)
	out = append(out, h.templateRoutes()...)
	out = append(out, h.taskRoutes()...)
	out = append(out, h.actorRoutes()...)
	out = append(out, h.accessRoutes()...)
	out = append(out, h.adminRoutes()...)
	out = append(out, h.globalRoutes()...)
	out = append(out, h.housekeepingRoutes()...)
	out = append(out, h.connectionRoutes()...)
	out = append(out, h.webhookRoutes()...)
	out = append(out, h.transferRoutes()...)
	out = append(out, h.taskIORoutes()...)
	out = append(out, h.importRoutes()...)
	out = append(out, h.syncRoutes()...)
	out = append(out, h.scimRoutes()...)
	out = append(out, h.featureRoutes()...)
	out = append(out, h.bundleRoutes()...)
	out = append(out, h.paletteRoutes()...)
	out = append(out, h.connectRoutes()...)
	out = append(out, h.pairingRoutes()...)
	out = append(out, h.pwaRoutes()...)
	return out
}

// get builds a route rendering a screen, naming every operation it exposes.
func get(pattern, tmpl string, fn func(http.ResponseWriter, *http.Request) error, services ...string) route {
	return route{Binding: Binding{Method: http.MethodGet, Pattern: pattern,
		Services: services, Template: tmpl}, fn: fn}
}

// getFile builds a route answering with a file a screen embeds.
func getFile(pattern string, fn func(http.ResponseWriter, *http.Request) error, services ...string) route {
	return route{Binding: Binding{Method: http.MethodGet, Pattern: pattern,
		Services: services, Asset: true}, fn: fn}
}

// post builds a route performing a mutation.
func post(pattern string, fn func(http.ResponseWriter, *http.Request) error, services ...string) route {
	return route{Binding: Binding{Method: http.MethodPost, Pattern: pattern,
		Services: services}, fn: fn}
}

// public marks a route reachable without an authenticated actor.
func public(rt route) route {
	rt.Public = true
	return rt
}

// Route patterns the browser interface serves.
const (
	RouteRoot         = "/"
	RouteLogin        = "/login"
	RouteSignUp       = "/signup"
	RouteLogout       = "/logout"
	RouteSettings     = "/settings"
	RouteAccount      = "/account"
	RouteRelease      = "/release"
	RouteAdvanced     = "/advanced"
	RouteTheme        = "/theme"
	RouteKeyScheme    = "/keyscheme"
	RouteColumns      = "/columns"
	RouteVisibility   = "/visibility"
	RouteTaskView     = "/taskview"
	RouteListGroup    = "/listgroup"
	RouteTint         = "/tint"
	RouteProjectLabel = "/projectlabel"
	RouteDragMove     = "/dragmove"
	RouteOpenAfterAdd = "/openafteradd"
	RouteHover        = "/hover"
	RouteTaskOpen     = "/taskopen"
	RouteTitleClick   = "/titleclick"
	RouteLanguage     = "/language"
	RouteStats        = "/stats"
	RouteActivity     = "/activity"
	RouteActivityFeed = "/activity/feed"

	RouteProjects    = "/projects"
	RouteProject     = "/projects/{key}"
	RouteProjectEdit = "/projects/{key}/update"
	// RouteProjectSettings is a project's settings screen: its name and
	// look, claims, housekeeping and danger zone, off the board.
	RouteProjectSettings = "/projects/{key}/settings"
	RouteProjectArch     = "/projects/{key}/archive"
	RouteProjectDel      = "/projects/{key}/delete"
	RouteProjectIcon     = "/projects/{key}/icon"
	// RouteTenantIcon is a tenant's uploaded icon image, which any member of
	// it reads, so the switcher draws every tenant it lists.
	RouteTenantIcon = "/tenants/{key}/icon"
	// RouteProjectStar and RouteProjectUnstar set and clear the reader's own
	// star on a project.
	RouteProjectStar   = "/projects/{key}/star"
	RouteProjectUnstar = "/projects/{key}/star/remove"
	// RouteProjectGrant sets one subject's role in a project,
	// RouteProjectUngrant removes it, and RouteProjectRestrict restricts or
	// opens the project, each from its settings screen's People and access.
	RouteProjectGrant    = "/projects/{key}/grants"
	RouteProjectUngrant  = "/projects/{key}/grants/remove"
	RouteProjectRestrict = "/projects/{key}/restriction"
	// RouteProjectHousekeeping saves a project's cleanup overrides and
	// RouteProjectHousekeepingRun applies the rules to that project once.
	RouteProjectHousekeeping    = "/projects/{key}/housekeeping"
	RouteProjectHousekeepingRun = "/projects/{key}/housekeeping/run"
	// RouteProjectLease saves how long claims on a project's tasks hold.
	RouteProjectLease = "/projects/{key}/lease"
	// RouteProjectLevel saves the access level a project gives new tasks.
	RouteProjectLevel    = "/projects/{key}/level"
	RouteBoardMove       = "/projects/{key}/move"
	RouteBoardLive       = "/projects/{key}/live"
	RouteFields          = "/projects/{key}/fields"
	RouteFieldDelete     = "/projects/{key}/fields/delete"
	RouteWorkflows       = "/workflows"
	RouteWorkflow        = "/workflows/{key}"
	RouteWorkflowDel     = "/workflows/{key}/delete"
	RouteTasks           = "/tasks"
	RouteTasksLive       = "/tasks/live"
	RouteTasksBulk       = "/tasks/bulk"
	RouteTasksCSV        = "/tasks/export.csv"
	RouteTask            = "/tasks/{ref}"
	RouteTaskLive        = "/tasks/{ref}/live"
	RouteTaskHistory     = "/tasks/{ref}/history"
	RouteTaskMove        = "/tasks/{ref}/transition"
	RouteTaskComplete    = "/tasks/{ref}/complete"
	RouteTaskPriority    = "/tasks/{ref}/priority"
	RouteTaskAssign      = "/tasks/{ref}/assign"
	RouteTaskDue         = "/tasks/{ref}/due"
	RouteTaskDelete      = "/tasks/{ref}/delete"
	RouteTaskRestore     = "/tasks/{ref}/restore"
	RouteTaskPurge       = "/tasks/{ref}/purge"
	RouteTaskReclaim     = "/tasks/{ref}/reclaim"
	RouteTaskDeps        = "/tasks/{ref}/deps"
	RouteTaskDepDel      = "/tasks/{ref}/deps/remove"
	RouteTaskDepGraph    = "/tasks/{ref}/deps/graph"
	RouteTaskTags        = "/tasks/{ref}/tags"
	RouteTaskTagDel      = "/tasks/{ref}/tags/remove"
	RouteTaskStar        = "/tasks/{ref}/star"
	RouteTaskChecklist   = "/tasks/{ref}/checklist"
	RouteMarkdownPreview = "/markdown/preview"
	RouteTaskCopy        = "/tasks/{ref}/copy"
	RouteTaskRehome      = "/tasks/{ref}/move"
	RouteTaskUnstar      = "/tasks/{ref}/star/remove"
	RouteTaskSnooze      = "/tasks/{ref}/snooze"
	RouteTaskUnsnooze    = "/tasks/{ref}/snooze/remove"
	RouteTaskLevel       = "/tasks/{ref}/level"
	RouteTaskComments    = "/tasks/{ref}/comments"
	RouteCommentEdit     = "/tasks/{ref}/comments/edit"
	RouteCommentDel      = "/tasks/{ref}/comments/delete"
	RouteCommentReact    = "/tasks/{ref}/comments/react"
	RouteCommentUnreact  = "/tasks/{ref}/comments/unreact"
	RouteTaskArts        = "/tasks/{ref}/artifacts"
	RouteTaskArtFile     = "/tasks/{ref}/artifacts/{id}/file"
	RouteTemplates       = "/templates"
	RouteTemplateNew     = "/templates/new"
	RouteTemplate        = "/templates/{id}"
	RouteTemplateEdit    = "/templates/{id}/update"
	RouteTemplateDel     = "/templates/{id}/delete"
	RouteTaskTemplate    = "/tasks/{ref}/template"

	RouteViewGroup = "/view/group"
	RouteViewOrder = "/view/order"
	RouteViewReset = "/view/reset"

	RouteInbox        = "/inbox"
	RouteInboxBadge   = "/inbox/badge"
	RouteInboxRead    = "/inbox/read"
	RouteInboxUnread  = "/inbox/unread"
	RouteInboxReadAll = "/inbox/read-all"
	RouteInboxMutes   = "/settings/inbox"

	RouteChannels         = "/settings/notifications"
	RouteChannel          = "/settings/notifications/{id}"
	RouteChannelEdit      = "/settings/notifications/{id}/edit"
	RouteChannelDelete    = "/settings/notifications/{id}/delete"
	RouteChannelTest      = "/settings/notifications/{id}/test"
	RouteChannelRedeliver = "/settings/notifications/{id}/redeliver"

	RouteTenant = "/admin/tenant"
	// RouteSSO is the tenant's single sign-on screen, and its create form;
	// RouteSSOUpdate and RouteSSODelete change and remove a provider.
	RouteSSO       = "/admin/sso"
	RouteSSOUpdate = "/admin/sso/update"
	RouteSSODelete = "/admin/sso/delete"
	// RouteSSORefresh reads a SAML provider's IdP metadata again.
	RouteSSORefresh = "/admin/sso/refresh"
	// RouteSSOPassword saves whether the tenant takes passwords at all.
	RouteSSOPassword = "/admin/sso/password" // #nosec G101 -- a url path, not a credential
	// RouteSSOStart sends a browser to a provider, and RouteSSOCallback is
	// where every provider sends it back.
	RouteSSOStart    = "/login/sso/{key}"
	RouteSSOCallback = "/login/sso/callback"
	// RouteSSOApp is Open the app under the recovery codes of an app's
	// sign-in that completed by enrolling.
	RouteSSOApp = "/login/sso/app"
	// RouteSAMLACS is where a SAML IdP posts its response, and
	// RouteSAMLMetadata a SAML provider's service provider metadata.
	RouteSAMLACS      = "/login/sso/saml/{key}/acs"
	RouteSAMLMetadata = "/login/sso/saml/{key}/metadata"
	RouteMembers      = "/admin/tenant/members"
	RouteMemberRemove = "/admin/tenant/members/remove"
	// RouteMemberCeiling sets or clears one member's task access level ceiling.
	RouteMemberCeiling = "/admin/tenant/members/ceiling"
	// RouteRoleCeilings saves the ceilings of the viewer and member roles.
	RouteRoleCeilings = "/admin/tenant/ceilings"
	RouteRetention    = "/admin/tenant/retention"
	RoutePrune        = "/admin/tenant/prune"
	// RouteHousekeeping saves the tenant's cleanup rules and
	// RouteHousekeepingRun applies them once.
	RouteHousekeeping    = "/admin/tenant/housekeeping"
	RouteHousekeepingRun = "/admin/tenant/housekeeping/run"
	RouteDomains         = "/admin/domains"
	RouteDomainRemove    = "/admin/domains/remove"
	// The global admin area, which only a global admin sees: every tenant,
	// the global admins, and the users of any tenant.
	RouteGlobal             = "/admin/global"
	RouteGlobalTenants      = "/admin/global/tenants"
	RouteGlobalTenantRename = "/admin/global/tenants/rename"
	RouteGlobalTenantDelete = "/admin/global/tenants/delete"
	RouteGlobalAdmins       = "/admin/global/admins"
	RouteGlobalAdminRevoke  = "/admin/global/admins/revoke"
	RouteGlobalTenant       = "/admin/global/tenants/{key}"
	RouteGlobalUsers        = "/admin/global/users"
	RouteGlobalMembers      = "/admin/global/members"
	RouteGlobalAccount      = "/admin/global/accounts/{email}"
	RouteGlobalUserUpdate   = "/admin/global/users/update"
	RouteGlobalUserDelete   = "/admin/global/users/delete"
	RouteGlobalDomain       = "/admin/global/domains"

	RouteUsers      = "/admin/users"
	RouteUserUpdate = "/admin/users/update"
	RouteUserDelete = "/admin/users/delete"
	// RouteInvites issues an invite link from the Users screen, and the two
	// after it revoke and re-issue one.
	RouteInvites       = "/admin/users/invites"
	RouteInviteRevoke  = "/admin/users/invites/revoke"
	RouteInviteReissue = "/admin/users/invites/reissue"
	// RouteInviteAccept is the public page an invite link opens.
	RouteInviteAccept  = "/invite/{token}"
	RouteTokens        = "/admin/tokens"
	RouteTokenRevoke   = "/admin/tokens/revoke" // #nosec G101 -- a url path, not a credential
	RouteTokenRotate   = "/admin/tokens/rotate" // #nosec G101 -- a url path, not a credential
	RouteStatus        = "/admin/status"
	RouteConnections   = "/admin/connections"
	RouteConnectionEnd = "/admin/connections/end"
	RouteSSHKeys       = "/admin/ssh-keys"
	RouteSSHKeyRevoke  = "/admin/ssh-keys/revoke"
	RouteWebhooks      = "/admin/webhooks"
	RouteWebhookDelete = "/admin/webhooks/delete"
	RouteWebhookPing   = "/admin/webhooks/ping"
	// RouteWebhookOwner gives an endpoint an owner.
	RouteWebhookOwner = "/admin/webhooks/owner"
	RouteRedeliver    = "/admin/webhooks/deliveries/redeliver"

	RouteTransfer = "/transfer"
	RouteExport   = "/transfer/export"
	RouteImport   = "/transfer/import"

	// RouteProjectTaskExport downloads a project's tasks as a file.
	RouteProjectTaskExport = "/projects/{key}/tasks/export"

	// RouteProjectImport is the first step of an import, the upload, and
	// takes the upload. RouteProjectImportStep is every later step of one
	// staged upload, each at its own address so the browser's Back works.
	RouteProjectImport     = "/projects/{key}/import"
	RouteProjectImportStep = "/projects/{key}/import/{id}/{step}"
	RouteSync              = "/sync"
	RouteSyncSources       = "/sync/sources"
	RouteSyncDelete        = "/sync/sources/delete"
	RouteSyncRun           = "/sync/run"
	RouteSyncRuns          = "/sync/runs"

	// RouteSCIM is the SCIM provisioning screen; the routes under it turn
	// provisioning on and off, mint its token and map groups to roles.
	RouteSCIM        = "/admin/scim"
	RouteSCIMEnable  = "/admin/scim/enable"
	RouteSCIMDisable = "/admin/scim/disable"
	RouteSCIMToken   = "/admin/scim/token" // #nosec G101 -- a url path, not a credential
	RouteSCIMGroups  = "/admin/scim/groups"
	RouteSCIMUnmap   = "/admin/scim/groups/remove"

	// RouteFeatures is the tenant's feature flags screen; the routes under
	// it set a flag on or off and clear the tenant's setting.
	RouteFeatures     = "/admin/features"
	RouteFeatureSet   = "/admin/features/set"
	RouteFeatureUnset = "/admin/features/unset"
)

// Route patterns for component sharing.
const (
	RouteBundles      = "/bundles"
	RouteBundleExport = "/bundles/export"
	RouteBundleImport = "/bundles/import"
)

// RouteWorkflowTemplateApply creates a workflow from a built-in template.
const RouteWorkflowTemplateApply = "/workflow-templates/apply"
