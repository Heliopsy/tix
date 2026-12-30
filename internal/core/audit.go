// SPDX-License-Identifier: AGPL-3.0-or-later

package core

import (
	"slices"
	"strings"
)

// AuditKind is one kind of record the audit log names as a subject: the
// subject_type an entry carries, the words a picker and a sentence show for
// it, and the actions the service records against it.
type AuditKind struct {
	// Type is the subject_type entries of this kind carry, such as task.
	Type string `json:"type" yaml:"type"`
	// Label names the kind in a picker, plural: Tasks.
	Label string `json:"label" yaml:"label"`
	// Noun names one record of the kind in a sentence: a task.
	Noun string `json:"noun" yaml:"noun"`
	// Actions are the actions recorded against the kind, in reading order.
	Actions []string `json:"actions" yaml:"actions"`
}

// auditKinds is every subject type the service writes, in the order a picker
// offers them. A test in internal/service reads every audit call the service
// makes and fails while one names a kind or an action missing here.
var auditKinds = []AuditKind{
	{"task", "Tasks", "a task", []string{
		"task.create", "task.update", "task.transition", "task.move", "task.delete", "task.restore",
		"task.claim", "task.release", "task.lease_renew", "task.lease_expire", "task.reclaim",
		"task.snooze", "task.unsnooze", "task.wake", "task.star", "task.unstar",
		"task.copy", "task.template", "task.migrate", "task.level",
		"dependency.add", "dependency.remove", "tag.add", "tag.remove",
		"sync.task.create", "sync.task.update",
	}},
	{"comment", "Comments", "a comment", []string{
		"comment.add", "comment.edit", "comment.delete", "comment.react", "comment.unreact",
	}},
	{"artifact", "Artifacts", "an artifact", []string{"artifact.put"}},
	{"project", "Projects", "a project", []string{
		"project.create", "project.update", "project.delete", "task.import", "housekeeping.update", "bundle.import",
	}},
	{"project_access", "Project access", "project access", []string{
		"project.restrict", "project.grant", "project.ungrant",
	}},
	{"workflow", "Workflows", "a workflow", []string{"workflow.put", "workflow.delete", "bundle.import"}},
	{"field_def", "Custom fields", "a custom field", []string{"field.put", "field.delete", "bundle.import"}},
	{"field", "Field values", "a custom field", []string{"field.put", "field.delete"}},
	{"tag", "Tags", "a tag", []string{"tag.put", "bundle.import"}},
	{"template", "Task templates", "a task template", []string{
		"template.save", "template.update", "template.delete",
	}},
	{"filter", "Saved filters", "a saved filter", []string{
		"filter.save", "filter.update", "filter.order", "filter.delete",
	}},
	{"view", "Board views", "a board view", []string{"view.group.set", "view.order", "view.reset"}},
	{"user", "Users", "a user", []string{
		"user.create", "user.signup", "user.update", "user.time_prefs", "user.password_change", "user.delete",
		"member.add", "member.ceiling", "global_admin.grant", "global_admin.revoke", "sso.user_created",
		"scim.user.create", "scim.user.link", "scim.user.update", "scim.user.delete", "scim.role",
	}},
	{"user_invite", "Invitations", "an invitation", []string{
		"user_invite.create", "user_invite.reissue", "user_invite.revoke", "user_invite.accept",
	}},
	{"membership", "Memberships", "a membership", []string{"member.add", "member.remove"}},
	{"actor", "People and agents", "a person or agent", []string{
		"actor.create", "actor.rename", "actor.avatar_set", "actor.avatar_remove",
		"agent.create", "agent.owner", "agent.visibility", "access.explain", "sync.actor.create",
	}},
	{"session", "Sign-ins", "a session", []string{"user.login", "user.logout", "session.revoke"}},
	{"api_token", "API tokens", "an API token", []string{ // #nosec G101 -- display words, not a credential
		"token.create", "token.rotate", "token.rotate_other", "token.revoke", "token.revoke_other",
	}},
	{"ssh_key", "SSH keys", "an SSH key", []string{"sshkey.enrol", "sshkey.revoke"}},
	{"totp", "Second factors", "a second factor", []string{
		"user.totp.enrol", "user.totp.confirm", "user.totp.codes_issued", "user.totp.recovery_spent",
		"user.totp.gate", "user.totp.remove", "user.totp.clear",
	}},
	{"sso_identity", "Single sign-on identities", "a single sign-on identity", []string{"sso.login", "sso.link"}},
	{"sso_provider", "Single sign-on providers", "a single sign-on provider", []string{
		"sso.provider.create", "sso.provider.update", "sso.provider.refresh", "sso.provider.delete", "sso.denied",
		"sso.instance.opt_in", "sso.instance.mapping", "sso.instance.opt_out",
	}},
	{"sso_instance_provider", "Instance sign-in providers", "an instance sign-in provider", []string{
		"sso.instance.create", "sso.instance.update", "sso.instance.delete",
	}},
	{"scim", "SCIM settings", "the SCIM settings", []string{
		"scim.enable", "scim.disable", "scim.token", "scim.map", "scim.unmap",
	}},
	{"scim_group", "SCIM groups", "a SCIM group", []string{
		"scim.group.create", "scim.group.update", "scim.group.delete",
	}},
	{"pairing", "App pairings", "an app pairing", []string{"pairing.create", "pairing.redeem"}},
	{"calendar_feed", "Calendar feeds", "a calendar feed", []string{
		"calendar_feed.create", "calendar_feed.filter", "calendar_feed.rotate", "calendar_feed.revoke",
	}},
	{"connection", "Connections", "a connection", []string{"connection.end"}},
	{"domain", "Domains", "a domain", []string{"domain.add", "domain.update", "domain.remove"}},
	{"inbox", "Inbox", "the inbox", []string{
		"inbox.read", "inbox.unread", "inbox.read_all", "inbox.prefs",
		"inbox.channel.create", "inbox.channel.update", "inbox.channel.test",
		"inbox.channel.redeliver", "inbox.channel.delete",
	}},
	{"sync_source", "Sync sources", "a sync source", []string{"sync.source.put", "sync.source.delete", "sync.run"}},
	{"webhook", "Webhooks", "a webhook", []string{"webhook.put", "webhook.ping", "webhook.delete", "bundle.import"}},
	{"webhook_delivery", "Webhook deliveries", "a webhook delivery", []string{"webhook.redeliver"}},
	{"feature_flag", "Feature flags", "a feature flag", []string{"feature_flag.set", "feature_flag.unset"}},
	{"tenant", "Tenant", "the tenant", []string{
		"tenant.create", "tenant.update", "tenant.delete", "import", "retention.update", "retention.prune",
		"housekeeping.update",
	}},
}

