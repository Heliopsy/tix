// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/heliopsy/tix/internal/config"
	"github.com/heliopsy/tix/internal/connect"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/query"
	"github.com/heliopsy/tix/internal/storeloc"
	"github.com/spf13/cobra"
)

// check is one doctor finding.
type check struct {
	Name   string `json:"name" yaml:"name"`
	Status string `json:"status" yaml:"status"`
	Detail string `json:"detail,omitempty" yaml:"detail,omitempty"`
}

// Doctor check statuses.
const (
	checkOK   = "ok"
	checkWarn = "warn"
	checkFail = "fail"
)

// newDoctorCmd builds the doctor command.
func newDoctorCmd(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:     "doctor",
		Short:   "Diagnose the local installation",
		Long:    "Report the configuration in use, the resolved target and the state of the store.\n\nExit codes: 1 a check failed.",
		Example: "  tix doctor\n  tix doctor -o json",
		GroupID: "setup",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			checks := []check{{Name: "version", Status: checkOK, Detail: versionInfo().Version}}
			resolved, err := g.resolve()
			if err != nil {
				checks = append(checks, check{Name: "configuration", Status: checkFail, Detail: err.Error()})
				return g.reportChecks(cmd, checks)
			}
			checks = append(checks, check{Name: "configuration", Status: checkOK, Detail: configFileDetail(resolved.ConfigFile)})

			conn, ctx, err := g.dial(cmd)
			if err != nil {
				checks = append(checks, check{Name: "target", Status: checkFail, Detail: err.Error()})
				return g.reportChecks(cmd, checks)
			}
			checks = append(checks,
				check{Name: "target", Status: checkOK, Detail: conn.Info.Target.Describe()},
				check{Name: "schema", Status: checkOK, Detail: schemaDetail(conn.Info.SchemaVersion)})
			checks = append(checks, storageLocationChecks(conn, resolved.Config.Database.AllowNetworkFS || g.allowNetworkFS)...)

			actor, err := conn.Service.WhoAmI(ctx)
			if err != nil {
				checks = append(checks, check{Name: "identity", Status: checkFail, Detail: err.Error()})
				return g.reportChecks(cmd, checks)
			}
			checks = append(checks, check{Name: "identity", Status: checkOK, Detail: actor.Handle})
			report, err := conn.Service.Status(ctx)
			checks = append(checks, secondFactorChecks(report, err)...)
			checks = append(checks, numberingCheck(report, err))
			return g.reportChecks(cmd, checks)
		},
	}
}

// reportChecks renders the findings and fails when any check did.
func (g *globals) reportChecks(cmd *cobra.Command, checks []check) error {
	if err := g.render(cmd, checks); err != nil {
		return err
	}
	for _, c := range checks {
		if c.Status == checkFail {
			return core.Internal("%s check failed: %s", c.Name, c.Detail)
		}
	}
	return nil
}

// configFileDetail describes where configuration was read from.
func configFileDetail(path string) string {
	if path == "" {
		return "no configuration file; using defaults"
	}
	return path
}

// storageLocationChecks reports where the database file lives: whether it
// sits on a network filesystem, whether its directory looks managed by a
// sync tool, and whether a sync tool has already left conflicted copies
// beside it. It only applies to a local SQLite target; a remote or
// PostgreSQL target reports each check as not applicable.
func storageLocationChecks(conn *connect.Conn, allowNetworkFS bool) []check {
	target := conn.Info.Target
	if target.Mode != connect.ModeLocal || target.Engine != connect.EngineSQLite {
		na := "not applicable to a " + string(target.Mode) + " " + string(target.Engine) + " target"
		return []check{
			{Name: "network-filesystem", Status: checkOK, Detail: na},
			{Name: "sync-directory", Status: checkOK, Detail: na},
			{Name: "conflict-files", Status: checkOK, Detail: na},
		}
	}

	checks := []check{networkFilesystemCheck(target.Path, allowNetworkFS)}

	if finding, ok := storeloc.CollectSyncEvidence(target.Path); ok {
		checks = append(checks, check{
			Name:   "sync-directory",
			Status: checkWarn,
			Detail: syncFindingDetail(finding),
		})
	} else {
		checks = append(checks, check{Name: "sync-directory", Status: checkOK, Detail: "no sync tool markers found above the database"})
	}

	conflicts, err := storeloc.CollectConflictFiles(target.Path)
	switch {
	case err != nil:
		checks = append(checks, check{Name: "conflict-files", Status: checkWarn, Detail: "could not list the database directory: " + err.Error()})
	case len(conflicts) > 0:
		checks = append(checks, check{Name: "conflict-files", Status: checkWarn, Detail: conflictFilesDetail(conflicts)})
	default:
		checks = append(checks, check{Name: "conflict-files", Status: checkOK, Detail: "no conflicted copies found beside the database"})
	}

	return checks
}

