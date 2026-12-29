// SPDX-License-Identifier: AGPL-3.0-or-later

package output

import (
	"fmt"
	"io"

	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"

	"github.com/heliopsy/tix/internal/core"
)

type tableFormatter struct {
	mode  Mode
	style TimeStyle
	names map[string]string
}

// Format renders data as a terminal table, falling back to reflection for unknown types.
// Every string in data is sanitized first: a table is read on a terminal, and
// the text in it was written by somebody else.
func (t *tableFormatter) Format(w io.Writer, data any) error {
	return t.format(w, ForDisplay(data), NewPainterWithNames(t.mode, w, t.style, ForDisplay(t.names)))
}

func (t *tableFormatter) format(w io.Writer, data any, p Painter) error {
	if data == nil {
		return noResults(w)
	}
	if rv := reflect.ValueOf(data); rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return noResults(w)
		}
		return t.format(w, rv.Elem().Interface(), p)
	}

	if ok, err := renderDAV(w, p, data); ok {
		return err
	}
	switch v := data.(type) {
	case core.TaskPage:
		return renderTaskPage(w, p, v)
	case []core.Task:
		return renderRows(w, p, taskHeader, v, p.taskRow)
	case []*core.Task:
		return renderRows(w, p, taskHeader, deref(v), p.taskRow)
	case core.Task:
		return renderRows(w, p, taskHeader, []core.Task{v}, p.taskRow)
	case []core.Project:
		return renderRows(w, p, projectHeader, v, p.projectRow)
	case []*core.Project:
		return renderRows(w, p, projectHeader, deref(v), p.projectRow)
	case core.Project:
		return renderRows(w, p, projectHeader, []core.Project{v}, p.projectRow)
	case []core.Workflow:
		return renderRows(w, p, workflowHeader, v, p.workflowRow)
	case []*core.Workflow:
		return renderRows(w, p, workflowHeader, deref(v), p.workflowRow)
	case core.Workflow:
		return renderRows(w, p, workflowHeader, []core.Workflow{v}, p.workflowRow)
	case []core.WorkflowTemplate:
		return renderRows(w, p, workflowTemplateHeader, v, workflowTemplateRow)
	case []core.Comment:
		return renderRows(w, p, commentHeader, v, p.commentRow)
	case []*core.Comment:
		return renderRows(w, p, commentHeader, deref(v), p.commentRow)
	case core.Comment:
		return renderRows(w, p, commentHeader, []core.Comment{v}, p.commentRow)
	case []core.APIToken:
		return renderRows(w, p, tokenHeader, v, p.tokenRow)
	case []*core.APIToken:
		return renderRows(w, p, tokenHeader, deref(v), p.tokenRow)
	case core.APIToken:
		return renderRows(w, p, tokenHeader, []core.APIToken{v}, p.tokenRow)
	case []core.SSHKey:
		return renderRows(w, p, sshKeyHeader, v, p.sshKeyRow)
	case []*core.SSHKey:
		return renderRows(w, p, sshKeyHeader, deref(v), p.sshKeyRow)
	case core.SSHKey:
		return renderRows(w, p, sshKeyHeader, []core.SSHKey{v}, p.sshKeyRow)
	case []core.AuditEntry:
		return renderRows(w, p, auditHeader, v, p.auditRow)
	case []*core.AuditEntry:
		return renderRows(w, p, auditHeader, deref(v), p.auditRow)
	case core.AuditEntry:
		return renderRows(w, p, auditHeader, []core.AuditEntry{v}, p.auditRow)
	case []core.WebhookEndpoint:
		return renderRows(w, p, endpointHeader, v, p.endpointRow)
	case []*core.WebhookEndpoint:
		return renderRows(w, p, endpointHeader, deref(v), p.endpointRow)
	case core.WebhookEndpoint:
		return renderRows(w, p, endpointHeader, []core.WebhookEndpoint{v}, p.endpointRow)
	case *core.IssuedWebhook:
		if v.SigningSecret == "" {
			return renderRows(w, p, endpointHeader, []core.WebhookEndpoint{v.WebhookEndpoint}, p.endpointRow)
		}
		return renderRows(w, p, issuedEndpointHeader, []core.IssuedWebhook{*v}, p.issuedEndpointRow)
	case []core.Tenant:
		return renderRows(w, p, tenantHeader, v, p.tenantRow)
	case []*core.Tenant:
		return renderRows(w, p, tenantHeader, deref(v), p.tenantRow)
	case []core.User:
		return renderRows(w, p, userHeader, v, p.userRow)
	case []core.TenantUser:
		return renderRows(w, p, tenantUserHeader, v, p.tenantUserRow)
	case []core.AccountLogEntry:
		return renderRows(w, p, accountLogHeader, v, p.accountLogRow)
	case []core.SessionInfo:
		return renderRows(w, p, sessionHeader, v, p.sessionRow)
	case core.User:
		return renderRows(w, p, userHeader, []core.User{v}, p.userRow)
	case *core.User:
		return renderRows(w, p, userHeader, []core.User{*v}, p.userRow)
	case core.IssuedToken:
		return renderRows(w, p, issuedHeader, []core.IssuedToken{v}, p.issuedRow)
	case *core.IssuedToken:
		return renderRows(w, p, issuedHeader, []core.IssuedToken{*v}, p.issuedRow)
	case core.Claim:
		return renderRows(w, p, claimHeader, []core.Claim{v}, p.claimRow)
	case *core.Claim:
		return renderRows(w, p, claimHeader, []core.Claim{*v}, p.claimRow)
	case []core.FieldDef:
		return renderRows(w, p, fieldHeader, v, fieldRow)
	case core.FieldDef:
		return renderRows(w, p, fieldHeader, []core.FieldDef{v}, fieldRow)
	case *core.FieldDef:
		return renderRows(w, p, fieldHeader, []core.FieldDef{*v}, fieldRow)
	case []core.Dependency:
		return renderRows(w, p, depHeader, v, p.depRow)
	case []core.WebhookDelivery:
		return renderRows(w, p, deliveryHeader, v, p.deliveryRow)
	case *core.WebhookDelivery:
		return renderRows(w, p, deliveryHeader, []core.WebhookDelivery{*v}, p.deliveryRow)
	case []core.Tag:
		return renderRows(w, p, tagHeader, v, tagRow)
	case core.Tag:
		return renderRows(w, p, tagHeader, []core.Tag{v}, tagRow)
	case []core.SyncSource:
		return renderRows(w, p, syncHeader, v, p.syncRow)
	case core.SyncSource:
		return renderRows(w, p, syncHeader, []core.SyncSource{v}, p.syncRow)
	case core.Tenant:
		return renderRows(w, p, tenantHeader, []core.Tenant{v}, p.tenantRow)
	case []core.Connection:
		return renderRows(w, p, connectionHeader, v, p.connectionRow)
	case core.ConnectionList:
		return renderConnectionList(w, p, v)
	case []core.Theme:
		return renderRows(w, p, themeHeader, v, themeRow)
	case core.Theme:
		return renderRows(w, p, themeHeader, []core.Theme{v}, themeRow)
	case []core.GroupPref:
		return renderRows(w, p, groupPrefHeader, v, groupPrefRow)
	case core.GroupPref:
		return renderRows(w, p, groupPrefHeader, []core.GroupPref{v}, groupPrefRow)
	case *core.GroupPref:
		return renderRows(w, p, groupPrefHeader, []core.GroupPref{*v}, groupPrefRow)
	case []core.InboxItem:
		return renderRows(w, p, inboxHeader, v, p.inboxRow)
	case core.InboxItem:
		return renderRows(w, p, inboxHeader, []core.InboxItem{v}, p.inboxRow)
	case *core.InboxItem:
		return renderRows(w, p, inboxHeader, []core.InboxItem{*v}, p.inboxRow)
	case []core.InboxChannel:
		return renderRows(w, p, channelHeader, v, p.channelRow)
	case *core.InboxChannel:
		return renderRows(w, p, channelHeader, []core.InboxChannel{*v}, p.channelRow)
	case *core.IssuedInboxChannel:
		return renderRows(w, p, issuedChannelHeader, []core.IssuedInboxChannel{*v}, issuedChannelRow)
	case []core.ChannelDelivery:
		return renderRows(w, p, channelDeliveryHeader, v, p.channelDeliveryRow)
	case *core.ChannelDelivery:
		return renderRows(w, p, channelDeliveryHeader, []core.ChannelDelivery{*v}, p.channelDeliveryRow)
	case []core.TaskTemplate:
		return renderRows(w, p, templateHeader, v, templateRow)
	case core.TaskTemplate:
		return renderRows(w, p, templateHeader, []core.TaskTemplate{v}, templateRow)
	case core.ProjectDeletion:
		return renderProjectDeletion(w, p, &v)
	case core.ProjectAccess:
		return renderProjectAccess(w, p, &v)
	case []core.ProjectGrant:
		return renderRows(w, p, projectGrantHeader, v, p.projectGrantRow)
	case core.ProjectGrant:
		return renderRows(w, p, projectGrantHeader, []core.ProjectGrant{v}, p.projectGrantRow)
	case []core.SavedFilter:
		return renderRows(w, p, savedFilterHeader, v, savedFilterRow)
	case core.SavedFilter:
		return renderRows(w, p, savedFilterHeader, []core.SavedFilter{v}, savedFilterRow)
	case *core.SavedFilter:
		return renderRows(w, p, savedFilterHeader, []core.SavedFilter{*v}, savedFilterRow)
	case *core.DependencyGraph:
		return renderDependencyGraph(w, p, v)
	case core.DependencyGraph:
		return renderDependencyGraph(w, p, &v)
	case *core.SyncResult:
		return renderSyncResult(w, p, v)
	case core.SyncResult:
		return renderSyncResult(w, p, &v)
	case core.TimeSettings:
		return renderTimeSettings(w, p, v)
	case []core.TenantFeature:
		return renderRows(w, p, featureHeader, v, featureRow)
	case *core.TenantFeature:
		return renderRows(w, p, featureHeader, []core.TenantFeature{*v}, featureRow)
	}
	return renderReflected(w, p, data)
}