// AuditKinds returns every subject kind the audit log records, in picker
// order. The slice and its action lists are copies.
func AuditKinds() []AuditKind {
	out := make([]AuditKind, len(auditKinds))
	for i, k := range auditKinds {
		k.Actions = slices.Clone(k.Actions)
		out[i] = k
	}
	return out
}

// AuditKindOf returns the kind a subject type names, and false for a subject
// type the service does not record.
func AuditKindOf(subjectType string) (AuditKind, bool) {
	for _, k := range auditKinds {
		if k.Type == subjectType {
			k.Actions = slices.Clone(k.Actions)
			return k, true
		}
	}
	return AuditKind{}, false
}

// AuditKindTypes lists the subject types in picker order.
func AuditKindTypes() []string {
	out := make([]string, len(auditKinds))
	for i, k := range auditKinds {
		out[i] = k.Type
	}
	return out
}

// AuditActionMatches reports whether action is selected by pattern: equal to
// it, or, for a pattern ending in "*", starting with what precedes the star,
// so "task.*" selects every task action.
func AuditActionMatches(pattern, action string) bool {
	if prefix, ok := strings.CutSuffix(pattern, "*"); ok {
		return strings.HasPrefix(action, prefix)
	}
	return pattern == action
}

// viaLabels name each access channel for a picker.
var viaLabels = map[ViaKind]string{
	ViaWeb:       "Web",
	ViaAPI:       "API token",
	ViaCLILocal:  "CLI on the database",
	ViaCLIRemote: "CLI through a server",
	ViaSSH:       "SSH",
	ViaMCP:       "MCP",
	ViaSync:      "Sync",
	ViaImport:    "Import",
	ViaSCIM:      "SCIM provisioning",
	ViaCalDAV:    "CalDAV app",
	ViaSystem:    "System",
	ViaUnknown:   "Unknown (older entries)",
}

// Label names the channel for a picker.
func (k ViaKind) Label() string {
	if l, ok := viaLabels[k]; ok {
		return l
	}
	return string(k)
}

// AuditSources are the surfaces a recorded change can have arrived from, in
// the order a picker offers them.
var AuditSources = []Source{SourceWeb, SourceCLI, SourceAPI, SourceTUI, SourceSystem}