// networkFilesystemCheck reports the filesystem holding path. It never fails
// here: a network filesystem that is not overridden already stopped the
// database from opening, so by the time doctor runs, this reports what was
// found rather than deciding anything.
func networkFilesystemCheck(path string, allowNetworkFS bool) check {
	dec := storeloc.CheckNetworkFS(path, allowNetworkFS)
	switch {
	case !dec.Detected:
		return check{Name: "network-filesystem", Status: checkWarn, Detail: "could not determine the filesystem type for " + path}
	case dec.Overridden:
		return check{Name: "network-filesystem", Status: checkWarn,
			Detail: path + " is on " + dec.Kind.String() + "; refusal was overridden, which risks corruption"}
	default:
		return check{Name: "network-filesystem", Status: checkOK, Detail: "local disk"}
	}
}

// syncFindingDetail renders a sync-directory finding, naming both risks: not
// only corruption, but a sync tool silently keeping only one side's writes.
func syncFindingDetail(f storeloc.SyncFinding) string {
	basis := "the marker " + f.Marker
	if !f.Strong {
		basis = "its directory name"
	}
	return string(f.Tool) + " appears to manage " + f.Dir + " (" + basis + "); syncing a SQLite database risks corruption, and more likely " +
		"loses one machine's writes silently when the sync tool picks a winner"
}

// conflictFilesDetail renders the conflicted copies a sync tool already left
// beside the database.
func conflictFilesDetail(conflicts []storeloc.ConflictFile) string {
	names := make([]string, len(conflicts))
	for i, c := range conflicts {
		names[i] = c.Name + " (" + string(c.Tool) + ")"
	}
	return "found " + strings.Join(names, ", ") + "; this means a sync tool already diverged and dropped one side's writes"
}

// schemaDetail renders a schema version for a doctor finding.
func schemaDetail(version int) string {
	if version == 0 {
		return "not applicable"
	}
	return "version " + itoa(version)
}

// newPruneCmd builds the prune command.
func newPruneCmd(g *globals) *cobra.Command {
	var limit int
	var dryRun bool
	cmd := &cobra.Command{
		Use:     "prune",
		Short:   "Remove history past its retention window",
		Long:    "Delete events, audit entries and webhook deliveries older than the retention policy.\n\nExit codes: 5 permission denied.",
		Example: "  tix prune --dry-run\n  tix prune --limit 1000",
		GroupID: "admin",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			result, err := conn.Service.Prune(ctx, core.PruneInput{DryRun: dryRun, Limit: limit})
			if err != nil {
				return err
			}
			return g.render(cmd, result)
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 0, "maximum rows to remove, zero for the default")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "report what would be removed without writing")
	return cmd
}

// newAuditCmd builds the audit command group.
func newAuditCmd(g *globals) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "audit",
		Short:   "Read the audit log",
		GroupID: "admin",
		Args:    noArgs,
		RunE:    helpRunner,
	}
	cmd.AddCommand(auditLsCmd(g), auditFacetsCmd(g))
	return cmd
}