var (
	taskHeader     = table.Row{"REF", "TITLE", "STATUS", "PRIORITY", "ASSIGNEE", "TAGS", "DUE", "REPEAT", "UPDATED", "WAITING"}
	projectHeader  = table.Row{"KEY", "NAME", "WORKFLOW", "COLOR", "ICON", "ARCHIVED", "RESTRICTED", "CREATED", "UPDATED"}
	workflowHeader = table.Row{"KEY", "NAME", "INITIAL", "CREATE IN", "STATES", "TRANSITIONS", "BUILTIN", "UPDATED"}
	commentHeader  = table.Row{"ID", "TASK", "AUTHOR", "BODY", "REACTIONS", "CREATED"}
	tokenHeader    = table.Row{"ID", "NAME", "ACTOR", "SCOPES", "PROJECT", "CLAIM", "CREATED", "EXPIRES", "LAST USED",
		"REVOKED"}
	sshKeyHeader          = table.Row{"ID", "ACTOR", "LABEL", "FINGERPRINT", "CREATED", "LAST USED", "REVOKED"}
	auditHeader           = table.Row{"SEQ", "ACTION", "SUBJECT", "ACTOR", "SOURCE", "VIA", "OCCURRED"}
	endpointHeader        = table.Row{"ID", "URL", "EVENTS", "ACTIVE", "CREATED"}
	tenantHeader          = table.Row{"ID", "KEY", "NAME", "ICON", "THEME", "CREATED", "DELETED"}
	syncResultHeader      = table.Row{"ENTITY", "CREATED", "UPDATED", "SKIPPED", "DELETED"}
	themeHeader           = table.Row{"NAME", "ACCENT", "SOFT", "SOURCE"}
	userHeader            = table.Row{"ID", "EMAIL", "NAME", "2FA", "CREATED", "DISABLED"}
	tenantUserHeader      = table.Row{"ID", "EMAIL", "NAME", "ROLE", "GLOBAL ADMIN", "2FA", "CREATED", "DISABLED"}
	accountLogHeader      = table.Row{"WHEN", "ACTION", "TENANT", "BY", "VIA", "DETAIL"}
	sessionHeader         = table.Row{"ID", "CREATED", "EXPIRES", "METHOD", "2FA", "CURRENT", "USER AGENT"}
	issuedHeader          = table.Row{"ID", "NAME", "SCOPES", "CLAIM", "TOKEN", "EXPIRES"}
	claimHeader           = table.Row{"REF", "TITLE", "STATUS", "LEASE EXPIRES", "TOKEN"}
	fieldHeader           = table.Row{"KEY", "LABEL", "TYPE", "REQUIRED", "OPTIONS"}
	depHeader             = table.Row{"TASK", "DEPENDS ON", "TITLE", "STATUS", "OPEN", "CREATED"}
	deliveryHeader        = table.Row{"ID", "ENDPOINT", "EVENT", "STATUS", "ATTEMPTS", "NEXT ATTEMPT", "CODE"}
	inboxHeader           = table.Row{"ID", "KIND", "TASK", "TITLE", "BY", "WHAT", "CREATED", "READ"}
	channelHeader         = table.Row{"ID", "NAME", "FORMAT", "KINDS", "ON", "URL", "CREATED"}
	issuedChannelHeader   = table.Row{"ID", "NAME", "FORMAT", "SECRET"}
	issuedEndpointHeader  = table.Row{"ID", "URL", "EVENTS", "ACTIVE", "CREATED", "SECRET"}
	channelDeliveryHeader = table.Row{"ID", "WHAT", "STATUS", "ATTEMPTS", "CODE", "ERROR", "CREATED"}
	tagHeader             = table.Row{"ID", "NAME", "PROJECT", "COLOR"}
	groupPrefHeader       = table.Row{"VIEW", "GROUP", "HIDDEN", "COLLAPSED", "STARRED", "POSITION"}
	savedFilterHeader     = table.Row{"NAME", "FILTER", "VIEW", "SORT", "SHARED", "MINE", "ID"}
	syncHeader            = table.Row{"ID", "SYSTEM", "NAME", "SETTINGS", "MAPPING", "CREDENTIALS", "READY ON SERVER", "CURSOR", "LAST RUN", "LAST STATUS"}
	templateHeader        = table.Row{"NAME", "PROJECT", "TITLE", "TASKS", "DUE IN", "USES"}
	featureHeader         = table.Row{"NAME", "STAGE", "ON", "FROM", "SERVER DEFAULT", "DESCRIPTION"}

	connectionHeader = table.Row{"ID", "SURFACE", "ACTOR", "FROM", "SINCE", "KEY"}
)