// sourceLabels name each surface for a picker.
var sourceLabels = map[Source]string{
	SourceWeb: "Web", SourceCLI: "CLI", SourceAPI: "API", SourceTUI: "Terminal interface", SourceSystem: "System",
}

// Label names the surface for a picker.
func (s Source) Label() string {
	if l, ok := sourceLabels[s]; ok {
		return l
	}
	return string(s)
}

// AuditExclusion holds what an audit listing rejects entries for. Values of
// one field are alternatives: an entry matching any of them is left out.
type AuditExclusion struct {
	ActorIDs     []string  `json:"actor_ids,omitempty" yaml:"actor_ids,omitempty"`
	SubjectTypes []string  `json:"subject_types,omitempty" yaml:"subject_types,omitempty"`
	Actions      []string  `json:"actions,omitempty" yaml:"actions,omitempty"`
	Sources      []Source  `json:"sources,omitempty" yaml:"sources,omitempty"`
	Vias         []ViaKind `json:"vias,omitempty" yaml:"vias,omitempty"`
	Tokens       []string  `json:"tokens,omitempty" yaml:"tokens,omitempty"`
	ProjectIDs   []string  `json:"project_ids,omitempty" yaml:"project_ids,omitempty"`
	TaskIDs      []string  `json:"task_ids,omitempty" yaml:"task_ids,omitempty"`
	// Words are free-text terms an entry may not hold, resolved by the
	// service like AuditFilter.Words.
	Words []AuditWord `json:"-" yaml:"-"`
}

// Empty reports whether the exclusion rejects nothing.
func (x AuditExclusion) Empty() bool {
	return len(x.ActorIDs) == 0 && len(x.SubjectTypes) == 0 && len(x.Actions) == 0 && len(x.Sources) == 0 &&
		len(x.Vias) == 0 && len(x.Tokens) == 0 && len(x.ProjectIDs) == 0 && len(x.TaskIDs) == 0 && len(x.Words) == 0
}

// AuditWord is one free-text term of an audit listing, as the service
// resolved it. An entry holds the word when its action, kind, source,
// channel, token or either snapshot contains it, case-insensitively, when it
// was made by one of ActorIDs (the actors whose handle or name contains the
// word), or when it is about one of TaskIDs (the task the word names by its
// reference, with that task's comments and artifacts).
type AuditWord struct {
	Text     string
	ActorIDs []string
	TaskIDs  []string
}

// AuditFacets is what an audit filter can be built from: the vocabulary the
// service records and, for the parts that depend on use, what the reader's
// visible log actually holds.
type AuditFacets struct {
	// Kinds are every subject kind with its label and actions.
	Kinds []AuditKind `json:"kinds" yaml:"kinds"`
	// Vias are the access channels, with labels.
	Vias []AuditChoice `json:"vias" yaml:"vias"`
	// Sources are the surfaces, with labels.
	Sources []AuditChoice `json:"sources" yaml:"sources"`
	// Actions are every action the service records, with labels, in kind order.
	Actions []AuditAction `json:"actions" yaml:"actions"`
	// Tokens are the API token names entries the reader can see were made
	// with, sorted.
	Tokens []string `json:"tokens" yaml:"tokens"`
	// Actors are the actors who made entries the reader can see, by name.
	Actors []AuditActor `json:"actors" yaml:"actors"`
}

// AuditChoice is one value a picker offers and the words it shows for it.
type AuditChoice struct {
	Value string `json:"value" yaml:"value"`
	Label string `json:"label" yaml:"label"`
}

// AuditActor is an actor as an audit row or picker shows them.
type AuditActor struct {
	// ID is the actor's identifier, which actor_id and actor: select by.
	ID string `json:"id" yaml:"id"`
	// Name is what to call them: the handle, or a generated name for an
	// actor the reader cannot look up.
	Name string `json:"name" yaml:"name"`
	// Handle is the actor's handle, empty when it could not be read.
	Handle string `json:"handle,omitempty" yaml:"handle,omitempty"`
	// Kind is user, agent or system, empty when it could not be read.
	Kind ActorKind `json:"kind,omitempty" yaml:"kind,omitempty"`
	// AvatarURL is the API path of the actor's picture, absent when they
	// have none.
	AvatarURL string `json:"avatar_url,omitempty" yaml:"avatar_url,omitempty"`
}

// AuditAction is one action the service records, the words a picker shows
// for it, and the kinds it is recorded against; bundle.import, for one, is
// recorded against everything an import writes.
type AuditAction struct {
	Value string   `json:"value" yaml:"value"`
	Label string   `json:"label" yaml:"label"`
	Kinds []string `json:"kinds" yaml:"kinds"`
}