func auditLsCmd(g *globals) *cobra.Command {
	var subjectID, since, until, cursor, expr string
	var subjectTypes, actors, actions, vias, tokens, projects, tasks []string
	var limit int
	var display, fold bool
	cmd := &cobra.Command{
		Use:     "ls",
		Aliases: []string{"list"},
		Short:   "List audit entries",
		Long: "List audit entries, newest first, streamed as they are read.\n\n" +
			"--filter takes the same expression the activity screen and GET /api/v1/audit?filter= take: " +
			strings.Join(query.ActivityKeys, ", ") + ". " + query.ActivitySyntaxHint() + ".\n" +
			"The server answers the whole filter, so every page is full and --cursor carries on where it stopped. " +
			"A filter and the flags above it both apply, so a filter never widens what a flag selected.\n\n" +
			"Exit codes: 2 unreadable filter, 3 unknown project, task or actor, 5 permission denied.",
		Example: "  tix audit ls --subject-type task -o ndjson\n" +
			"  tix audit ls --task infra-5\n" +
			"  tix audit ls --project infra --via ssh --via mcp\n" +
			"  tix audit ls --token ci-agent\n" +
			"  tix audit ls --filter \"kind:task source:web -action:task.delete\"\n" +
			"  tix audit ls --filter \"action:task.* -actor:me since:7d\"\n" +
			"  tix audit ls --display -o json",
		Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			from, err := parseTime(since)
			if err != nil {
				return err
			}
			to, err := parseTime(until)
			if err != nil {
				return err
			}
			if _, err := query.ParseActivity(expr); err != nil {
				return err
			}
			channels := make([]core.ViaKind, 0, len(vias))
			for _, v := range vias {
				kind, err := query.ParseVia(v)
				if err != nil {
					return err
				}
				channels = append(channels, kind)
			}
			size, err := g.pageSize(cmd, limit)
			if err != nil {
				return err
			}
			filter := core.AuditFilter{
				Expr: expr, SubjectTypes: subjectTypes, SubjectID: subjectID,
				ActorIDs: actors, Actions: actions, Vias: channels, Tokens: tokens,
				ProjectIDs: projects, TaskIDs: tasks, Since: from, Until: to, Display: display, Fold: fold,
				Page: core.Page{Limit: size, Cursor: cursor},
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			return g.listAudit(ctx, cmd, conn.Service.ListAudit, filter)
		},
	}
	f := cmd.Flags()
	f.StringSliceVar(&subjectTypes, "subject-type", nil, "restrict to subject types, such as task or comment, repeatable")
	f.StringVar(&subjectID, "subject-id", "", "restrict to a subject identifier")
	f.StringSliceVar(&projects, "project", nil, "restrict to projects, by key or id, repeatable")
	f.StringSliceVar(&tasks, "task", nil, "everything about a task and its comments and artifacts, by ref or id, repeatable")
	f.StringSliceVar(&actors, "actor", nil, "restrict to actors, by id, handle or me, repeatable")
	f.StringSliceVar(&actions, "action", nil, "restrict to actions, task.* for a prefix, repeatable")
	f.StringSliceVar(&vias, "via", nil, "restrict to access channels, such as ssh or mcp, repeatable")
	f.StringSliceVar(&tokens, "token", nil, "restrict to changes made with the API token of this name, repeatable")
	f.StringVar(&since, "since", "", "only entries at or after this time")
	f.StringVar(&until, "until", "", "only entries at or before this time")
	f.StringVar(&expr, "filter", "", "activity filter expression, such as \"kind:task source:web\"")
	f.BoolVar(&display, "display", false, "add how each entry reads: summary, subject, project and actor")
	f.BoolVar(&fold, "fold", false, "mark runs of back-to-back work under display.run, as Activity folds them; implies --display")
	f.StringVar(&cursor, "cursor", "", "continue from a previous page")
	f.IntVar(&limit, "limit", config.DefaultPageSize, "maximum records to return")
	_ = cmd.RegisterFlagCompletionFunc("subject-type", fixedCompletion(core.AuditKindTypes()))
	_ = cmd.RegisterFlagCompletionFunc("via", fixedCompletion(viaNames()))
	return cmd
}