func (p Painter) connectionRow(c core.Connection) table.Row {
	who := c.ActorHandle
	if who == "" {
		who = c.ActorID
	}
	return table.Row{c.ID, string(c.Surface), who, c.Remote, p.style.Format(c.Since), c.Fingerprint}
}

// renderConnectionList names the server that answered before the connections
// it holds, because the view is one process's and reads as whole otherwise.
// renderSyncResult presents an import run. Without a case here the run fell
// through to the reflected renderer, which printed the Go struct: an operator
// finishing a sync saw &{map[task:3] map[] map[] ...} and had to read it.
//
// The counts are keyed by entity, so the table has one row per entity that the
// run touched rather than a fixed set of columns that would be empty for every
// adapter that imports only tasks.
func renderSyncResult(w io.Writer, p Painter, r *core.SyncResult) error {
	lead := fmt.Sprintf("Imported from %s source %q", r.System, r.Source)
	if r.DryRun {
		lead = fmt.Sprintf("Dry run against %s source %q: nothing was written", r.System, r.Source)
	}
	if _, err := fmt.Fprintln(w, lead+"."); err != nil {
		return err
	}

	entities := map[string]bool{}
	for _, m := range []map[string]int{r.Created, r.Updated, r.Skipped, r.Deleted} {
		for k := range m {
			entities[k] = true
		}
	}
	names := make([]string, 0, len(entities))
	for k := range entities {
		names = append(names, k)
	}
	sort.Strings(names)

	if len(names) == 0 {
		if _, err := fmt.Fprintln(w, "Nothing to import."); err != nil {
			return err
		}
	} else {
		rows := make([]table.Row, 0, len(names))
		for _, n := range names {
			rows = append(rows, table.Row{n, r.Created[n], r.Updated[n], r.Skipped[n], r.Deleted[n]})
		}
		if err := renderRows(w, p, syncResultHeader, rows, func(row table.Row) table.Row { return row }); err != nil {
			return err
		}
	}

	if r.Cursor != "" {
		if _, err := fmt.Fprintf(w, "Watermark: %s\n", r.Cursor); err != nil {
			return err
		}
	}
	for _, warning := range r.Warnings {
		if _, err := fmt.Fprintf(w, "Warning: %s\n", warning); err != nil {
			return err
		}
	}
	return nil
}