// AuditActions lists every action the service records once, with its label,
// in the order the kinds first name them.
func AuditActions() []AuditAction {
	var out []AuditAction
	at := map[string]int{}
	for _, k := range auditKinds {
		for _, a := range k.Actions {
			if i, seen := at[a]; seen {
				out[i].Kinds = append(out[i].Kinds, k.Type)
				continue
			}
			at[a] = len(out)
			out = append(out, AuditAction{Value: a, Label: AuditActionLabel(a), Kinds: []string{k.Type}})
		}
	}
	return out
}

// actionWords are the parts of an action name a label spells differently.
var actionWords = map[string]string{
	"totp": "TOTP", "sso": "SSO", "scim": "SCIM", "api": "API", "ssh": "SSH", "url": "URL", "oidc": "OIDC",
	"saml": "SAML", "caldav": "CalDAV", "mcp": "MCP", "id": "ID", "sshkey": "SSH key",
}

// AuditActionLabel words an action for a picker: its separators as spaces,
// capitalised, so task.lease_expire reads "Task lease expire" and
// user.totp.clear "User TOTP clear".
func AuditActionLabel(action string) string {
	words := strings.FieldsFunc(action, func(r rune) bool { return r == '.' || r == '_' || r == '-' })
	for i, w := range words {
		if spelled, ok := actionWords[w]; ok {
			words[i] = spelled
		} else if i == 0 {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}

// AuditTask is the task an audit row is about, or that its comment or
// artifact hangs off, as a row shows it.
type AuditTask struct {
	ID    string `json:"id" yaml:"id"`
	Ref   string `json:"ref" yaml:"ref"`
	Title string `json:"title" yaml:"title"`
}

// AuditProject is the project an audit row belongs to, as a row shows it.
type AuditProject struct {
	ID    string       `json:"id" yaml:"id"`
	Key   string       `json:"key" yaml:"key"`
	Name  string       `json:"name" yaml:"name"`
	Color ProjectColor `json:"color,omitempty" yaml:"color,omitempty"`
}

// AuditDisplay is an audit entry as a person reads it, filled in when a
// listing asks for it: the same words and links the web Activity screen shows.
type AuditDisplay struct {
	// Summary is one sentence saying who did what to what.
	Summary string `json:"summary" yaml:"summary"`
	// Verb is create, update, delete, expire or other.
	Verb string `json:"verb" yaml:"verb"`
	// KindLabel is the plural label of the entry's subject kind.
	KindLabel string `json:"kind_label" yaml:"kind_label"`
	// SubjectLabel names the record, such as INFRA-5 or "a comment on INFRA-5".
	SubjectLabel string `json:"subject_label" yaml:"subject_label"`
	// SubjectRef is the reference of the task the entry is about, for a task,
	// a comment or an artifact the reader can see.
	SubjectRef string `json:"subject_ref,omitempty" yaml:"subject_ref,omitempty"`
	// SubjectLink is the web path of the record, relative to the server.
	SubjectLink string `json:"subject_link,omitempty" yaml:"subject_link,omitempty"`
	// Task is the task the record is or hangs off, when the reader can see it.
	Task *AuditTask `json:"task,omitempty" yaml:"task,omitempty"`
	// Project is the project the record belongs to, when the reader can see it.
	Project *AuditProject `json:"project,omitempty" yaml:"project,omitempty"`
	// Actor is who made the change, absent for a system change.
	Actor *AuditActor `json:"actor,omitempty" yaml:"actor,omitempty"`
	// Run is the stretch of back-to-back work the entry belongs to, filled
	// in when a listing asks to fold and the run holds more than one entry.
	Run *AuditRun `json:"run,omitempty" yaml:"run,omitempty"`
}

// AuditRun is a run of entries one actor made back to back on one day, which
// a feed draws as one counted row. Every entry of a run carries the same run,
// and a run's entries are adjacent in the page.
type AuditRun struct {
	// Count is how many entries the run holds.
	Count int `json:"count" yaml:"count"`
	// FirstSeq and LastSeq are the sequence numbers of the run's oldest and
	// newest entries. FirstSeq names the run: it stays put as the run grows.
	FirstSeq int64 `json:"first_seq" yaml:"first_seq"`
	LastSeq  int64 `json:"last_seq" yaml:"last_seq"`
	// Summary words the whole run as one sentence, such as "nadia updated
	// INFRA-5 6 times and commented twice".
	Summary string `json:"summary" yaml:"summary"`
}
