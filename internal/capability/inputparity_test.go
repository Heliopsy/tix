// SPDX-License-Identifier: AGPL-3.0-or-later

package capability_test

import (
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// The registry proves every operation has a command. It does not prove the
// command can say everything the HTTP API can, which is how a field default
// and a transition's expected version came to be settable through the API and
// nowhere on the command line. The API decodes these inputs whole, so a field
// of one is an API field; what follows holds each field to a way of setting it
// from the command that binds the same operation.
//
// A reach is a flag ("--default"), an argument ("arg"), or a reason the field
// is set no other way, which starts with "!" and has to say why.
type inputReach struct {
	cli    string
	input  any
	fields map[string]string
}

var inputReaches = []inputReach{
	{"tix tenant create", core.CreateTenantInput{}, map[string]string{"key": "arg", "name": "arg", "admins": "--admin"}},
	{"tix global-admin grant", core.GlobalAdminInput{}, map[string]string{"email": "arg"}},
	{"tix tenant edit", core.UpdateTenantInput{}, map[string]string{
		"name": "--name", "theme": "--theme",
		"icon": "--icon", "icon_name": "--icon-name", "icon_file": "--icon-file",
		"require_totp_web": "--require-totp-web", "require_totp_cli": "--require-totp-cli",
		"require_totp_ssh": "--require-totp-ssh", "mfa_policy": "--mfa-policy", "mfa_grace": "--mfa-grace",
		"password_login": "--password-login",
		"lease_default":  "--lease-default", "lease_max": "--lease-max",
		"artifact_max_bytes": "--artifact-max-bytes", "artifact_types": "--artifact-types",
		"session_ttl": "--session-ttl", "session_idle_timeout": "--session-idle-timeout",
		"session_remember_ttl": "--session-remember-ttl",
		"trash_off":            "--trash", "time_format": "--time-format", "timezone": "--timezone",
		"role_ceilings": "--viewer-ceiling",
	}},
	{"tix domain add", core.AddDomainInput{}, map[string]string{
		"hostname": "arg", "cert_mode": "--cert-mode", "cert_path": "--cert", "key_path": "--key",
	}},
	{"tix project create", core.CreateProjectInput{}, map[string]string{
		"key": "arg", "name": "arg", "description": "--description", "workflow_key": "--workflow",
		"workflow_template": "--workflow-template",
		"color":             "--color", "icon": "--icon", "icon_name": "--icon-name", "icon_file": "--icon-file",
	}},
	{"tix workflow template apply", core.ApplyWorkflowTemplateInput{}, map[string]string{
		"as": "--as", "on_collision": "--on-collision",
	}},
	{"tix project edit", core.UpdateProjectInput{}, map[string]string{
		"key": "--key", "name": "--name", "description": "--description", "workflow_key": "--workflow",
		"color": "--color", "icon": "--icon", "icon_name": "--icon-name", "icon_file": "--icon-file",
		"lease_default": "--lease-default", "lease_max": "--lease-max", "default_level": "--default-level",
	}},
	{"tix project ls", core.ProjectFilter{}, map[string]string{
		"keys": "--key", "include_archived": "--include-archived", "page": "--cursor",
	}},
	{"tix field put", core.FieldDefInput{}, map[string]string{
		"key": "arg", "label": "--label", "type": "--type", "required": "--required",
		"enum_options": "--option", "default": "--default", "position": "--position",
	}},
	{"tix workflow put", core.WorkflowInput{}, map[string]string{
		"key": "--file", "name": "--file", "definition": "--file", "migrate": "--file",
	}},
	{"tix task add", core.CreateTaskInput{}, map[string]string{
		"project_ref": "--project", "title": "arg", "body": "--body", "status": "--status",
		"priority": "--priority", "tags": "--tag", "assignee_actor_id": "--assignee",
		"parent_ref": "--parent", "due_at": "--due", "recurrence": "--repeat",
		"custom_fields": "--field", "depends_on": "--depends-on", "lease": "--lease", "level": "--level",
	}},
	{"tix task edit", core.UpdateTaskInput{}, map[string]string{
		"title": "--title", "body": "--body", "priority": "--priority", "assignee_actor_id": "--assignee",
		"parent_ref": "--parent", "due_at": "--due", "custom_fields": "--field", "tags": "--tag",
		"recurrence": "--repeat", "lease": "--lease", "version": "--version",
	}},
	{"tix task check", core.CheckItemInput{}, map[string]string{
		"item": "arg", "version": "--version",
		"done": "!the command is the value: tix task check ticks the item and tix task uncheck clears it",
	}},
	{"tix task rm", core.DeleteTaskInput{}, map[string]string{"hard": "--hard", "cascade": "--cascade"}},
	{"tix task mv", core.TransitionInput{}, map[string]string{
		"to": "arg", "comment": "--comment", "lease_token": "--lease-token",
		"custom_fields": "--field", "version": "--version", "dry_run": "--dry-run",
	}},
	{"tix task mv", core.RouteInput{}, map[string]string{
		"route": "arg", "to": "arg", "comment": "--comment", "lease_token": "--lease-token",
		"custom_fields": "--field", "version": "--version", "dry_run": "--dry-run",
	}},
	{"tix task bulk", core.BulkTaskInput{}, map[string]string{
		"action": "arg", "refs": "arg", "to": "--to", "priority": "--priority", "tag": "--tag",
		"assignee_actor_id": "--assignee", "project_ref": "--project", "cascade": "--cascade",
	}},
	{"tix artifact put", core.ArtifactInput{}, map[string]string{
		"kind": "--kind", "name": "--name", "payload": "--payload", "content_type": "--content-type",
		"blob": "--file", "lease_token": "--lease-token",
	}},
	{"tix claim task", core.ClaimInput{}, map[string]string{
		"ttl": "--ttl", "actor_id": "--actor", "start": "--start", "start_status": "--start-status",
	}},
	{"tix claim next", core.ClaimNextInput{}, map[string]string{
		"project_refs": "--project", "tags": "--tag", "statuses": "--status", "ttl": "--ttl", "actor_id": "--actor",
		"start": "--start", "start_status": "--start-status",
	}},
	{"tix claim reclaim", core.ForceReclaimInput{}, map[string]string{"reason": "--reason"}},
	{"tix claim release", core.ReleaseInput{}, map[string]string{
		"status": "--status", "result": "--result", "comment": "--comment",
	}},
	{"tix user create", core.CreateUserInput{}, map[string]string{
		"email": "arg", "password": "--password", "display_name": "--display-name",
		"handle": "--handle", "role": "--role", "require_password_change": "--require-password-change",
	}},
	{"tix tenant user create", core.CreateUserInput{}, map[string]string{
		"email": "arg", "password": "--password", "display_name": "--display-name",
		"handle": "--handle", "role": "--role", "require_password_change": "--require-password-change",
	}},
	{"tix tenant user edit", core.UpdateUserInput{}, map[string]string{
		"display_name": "--display-name", "password": "--password", "role": "--role", "disabled": "--disabled",
		"require_password_change": "--require-password-change",
	}},
	{"tix user edit", core.UpdateUserInput{}, map[string]string{
		"display_name": "--display-name", "password": "--password", "role": "--role", "disabled": "--disabled",
		"require_password_change": "--require-password-change",
	}},
	{"tix user invite", core.CreateInviteInput{}, map[string]string{
		"email": "arg", "display_name": "--display-name", "handle": "--handle", "role": "--role",
		"expires_in": "--expires",
	}},
	{"tix user invite reissue", core.ReissueInviteInput{}, map[string]string{"expires_in": "--expires"}},
	{"tix user key add", core.EnrolSSHKeyInput{}, map[string]string{
		"actor_id": "--actor", "public_key": "--file", "label": "--label", "all_tenants": "--all-tenants",
	}},
	{"tix login", core.LoginInput{}, map[string]string{
		"email": "--email", "password": "--password", "remember": "--remember",
		"surface": "!the command line names itself; a caller choosing its surface would choose which second-factor rule applies",
		"ticket":  "!carried from the password step to the code prompt inside one tix login",
		"code":    "!prompted for, never a flag, so a live second factor stays out of shell history",
		"new_password": "!prompted for twice without echo after the password_change challenge, so it stays " +
			"out of shell history",
	}},
	{"tix token create", core.CreateTokenInput{}, map[string]string{
		"name": "arg", "actor_id": "--actor", "scopes": "--scope", "project_id": "--project", "expires_at": "--expires",
		"require_claim": "--require-claim", "ceiling": "--ceiling", "visibility": "--visibility",
	}},
	{"tix webhook put", core.WebhookInput{}, map[string]string{
		"id": "--id", "url": "arg", "secret": "--secret", "event_types": "--event", "active": "--inactive",
		"owner": "--owner",
	}},
	{"tix webhook deliveries", core.DeliveryFilter{}, map[string]string{
		"endpoint_id": "--endpoint", "statuses": "--status", "page": "--cursor",
	}},
	{"tix export", core.ExportInput{}, map[string]string{
		"project_refs": "--project", "include_artifacts": "--artifacts", "include_comments": "--comments",
	}},
	{"tix import", core.ImportInput{}, map[string]string{"mode": "--mode", "dry_run": "--dry-run"}},
	{"tix bundle export", core.BundleExportInput{}, map[string]string{
		"name": "--name", "kinds": "--kind", "workflow_keys": "--workflow", "project_refs": "--project",
		"webhook_ids": "--webhook",
	}},
	{"tix bundle import", core.BundleImportInput{}, map[string]string{
		"on_collision": "--on-collision", "preview": "--preview", "project_ref": "--project",
	}},
	{"tix sync source add", core.SyncSourceInput{}, map[string]string{
		"id": "--id", "system": "arg", "name": "arg",
		"config": "--url", "mapping_path": "--mapping",
		"mapping": "--mapping-file", "clear_mapping": "--clear-mapping",
		"token": "--token-stdin", "user": "--user", "password": "--password-stdin",
		"clear_credentials": "--clear-credentials", "check": "--check",
		"keep_settings": "!tix sync source set sends it, so an upload leaves the other settings alone",
	}},
	{"tix sync run", core.RunSyncInput{}, map[string]string{"source_id": "arg", "dry_run": "--dry-run", "full": "--full"}},
	{"tix prune", core.PruneInput{}, map[string]string{"dry_run": "--dry-run", "limit": "--limit"}},
	{"tix retention set", core.RetentionPolicy{}, map[string]string{
		"tenant_id": "!a policy belongs to the tenant the command runs against, chosen with --tenant",
		"events":    "--events", "audit_entries": "--audit", "webhook_deliveries": "--webhook-deliveries",
	}},
	{"tix stats", core.StatsInput{}, map[string]string{
		"project_ref": "--project", "window": "--window", "since": "--since", "top_actors": "--top", "oldest": "--oldest",
	}},
	{"tix audit ls", core.AuditFilter{}, map[string]string{
		"subject_type": "--subject-type", "subject_id": "--subject-id", "actor_ids": "--actor",
		"actions": "--action", "sources": "--filter", "vias": "--via", "tokens": "--token", "since": "--since", "until": "--until",
		"text": "--filter", "page": "--cursor", "subject_types": "--subject-type", "project_ids": "--project",
		"task_ids": "--task", "filter": "--filter", "exclude": "--filter", "display": "--display", "fold": "--fold",
	}},
	{"tix events", core.EventPollInput{}, map[string]string{
		"since_seq": "--since", "types": "--type", "project_ids": "--project", "limit": "--limit", "wait": "--wait",
	}},
	{"tix watch", core.EventFilter{}, map[string]string{
		"project_ids": "--project", "types": "--type", "since_seq": "--since",
	}},
}

// jsonFields lists the JSON names of a struct's fields, as the API decodes it.
func jsonFields(v any) []string {
	typ := reflect.TypeOf(v)
	out := make([]string, 0, typ.NumField())
	for i := range typ.NumField() {
		name, _, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ",")
		if name != "" && name != "-" {
			out = append(out, name)
		}
	}
	return out
}