func renderConnectionList(w io.Writer, p Painter, list core.ConnectionList) error {
	if _, err := fmt.Fprintf(w, "Server %s, holding %d connections in total.\n",
		list.ServerID, list.Counts.Process); err != nil {
		return err
	}
	if len(list.Connections) == 0 {
		return noResults(w)
	}
	return renderRows(w, p, connectionHeader, list.Connections, p.connectionRow)
}

func (p Painter) userRow(u core.User) table.Row {
	name := truncate(u.DisplayName, 30)
	if u.Removed {
		name = strings.TrimSpace(name + " (removed)")
	}
	return table.Row{u.ID, u.Email, name, yesNo(u.TOTPEnrolled),
		p.style.Format(u.CreatedAt), p.style.FormatPtr(u.DisabledAt)}
}

func (p Painter) tenantUserRow(u core.TenantUser) table.Row {
	role := string(u.Role)
	if u.Removed {
		role = "removed"
	}
	return table.Row{u.ID, u.Email, truncate(u.DisplayName, 30), role, yesNo(u.GlobalAdmin), yesNo(u.TOTPEnrolled),
		p.style.Format(u.CreatedAt), p.style.FormatPtr(u.DisabledAt)}
}

func (p Painter) accountLogRow(e core.AccountLogEntry) table.Row {
	by := e.ByEmail
	if by == "" {
		by = "system"
	}
	if e.ByGlobalAdmin {
		by += " (global admin)"
	}
	return table.Row{p.style.Format(e.OccurredAt), string(e.Action), e.TenantKey, by, string(e.Via),
		accountLogDetail(e.Detail)}
}

func (p Painter) sessionRow(s core.SessionInfo) table.Row {
	return table.Row{s.ID, p.style.Format(s.CreatedAt), p.style.Format(s.ExpiresAt), s.Method,
		yesNo(s.SecondFactor), yesNo(s.Current), truncate(s.UserAgent, 60)}
}

// accountLogDetail renders an entry's detail as key=value pairs in key order.
func accountLogDetail(d map[string]any) string {
	keys := make([]string, 0, len(d))
	for k := range d {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%v", k, d[k]))
	}
	return strings.Join(parts, " ")
}

func (p Painter) issuedRow(t core.IssuedToken) table.Row {
	return table.Row{t.ID, t.Name, joinScopes(t.Scopes), claimRule(t.RequireClaim), t.Token,
		p.style.FormatPtr(t.ExpiresAt)}
}

// claimRule is a token's CLAIM cell: "required" when it changes only tasks
// its actor has claimed, empty otherwise.
func claimRule(required bool) string {
	if required {
		return "required"
	}
	return ""
}

func (p Painter) claimRow(c core.Claim) table.Row {
	var ref, title, status string
	if c.Task != nil {
		ref, title, status = p.Ref(c.Task.Ref), truncate(c.Task.Title, 40), p.Status(c.Task.Status)
	}
	return table.Row{ref, title, status, p.style.Format(c.LeaseExpiresAt), c.LeaseToken}
}

func fieldRow(f core.FieldDef) table.Row {
	return table.Row{f.Key, f.Label, string(f.Type), yesNo(f.Required),
		truncate(strings.Join(f.EnumOptions, ", "), 40)}
}

func (p Painter) depRow(d core.Dependency) table.Row {
	task, dep := d.TaskID, d.DependsOn
	if d.Ref != "" {
		task = ShowRef(d.Ref)
	}
	if d.DependsOnRef != "" {
		dep = ShowRef(d.DependsOnRef)
	}
	return table.Row{task, dep, truncate(d.DependsOnTitle, 50), d.DependsOnStatus, yesNo(d.DependsOnOpen),
		p.style.Format(d.CreatedAt)}
}

func (p Painter) deliveryRow(d core.WebhookDelivery) table.Row {
	code := ""
	if d.LastStatusCode != 0 {
		code = strconv.Itoa(d.LastStatusCode)
	}
	return table.Row{d.ID, d.EndpointID, strconv.FormatInt(d.EventSeq, 10), string(d.Status),
		strconv.Itoa(d.Attempts), p.style.Format(d.NextAttemptAt), code}
}

// groupPrefRow is one group of a view as its reader arranged it. A group
// left where the view draws it has no position, shown as a dash.
func groupPrefRow(g core.GroupPref) table.Row {
	pos := "-"
	if g.Position > 0 {
		pos = strconv.Itoa(g.Position)
	}
	return table.Row{g.View, g.Group, yesNo(g.Hidden), yesNo(g.Collapsed), yesNo(g.Starred), pos}
}

// savedFilterRow is one saved filter. An empty view or sort keeps whatever
// the reader has, shown as a dash.
func savedFilterRow(f core.SavedFilter) table.Row {
	return table.Row{f.Name, dashIfEmpty(f.Query), dashIfEmpty(f.View), dashIfEmpty(f.Sort),
		yesNo(f.Shared), yesNo(f.Mine), f.ID}
}