func auditFacetsCmd(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:   "facets",
		Short: "List what the audit log can be filtered by",
		Long: "List every subject kind with its label and actions, the access channels and surfaces, " +
			"and the API token names and actors found in the part of the audit log you can read.\n\n" +
			"Exit codes: 5 permission denied.",
		Example: "  tix audit facets -o json",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			facets, err := conn.Service.AuditFacets(ctx)
			if err != nil {
				return err
			}
			return g.render(cmd, facets)
		},
	}
}

// viaNames are the access channels completion offers.
func viaNames() []string {
	out := make([]string, len(core.ViaKinds))
	for i, k := range core.ViaKinds {
		out[i] = string(k)
	}
	return out
}

// auditLister is the listing call listAudit reads a page from.
type auditLister func(context.Context, core.AuditFilter) ([]core.AuditEntry, string, error)

// listAudit writes one page of the entries the filter selects. The server
// answers the whole filter, so the page is as full as the limit allows and
// its cursor resumes after its last entry.
func (g *globals) listAudit(ctx context.Context, cmd *cobra.Command, list auditLister, filter core.AuditFilter) error {
	out := newList[core.AuditEntry](g, cmd)
	entries, next, err := list(ctx, filter)
	if err != nil {
		return out.fail(err)
	}
	for _, e := range entries {
		if err := out.Write(e); err != nil {
			return out.fail(err)
		}
	}
	if next != "" {
		g.diag(cmd, "more results available; next cursor %s", next)
	}
	return out.Close()
}

// newWebhookCmd builds the webhook command group.
func newWebhookCmd(g *globals) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "webhook",
		Short:   "Manage outgoing webhooks",
		GroupID: "admin",
		Args:    noArgs,
		RunE:    helpRunner,
	}
	cmd.AddCommand(webhookPutCmd(g), webhookLsCmd(g), webhookRmCmd(g),
		webhookDeliveriesCmd(g), webhookRedeliverCmd(g), webhookPingCmd(g))
	return cmd
}

func webhookPutCmd(g *globals) *cobra.Command {
	var id, secret, owner string
	var events []string
	var inactive, dryRun bool
	cmd := &cobra.Command{
		Use:   "put URL",
		Short: "Register or update a delivery endpoint",
		Long: "Register a webhook endpoint, or update one by passing --id.\n\n" +
			"An endpoint is sent the task events its owner may see, and you own one you register. " +
			"--owner makes another member its owner. While the tenant has task access levels on, an " +
			"endpoint registered before owners were recorded is sent events about public tasks only, " +
			"until it is given one; see docs/access-levels.md.\n\n" +
			"Exit codes: 2 invalid url, 3 unknown owner, 5 permission denied.",
		Example: "  tix webhook put https://hooks.example.com/tix --event task.*",
		Args:    exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			in := core.WebhookInput{
				ID: id, URL: args[0], Secret: secret,
				EventTypes: events, Active: !inactive, Owner: owner,
			}
			if err := in.Validate(); err != nil {
				return err
			}
			if dryRun {
				return g.render(cmd, newPlan("webhook.put", in.URL, nil))
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			endpoint, err := conn.Service.PutWebhook(ctx, in)
			if err != nil {
				return err
			}
			return g.render(cmd, endpoint)
		},
	}
	f := cmd.Flags()
	f.StringVar(&id, "id", "", "identifier of the endpoint to update")
	f.StringVar(&secret, "secret", "", "signing secret")
	f.StringSliceVar(&events, "event", nil, "event type to deliver, repeatable")
	f.BoolVar(&inactive, "inactive", false, "register the endpoint without enabling it")
	f.StringVar(&owner, "owner", "", "member, by handle or id, whose sight decides which task events it is sent")
	f.BoolVar(&dryRun, "dry-run", false, "report what would change without writing")
	return cmd
}

func webhookLsCmd(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:     "ls",
		Aliases: []string{"list"},
		Short:   "List delivery endpoints",
		Long:    "List registered webhook endpoints.\n\nExit codes: 5 permission denied.",
		Example: "  tix webhook ls",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			endpoints, err := conn.Service.ListWebhooks(ctx)
			if err != nil {
				return err
			}
			return g.render(cmd, endpoints)
		},
	}
}