// TestEveryAPIInputFieldIsReachableFromTheCommandLine fails when an input the
// API decodes grows a field and the command binding the same operation grows
// no way to set it, and when a recorded flag stops existing.
func TestEveryAPIInputFieldIsReachableFromTheCommandLine(t *testing.T) {
	t.Parallel()
	usage := map[string]string{}
	for _, r := range inputReaches {
		if _, done := usage[r.cli]; done {
			continue
		}
		code, out := runCLI(t, r.cli)
		if code != core.ExitOK || !strings.Contains(out, r.cli) {
			t.Fatalf("%s is not a command (exit %d)", r.cli, code)
		}
		usage[r.cli] = out
	}
	for _, r := range inputReaches {
		name := reflect.TypeOf(r.input).Name()
		declared := map[string]bool{}
		for _, field := range jsonFields(r.input) {
			declared[field] = true
			reach, ok := r.fields[field]
			switch {
			case !ok:
				t.Errorf("%s.%s is accepted by the API and %s has no way to set it", name, field, r.cli)
			case strings.HasPrefix(reach, "!"):
				if len(strings.TrimSpace(reach[1:])) < 20 {
					t.Errorf("%s.%s is exempted from %s without a reason", name, field, r.cli)
				}
			case reach == "arg":
			case !hasFlag(usage[r.cli], reach):
				t.Errorf("%s.%s is said to be set by %s %s, which has no such flag", name, field, r.cli, reach)
			}
		}
		for field := range r.fields {
			if !declared[field] {
				t.Errorf("%s has no field %q; drop it from the %s reach", name, field, r.cli)
			}
		}
	}
}

// hasFlag reports whether a help text lists a flag in its own right, so that
// --repeat is not found inside --no-repeat. pflag 1.1 prints a bool flag as
// --repeat[=true|false], so a bracket may follow the name.
func hasFlag(usage, flag string) bool {
	return regexp.MustCompile(`(?m)^\s+(-\w, )?` + regexp.QuoteMeta(flag) + `(\s|\[|$)`).MatchString(usage)
}

// TestTheReachCheckSeesAMissingFlag pins hasFlag to a real absence, so the
// guard above cannot pass by reading something wider than one flag.
func TestTheReachCheckSeesAMissingFlag(t *testing.T) {
	t.Parallel()
	_, usage := runCLI(t, "tix task edit")
	if !hasFlag(usage, "--no-repeat") || !hasFlag(usage, "--repeat") {
		t.Fatal("hasFlag misses a flag tix task edit has")
	}
	if hasFlag(usage, "--peat") || hasFlag(usage, "--hops") {
		t.Fatal("hasFlag found a flag tix task edit does not have")
	}
}