func dashIfEmpty(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func (p Painter) channelRow(c core.InboxChannel) table.Row {
	kinds := make([]string, len(c.Kinds))
	for i, k := range c.Kinds {
		kinds[i] = string(k)
	}
	return table.Row{c.ID, c.Name, string(c.Format), strings.Join(kinds, ","), yesNo(c.Active), c.URL,
		p.style.Format(c.CreatedAt)}
}

// issuedChannelRow is a channel as created, the one time its secret is shown.
func issuedChannelRow(c core.IssuedInboxChannel) table.Row {
	return table.Row{c.ID, c.Name, string(c.Format), c.SigningSecret}
}

func (p Painter) channelDeliveryRow(d core.ChannelDelivery) table.Row {
	what := "item " + d.ItemID
	if d.Test() {
		what = "test"
	}
	code := ""
	if d.LastStatusCode != 0 {
		code = strconv.Itoa(d.LastStatusCode)
	}
	return table.Row{d.ID, what, string(d.Status), strconv.Itoa(d.Attempts), code, d.LastError,
		p.style.Format(d.CreatedAt)}
}

// inboxRow is one inbox item. WHAT is the status change of a status item and
// the quoted text of the others.
func (p Painter) inboxRow(it core.InboxItem) table.Row {
	what := it.Excerpt
	if it.Kind == core.InboxStatus {
		what = it.FromStatus + " -> " + it.ToStatus
	}
	ref := ShowRef(it.TaskRef)
	if ref == "" {
		ref = it.TaskID
	}
	return table.Row{it.ID, string(it.Kind), ref, it.TaskTitle, it.ActorHandle, what,
		p.style.Format(it.CreatedAt), yesNo(it.Read())}
}

// templateRow is one template: a tenant-wide one names no project, shown as
// "all", and one with no due offset shows a dash.
func templateRow(t core.TaskTemplate) table.Row {
	project, due := ShowKey(t.ProjectKey), "-"
	if t.TenantWide() {
		project = "all"
	}
	if t.DueIn > 0 {
		due = t.DueIn.Human()
	}
	return table.Row{t.Name, project, t.Task.Title, strconv.Itoa(t.Task.Count()), due, strconv.Itoa(t.Uses)}
}

func tagRow(t core.Tag) table.Row {
	return table.Row{t.ID, t.Name, t.ProjectID, t.Color}
}

func (p Painter) syncRow(s core.SyncSource) table.Row {
	return table.Row{s.ID, s.System, s.Name, truncate(syncSettingsCell(s), 60), truncate(syncMappingCell(s), 40),
		truncate(syncCredentialsCell(s), 40), syncReadyCell(s), truncate(s.Cursor, 24),
		p.style.FormatPtr(s.LastRunAt), s.LastStatus}
}

// syncMappingCell says which mapping document a run on the server reads.
func syncMappingCell(s core.SyncSource) string {
	if s.Resolved == nil {
		return ""
	}
	switch m := s.Resolved.Mapping; m.From {
	case core.SyncFromStored:
		return "stored"
	case core.SyncFromPath:
		return "file " + m.Detail
	case core.SyncFromEnv:
		return "env " + m.Detail
	default:
		return m.From
	}
}

// syncCredentialsCell says where a run's credentials come from, naming the
// stored ones by their hints and the environment's by their variables.
func syncCredentialsCell(s core.SyncSource) string {
	if s.Resolved == nil {
		return ""
	}
	c := s.Resolved.Credentials
	switch c.From {
	case core.SyncFromStored:
		parts := make([]string, 0, len(s.Credentials))
		for _, h := range s.Credentials {
			if h.Hint != "" {
				parts = append(parts, h.Name+" ..."+h.Hint)
			} else {
				parts = append(parts, h.Name)
			}
		}
		return "stored: " + strings.Join(parts, ", ")
	case core.SyncFromEnv:
		return "env: " + c.Detail
	default:
		return c.From
	}
}

// syncReadyCell is "yes", or how many things the server lacks for a run.
func syncReadyCell(s core.SyncSource) string {
	switch {
	case s.Resolved == nil:
		return ""
	case s.Resolved.Ready():
		return "yes"
	default:
		return fmt.Sprintf("no, %d missing", len(s.Resolved.Missing))
	}
}

// syncSettingsCell lists a source's stored settings as key=value pairs, the
// mapping first, so a reader can tell what the source holds from what its
// environment supplies.
func syncSettingsCell(s core.SyncSource) string {
	var parts []string
	if s.MappingPath != "" {
		parts = append(parts, "mapping="+s.MappingPath)
	}
	keys := make([]string, 0, len(s.Config))
	for k := range s.Config {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		parts = append(parts, k+"="+s.Config[k])
	}
	return strings.Join(parts, " ")
}

func joinScopes(scopes []core.Scope) string {
	out := make([]string, len(scopes))
	for i, s := range scopes {
		out[i] = string(s)
	}
	return truncate(strings.Join(out, ", "), 40)
}

// StarMarker leads the reference of a task, or the key of a project, the
// reader has starred.
const StarMarker = "* "

func (p Painter) taskRow(t core.Task) table.Row {
	ref := p.Ref(t.Ref)
	if t.Starred {
		ref = StarMarker + ref
	}
	return table.Row{
		ref,
		truncate(t.Title, 60),
		p.Status(t.Status),
		p.Priority(t.Priority, priorityLabel(t.Priority)),
		p.Actor(t.AssigneeActorID),
		strings.Join(t.Tags, ", "),
		p.style.FormatPtr(t.DueAt),
		truncate(t.Recurrence, 30),
		p.style.Format(t.UpdatedAt),
		p.Blocked(t.Blocked, waitingCell(t)),
	}
}

// tenantIconCell is a tenant's icon as a table cell, read the way a project's
// is, and empty when the tenant set none.
func tenantIconCell(t core.Tenant) string {
	return projectIconCell(core.Project{Icon: t.Icon, IconName: t.IconName, IconImage: t.IconImage})
}

// projectIconCell is a project's icon as a table cell: a text icon as it is, a
// built-in one as its fallback glyph and name, an image as a mark and a word.
func projectIconCell(p core.Project) string {
	switch p.IconKind() {
	case core.IconKindBuiltin:
		return p.IconText() + " " + p.IconName
	case core.IconKindImage:
		return p.IconText() + " image"
	default:
		return p.Icon
	}
}

func (p Painter) projectRow(project core.Project) table.Row {
	key := ShowKey(project.Key)
	if project.Starred {
		key = StarMarker + key
	}
	return table.Row{
		key, truncate(project.Name, 40), project.WorkflowID,
		p.Swatch(project.Color), projectIconCell(project),
		yesNo(project.Archived()), yesNo(project.Restricted), p.style.Format(project.CreatedAt),
		p.style.Format(project.UpdatedAt),
	}
}

// workflowTemplateHeader leads with the purpose, which is what a reader picks a
// template by.
var workflowTemplateHeader = table.Row{"PURPOSE", "KEY", "NAME", "STATES", "FIELDS"}

// workflowTemplateRow renders one built-in workflow template.
func workflowTemplateRow(t core.WorkflowTemplate) table.Row {
	fields := make([]string, 0, len(t.Fields))
	for _, f := range t.Fields {
		fields = append(fields, f.Key)
	}
	return table.Row{t.Purpose, t.Key, t.Name, t.States, strings.Join(fields, ", ")}
}

func (p Painter) workflowRow(wf core.Workflow) table.Row {
	initial := wf.Definition.Initial
	if state, ok := wf.Definition.State(initial); ok {
		initial = p.StatusIn(state.Category, initial)
	}
	return table.Row{
		wf.Key, truncate(wf.Name, 40), initial, createInCell(wf.Definition),
		strconv.Itoa(len(wf.Definition.States)),
		strconv.Itoa(len(wf.Definition.Transitions)),
		yesNo(wf.Builtin), p.style.Format(wf.UpdatedAt),
	}
}

// createInCell names the states a new task may start in, or any when the
// workflow does not limit them.
func createInCell(d core.WorkflowDefinition) string {
	if len(d.CreateIn) == 0 {
		return "any"
	}
	return strings.Join(d.CreateStates(), ", ")
}

func (p Painter) commentRow(c core.Comment) table.Row {
	return table.Row{c.ID, c.TaskID, c.AuthorActorID, truncate(c.Body, 60), reactionCell(c.Reactions), p.style.Format(c.CreatedAt)}
}

// reactionCell writes a comment's reactions as emoji and count pairs.
func reactionCell(rs []core.Reaction) string {
	parts := make([]string, len(rs))
	for i, r := range rs {
		parts[i] = r.Emoji + " " + strconv.Itoa(r.Count)
	}
	return strings.Join(parts, "  ")
}

func (p Painter) tokenRow(t core.APIToken) table.Row {
	scopes := make([]string, 0, len(t.Scopes))
	for _, s := range t.Scopes {
		scopes = append(scopes, string(s))
	}
	return table.Row{
		t.ID, t.Name, t.ActorID, strings.Join(scopes, ", "), t.ProjectID, claimRule(t.RequireClaim),
		p.style.Format(t.CreatedAt), p.style.FormatPtr(t.ExpiresAt),
		p.style.FormatPtr(t.LastUsedAt), p.style.FormatPtr(t.RevokedAt),
	}
}

// sshKeyRow shows what tells one enrolled key from another.
//
// The key itself is not a column: it is eighty characters that never differ
// usefully between rows, and the fingerprint already identifies it, in the form
// an operator can compare against ssh-keygen -lf. The tenant is not a column
// either, since a listing only ever covers one.
func (p Painter) sshKeyRow(k core.SSHKey) table.Row {
	return table.Row{
		k.ID, k.ActorID, k.Label, k.Fingerprint,
		p.style.Format(k.CreatedAt), p.style.FormatPtr(k.LastUsedAt), p.style.FormatPtr(k.RevokedAt),
	}
}

func (p Painter) auditRow(a core.AuditEntry) table.Row {
	subject := a.SubjectType
	if a.SubjectID != "" {
		subject = a.SubjectType + "/" + a.SubjectID
	}
	return table.Row{
		strconv.FormatInt(a.Seq, 10), a.Action, subject, a.ActorID,
		string(a.Source), ViaLabel(a.Via), p.style.Format(a.OccurredAt),
	}
}

func (p Painter) endpointRow(e core.WebhookEndpoint) table.Row {
	return table.Row{
		e.ID, truncate(e.URL, 60), strings.Join(e.EventTypes, ", "),
		yesNo(e.Active), p.style.Format(e.CreatedAt),
	}
}

// issuedEndpointRow is an endpoint as saved, the one time a generated secret
// is shown.
func (p Painter) issuedEndpointRow(e core.IssuedWebhook) table.Row {
	return append(p.endpointRow(e.WebhookEndpoint), e.SigningSecret)
}

func (p Painter) tenantRow(t core.Tenant) table.Row {
	theme := t.Theme
	if theme == "" {
		// Not blank: a tenant that names nothing still has an accent, and an
		// empty cell reads as "no colour" rather than "one nobody picked".
		theme = "(derived)"
	}
	return table.Row{
		t.ID, t.Key, truncate(t.Name, 40), tenantIconCell(t), theme,
		p.style.Format(t.CreatedAt), p.style.FormatPtr(t.DeletedAt),
	}
}

// themeRow renders one resolvable palette. The source column is the useful
// one: it says which names an operator may redefine in configuration.
func themeRow(t core.Theme) table.Row {
	source := "config"
	if t.BuiltIn {
		source = "built-in"
	}
	return table.Row{t.Name, t.Accent, t.AccentSoft, source}
}

func renderTaskPage(w io.Writer, p Painter, page core.TaskPage) error {
	if err := renderRows(w, p, taskHeader, page.Tasks, p.taskRow); err != nil {
		return err
	}
	if page.NextCursor == "" {
		return nil
	}
	if _, err := fmt.Fprintf(w, "%s %s\n", p.Muted("next cursor:"), page.NextCursor); err != nil {
		return fmt.Errorf("writing cursor: %w", err)
	}
	return nil
}

func renderRows[T any](w io.Writer, p Painter, header table.Row, items []T, row func(T) table.Row) error {
	tbl := newWriter()
	tbl.AppendHeader(paintHeader(p, header))
	for _, item := range items {
		tbl.AppendRow(row(item))
	}
	return emit(w, p, tbl)
}

func renderReflected(w io.Writer, p Painter, data any) error {
	rv := reflect.ValueOf(data)
	if rv.Kind() != reflect.Slice {
		if rv.Kind() == reflect.Struct {
			return renderStructs(w, p, reflect.Append(reflect.MakeSlice(reflect.SliceOf(rv.Type()), 0, 1), rv))
		}
		_, err := fmt.Fprintf(w, "%v\n", data)
		return err
	}
	rv = concreteSlice(rv)
	elem := rv.Type().Elem()
	if elem.Kind() == reflect.Pointer {
		elem = elem.Elem()
	}
	if elem.Kind() != reflect.Struct {
		if rv.Len() == 0 {
			return noResults(w)
		}
		for i := 0; i < rv.Len(); i++ {
			if _, err := fmt.Fprintf(w, "%v\n", rv.Index(i).Interface()); err != nil {
				return err
			}
		}
		return nil
	}
	return renderStructs(w, p, rv)
}

func renderStructs(w io.Writer, p Painter, rv reflect.Value) error {
	elem := rv.Type().Elem()
	if elem.Kind() == reflect.Pointer {
		elem = elem.Elem()
	}
	tbl := newWriter()
	header := make(table.Row, 0, elem.NumField())
	for i := 0; i < elem.NumField(); i++ {
		if skipField(elem.Field(i)) {
			continue
		}
		header = append(header, elem.Field(i).Name)
	}
	tbl.AppendHeader(paintHeader(p, header))
	for i := 0; i < rv.Len(); i++ {
		item := rv.Index(i)
		if item.Kind() == reflect.Pointer {
			if item.IsNil() {
				continue
			}
			item = item.Elem()
		}
		row := make(table.Row, 0, elem.NumField())
		for f := 0; f < elem.NumField(); f++ {
			if skipField(elem.Field(f)) {
				continue
			}
			row = append(row, showCell(elem.Field(f), p.reflectedCell(item.Field(f).Interface())))
		}
		tbl.AppendRow(row)
	}
	return emit(w, p, tbl)
}

// reflectedCell renders one field of a struct the table has no layout for. An
// instant goes through the reader's style like every other timestamp in a
// table; fmt's own rendering of a time.Time is Go's debugging layout, in
// whatever zone the value happened to carry.
func (p Painter) reflectedCell(v any) string {
	switch t := v.(type) {
	case time.Time:
		return p.style.Format(t)
	case *time.Time:
		return p.style.FormatPtr(t)
	}
	return fmt.Sprintf("%v", v)
}

// renderTimeSettings lays out one row per level, so a reader sees what each
// level holds and which one is in force.
func renderTimeSettings(w io.Writer, p Painter, s core.TimeSettings) error {
	inherit := func(v string) string {
		if v == "" {
			return "(inherit)"
		}
		return v
	}
	tbl := newWriter()
	tbl.AppendHeader(paintHeader(p, table.Row{"LEVEL", "FORMAT", "TIMEZONE"}))
	tbl.AppendRow(table.Row{core.TimeSourceGlobal, inherit(s.Global.TimeFormat), inherit(s.Global.Timezone)})
	tbl.AppendRow(table.Row{core.TimeSourceTenant, inherit(s.Tenant.TimeFormat), inherit(s.Tenant.Timezone)})
	if s.Personal {
		tbl.AppendRow(table.Row{core.TimeSourceUser, inherit(s.User.TimeFormat), inherit(s.User.Timezone)})
	}
	tbl.AppendRow(table.Row{"in use", s.Effective.TimeFormat + " (from " + s.FormatSource + ")",
		s.Effective.Timezone + " (from " + s.TimezoneSource + ")"})
	return emit(w, p, tbl)
}

// showCell renders a reflected cell in display form when its field is tagged
// show:"ref" (a task reference) or show:"key" (a project key), so a command's
// own result struct shows INFRA-8 while its JSON keeps the stored infra-8.
func showCell(f reflect.StructField, cell string) string {
	switch f.Tag.Get("show") {
	case "ref":
		return ShowRef(cell)
	case "key":
		return ShowKey(cell)
	}
	return cell
}

func newWriter() table.Writer {
	tbl := table.NewWriter()
	style := table.StyleLight
	// go-pretty decides its own colours from the real process environment,
	// which ignores the mode this invocation resolved, so every style is
	// applied by the Painter instead. go-pretty measures cell widths with
	// escape codes stripped, which is what keeps a coloured table's columns
	// identical to a plain one's.
	style.Color = table.ColorOptions{}
	tbl.SetStyle(style)
	return tbl
}

// emit writes a rendered table, dimming its rules when colour is on.
func emit(w io.Writer, p Painter, tbl table.Writer) error {
	out := tbl.Render()
	if p.Enabled() {
		out = dimRules(p, out)
	}
	if _, err := fmt.Fprintln(w, out); err != nil {
		return fmt.Errorf("writing table: %w", err)
	}
	return nil
}

// boxRun matches a run of box-drawing characters. The rules are dimmed after
// rendering rather than through the style, because go-pretty builds a
// horizontal rule by repeating its character and counts raw runes while doing
// it, which an escape sequence would throw off.
var boxRun = regexp.MustCompile(`[\x{2500}-\x{257F}]+`)

// dimRules mutes every rule so the data is what the eye lands on.
func dimRules(p Painter, rendered string) string {
	return boxRun.ReplaceAllStringFunc(rendered, p.Muted)
}

// paintHeader styles every header cell, leaving non-string cells alone.
func paintHeader(p Painter, header table.Row) table.Row {
	if !p.Enabled() {
		return header
	}
	out := make(table.Row, len(header))
	for i, cell := range header {
		if s, ok := cell.(string); ok {
			out[i] = p.Header(s)
			continue
		}
		out[i] = cell
	}
	return out
}

func noResults(w io.Writer) error {
	_, err := fmt.Fprintln(w, "No results.")
	return err
}

func deref[T any](items []*T) []T {
	out := make([]T, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		out = append(out, *item)
	}
	return out
}

func priorityLabel(p core.Priority) string {
	switch p {
	case core.PriorityHighest:
		return "highest"
	case core.PriorityHigh:
		return "high"
	case core.PriorityNormal:
		return "normal"
	case core.PriorityLow:
		return "low"
	case core.PriorityLowest:
		return "lowest"
	default:
		return strconv.Itoa(int(p))
	}
}

// waitingCell names the unfinished tasks a task waits on, "no" when it waits
// on none, and "yes" when a server reported the wait without naming them.
func waitingCell(t core.Task) string {
	switch {
	case len(t.WaitingOn) > 0:
		return truncate(strings.Join(t.WaitingOn, ", "), 30)
	case t.Blocked:
		return "yes"
	default:
		return "no"
	}
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func truncate(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if text.StringWidth(s) <= max {
		return s
	}
	used, out := 0, strings.Builder{}
	for _, r := range s {
		w := text.StringWidth(string(r))
		if used+w > max-1 {
			break
		}
		used += w
		out.WriteRune(r)
	}
	return out.String() + "…"
}

// skipField reports whether the reflection fallback must leave a field out.
// A field marked json:"-" is excluded from serialisation deliberately, which is
// how secrets are kept out of output; the fallback has to honour that too. A
// field marked table:"-" is serialised but has no column, for detail a
// command already says on standard error.
func skipField(f reflect.StructField) bool {
	if f.PkgPath != "" || f.Tag.Get("table") == "-" {
		return true
	}
	return strings.HasPrefix(f.Tag.Get("json"), "-") || strings.HasPrefix(f.Tag.Get("yaml"), "-")
}

// concreteSlice retypes a slice of interfaces to the concrete type its elements
// share, so a buffered stream renders real columns instead of falling through
// to a whole-struct %v that would ignore field tags.
func concreteSlice(rv reflect.Value) reflect.Value {
	if rv.Type().Elem().Kind() != reflect.Interface || rv.Len() == 0 {
		return rv
	}
	first := rv.Index(0).Elem()
	if !first.IsValid() {
		return rv
	}
	typed := reflect.MakeSlice(reflect.SliceOf(first.Type()), 0, rv.Len())
	for i := range rv.Len() {
		e := rv.Index(i).Elem()
		if !e.IsValid() || e.Type() != first.Type() {
			return rv
		}
		typed = reflect.Append(typed, e)
	}
	return typed
}

// projectDeletionHeader heads the status mapping a project deletion applies.
var projectDeletionHeader = table.Row{"STATUS", "TASKS"}

// renderProjectDeletion says what deleting a project did, or would do, to its
// tasks, and for a move lists the status mapping one source status per row as
// "from -> to", which the reflected fallback printed as a slice of structs.
func renderProjectDeletion(w io.Writer, p Painter, d *core.ProjectDeletion) error {
	if _, err := fmt.Fprintln(w, projectDeletionLead(d)); err != nil {
		return err
	}
	if len(d.Statuses) == 0 {
		return nil
	}
	return renderRows(w, p, projectDeletionHeader, d.Statuses, func(s core.StatusMove) table.Row {
		return table.Row{s.From + " -> " + s.To, s.Tasks}
	})
}

// projectDeletionLead is the sentence above a project deletion's mapping.
func projectDeletionLead(deletion *core.ProjectDeletion) string {
	shown := *deletion
	shown.Project, shown.MoveTo = ShowKey(shown.Project), ShowKey(shown.MoveTo)
	d := &shown
	n := countOf(d.Total(), "task", "tasks")
	switch {
	case d.DryRun && d.Total() == 0:
		return fmt.Sprintf("Dry run, planned only: %s holds no tasks and would be deleted; nothing was written.", d.Project)
	case d.DryRun && d.MoveTo != "":
		return fmt.Sprintf("Dry run, planned only: deleting %s would move its %s to %s; nothing was written.", d.Project, n, d.MoveTo)
	case d.DryRun && d.DeleteTasks:
		return fmt.Sprintf("Dry run, planned only: deleting %s would delete its %s permanently; nothing was written.",
			d.Project, countOf(d.WouldDelete, "task", "tasks"))
	case d.DryRun:
		return fmt.Sprintf("Dry run, planned only: %s holds %s; pass --move-tasks-to KEY or --delete-tasks; nothing was written.",
			d.Project, n)
	case d.Total() == 0:
		return fmt.Sprintf("Deleted project %s, which held no tasks.", d.Project)
	case d.MoveTo != "":
		return fmt.Sprintf("Deleted project %s and moved its %s to %s.", d.Project, n, d.MoveTo)
	default:
		return fmt.Sprintf("Deleted project %s with its %s, permanently.", d.Project, countOf(d.Deleted, "task", "tasks"))
	}
}

// countOf spells a count with the noun that agrees with it.
func countOf(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// ViaLabel renders an access channel in a few words: the kind, and the token
// or job that names the caller on it.
func ViaLabel(v core.Via) string {
	v = v.Known()
	label := string(v.Kind)
	switch {
	case v.TokenName != "":
		label += " (" + v.TokenName + ")"
	case v.Job != "":
		label += " (" + v.Job + ")"
	}
	if v.Origin != "" {
		label += " from " + string(v.Origin)
	}
	return label
}

func featureRow(f core.TenantFeature) table.Row {
	return table.Row{string(f.Name), string(f.Stage), onOff(f.Enabled), string(f.Source), onOff(f.InstanceDefault), f.Description}
}

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}