func webhookRmCmd(g *globals) *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:     "rm ID",
		Aliases: []string{"delete"},
		Short:   "Remove a delivery endpoint",
		Long:    "Remove a webhook endpoint.\n\nExit codes: 3 unknown endpoint.",
		Example: "  tix webhook rm 01J000000000000000000A",
		Args:    exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRun {
				return g.render(cmd, newPlan("webhook.delete", args[0], nil))
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			if err := conn.Service.DeleteWebhook(ctx, args[0]); err != nil {
				return err
			}
			return g.render(cmd, outcome{Ref: args[0], Status: statusOK})
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "report what would be removed without writing")
	return cmd
}

func webhookDeliveriesCmd(g *globals) *cobra.Command {
	var endpoint string
	var statuses []string
	var limit int
	var cursor string
	cmd := &cobra.Command{
		Use:     "deliveries",
		Short:   "List delivery attempts",
		Long:    "List webhook deliveries and their status.\n\nExit codes: 5 permission denied.",
		Example: "  tix webhook deliveries --status failed",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			size, err := g.pageSize(cmd, limit)
			if err != nil {
				return err
			}
			filter := core.DeliveryFilter{
				EndpointID: endpoint,
				Statuses:   deliveryStatuses(statuses),
				Page:       core.Page{Limit: size, Cursor: cursor},
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			deliveries, next, err := conn.Service.ListDeliveries(ctx, filter)
			if err != nil {
				return err
			}
			if next != "" {
				g.diag(cmd, "more results available; next cursor %s", next)
			}
			return g.render(cmd, deliveries)
		},
	}
	cmd.Flags().StringVar(&endpoint, "endpoint", "", "restrict to one endpoint")
	cmd.Flags().StringSliceVar(&statuses, "status", nil, "restrict to delivery statuses")
	cmd.Flags().IntVar(&limit, "limit", config.DefaultPageSize, "maximum records to return")
	cmd.Flags().StringVar(&cursor, "cursor", "", "continue from a previous page")
	return cmd
}

func webhookRedeliverCmd(g *globals) *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:     "redeliver ID",
		Short:   "Queue a delivery for another attempt",
		Long:    "Queue a previously failed delivery for another attempt.\n\nExit codes: 3 unknown delivery.",
		Example: "  tix webhook redeliver 01J000000000000000000A",
		Args:    exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRun {
				return g.render(cmd, newPlan("webhook.redeliver", args[0], nil))
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			if err := conn.Service.RedeliverWebhook(ctx, args[0]); err != nil {
				return err
			}
			return g.render(cmd, outcome{Ref: args[0], Status: statusOK})
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "report what would be queued without writing")
	return cmd
}

func webhookPingCmd(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:   "ping ID",
		Short: "Send a test delivery to one endpoint",
		Long: "Queue a signed webhook.ping event to one active endpoint, whatever its event filter, and " +
			"print the delivery. When this process delivers inline the attempt has already been made; " +
			"otherwise the server sends it on its next pass. The delivery shows in tix webhook deliveries " +
			"and can be redelivered.\n\nExit codes: 3 unknown endpoint, 5 permission denied, " +
			"6 endpoint inactive or delivery turned off.",
		Example: "  tix webhook ping 01J000000000000000000A",
		Args:    exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			d, err := conn.Service.PingWebhook(ctx, args[0])
			if err != nil {
				return err
			}
			return g.render(cmd, d)
		},
	}
}

// deliveryStatuses converts flag values to delivery statuses.
func deliveryStatuses(values []string) []core.DeliveryStatus {
	out := make([]core.DeliveryStatus, 0, len(values))
	for _, v := range values {
		out = append(out, core.DeliveryStatus(v))
	}
	return out
}

// numberingCheck reports the projects whose task number counter is behind
// the numbers their tasks hold. Creating a task there still works, because
// the next number steps past the highest one held, so this warns rather than
// fails.
func numberingCheck(report *core.StatusReport, err error) check {
	const name = "task-numbering"
	if err != nil {
		return check{Name: name, Status: checkOK, Detail: "not visible to this account: " + err.Error()}
	}
	behind := report.Work.NumberingBehind
	if len(behind) == 0 {
		return check{Name: name, Status: checkOK, Detail: "every project's counter is at or above its highest task number"}
	}
	parts := make([]string, len(behind))
	for i, b := range behind {
		parts[i] = fmt.Sprintf("%s counter %d, highest task %d", b.Project, b.Counter, b.Highest)
	}
	return check{Name: name, Status: checkWarn, Detail: "project counters behind their tasks: " + strings.Join(parts, "; ") +
		"; the next task created in each still steps past the highest number"}
}

// secondFactorChecks reports the state of TOTP: whether a key is configured,
// how many enrolments depend on it, and whether this tenant is one restart
// away from having nobody able to sign in.
//
// It reads the status report rather than a diagnostic of its own, so there is
// one place the facts come from and doctor cannot drift from what `tix status`
// says.
func secondFactorChecks(report *core.StatusReport, err error) []check {
	if err != nil {
		// Not a failure of the installation. A reader without server:read
		// cannot see this, and doctor is useful to them for everything else.
		return []check{{Name: "second-factor", Status: checkOK, Detail: "not visible to this account: " + err.Error()}}
	}
	f := report.SecondFactor

	out := []check{secondFactorKeyCheck(f)}
	switch {
	case f.LockedOutRisk():
		out = append(out, check{Name: "second-factor-lockout", Status: checkWarn, Detail: fmt.Sprintf(
			"tenant %q requires a second factor on every surface and %s hold one; "+
				"one lost device and its recovery codes leaves nobody able to sign in",
			f.TenantKey, plural(f.EnrolledAdmins, "administrator"))})
	case f.RequiresAnywhere():
		out = append(out, check{Name: "second-factor-lockout", Status: checkOK, Detail: fmt.Sprintf(
			"tenant %q requires a second factor on %s; %d of %s enrolled",
			f.TenantKey, requiredSurfaces(f), f.EnrolledAdmins, plural(f.Admins, "administrator"))})
	default:
		out = append(out, check{Name: "second-factor-lockout", Status: checkOK, Detail: fmt.Sprintf(
			"tenant %q requires a second factor nowhere", f.TenantKey)})
	}
	return out
}

// secondFactorKeyCheck reports the sealing key and what depends on it.
func secondFactorKeyCheck(f core.TOTPReport) check {
	switch {
	case f.Unrecoverable:
		return check{Name: "second-factor-key", Status: checkFail, Detail: fmt.Sprintf(
			"no key is configured and %s already enrolled; those secrets cannot be opened, "+
				"so each one has to be cleared and enrolled again. API tokens are exempt from the second factor",
			plural(f.Enrolments, "account"))}
	case !f.KeyConfigured:
		return check{Name: "second-factor-key", Status: checkOK, Detail: "no key configured, so enrolment is refused; " +
			"set auth.totp_key (TIX_AUTH_TOTP_KEY) to a 32 byte base64 value to allow it"}
	default:
		return check{Name: "second-factor-key", Status: checkOK, Detail: fmt.Sprintf(
			"key configured; %s enrolled. Losing the key means re-enrolment for every one of them. "+
				"API tokens are exempt from the second factor", plural(f.Enrolments, "account"))}
	}
}

// requiredSurfaces names the surfaces a tenant demands a factor on.
func requiredSurfaces(f core.TOTPReport) string {
	if f.Policy == core.MFAPolicyRequired {
		return "every surface under its policy, which also refuses tokens minted for a person without one " +
			"(agent tokens are exempt)"
	}
	var on []string
	if f.RequireWeb {
		on = append(on, "the browser")
	}
	if f.RequireCLI {
		on = append(on, "tix login")
	}
	if f.RequireSSH {
		on = append(on, "ssh")
	}
	return strings.Join(on, ", ")
}
