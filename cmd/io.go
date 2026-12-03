// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/heliopsy/tix/internal/config"
	"github.com/heliopsy/tix/internal/connect"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/output"
	"github.com/heliopsy/tix/internal/serving"
	"github.com/spf13/cobra"
)

// StdinMarker is the argument that means "read this from standard input".
const StdinMarker = "-"

// formatName returns the effective output format for this invocation.
func (g *globals) formatName() string {
	if g.format != "" {
		return g.format
	}
	if g.resolved != nil {
		if f := g.resolved.Config.Output.Format; f != "" {
			return f
		}
	}
	return output.FormatTable
}

// configTimeStyle is the deployment's own style, from output.time_format and
// output.timezone alone. A server hands it to the browser and SSH surfaces as
// the global level, under each tenant's and each person's choice. Configuration
// is validated at load, so a bad value cannot reach here; a zero style is
// still the fallback rather than a panic, because rendering a timestamp in the
// wrong layout is a far smaller failure than refusing to print a task list.
func (g *globals) configTimeStyle() output.TimeStyle { return serving.TimeStyle(g.resolved) }

// timeStyle resolves how an instant is shown to the person running this
// command: a format or zone set on this machine (a flag, TIX_OUTPUT_* or the
// configuration file) wins, field by field; otherwise their own choice, their
// tenant's, then the deployment's, read once from the connection. Without a
// connection, or from a server too old to answer, it is this machine's
// configuration alone.
func (g *globals) timeStyle() output.TimeStyle {
	if g.personStyle != nil {
		return *g.personStyle
	}
	base := g.configTimeStyle()
	if g.conn == nil || g.resolved == nil {
		return base
	}
	style := base
	if settings, err := g.conn.Service.GetTimeSettings(g.conn.Context(context.Background())); err == nil {
		format, zone := settings.Effective.TimeFormat, settings.Effective.Timezone
		if g.resolved.Source(keyOutputTimeFormat) != config.LayerDefault {
			format = g.resolved.Config.Output.TimeFormat
		}
		if g.resolved.Source(keyOutputTimezone) != config.LayerDefault {
			zone = g.resolved.Config.Output.Timezone
		}
		if resolved, err := output.NewTimeStyle(format, zone); err == nil {
			style = resolved
		}
	}
	g.personStyle = &style
	return style
}

// Configuration keys of the two date preferences this machine can set for
// itself.
const (
	keyOutputTimeFormat = "output.time_format"
	keyOutputTimezone   = "output.timezone"
)

// render writes one result to standard output in the selected format.
func (g *globals) render(cmd *cobra.Command, data any) error {
	style := output.TimeStyle{}
	if g.formatName() == output.FormatTable {
		style = g.timeStyle()
	}
	return output.NewWithStyle(g.formatName(), g.colorMode(), style).Format(cmd.OutOrStdout(), data)
}

// resolveActorNames looks up each distinct actor a list names. An actor that
// no longer resolves is left out, and the column falls back to the identifier
// rather than the row vanishing or claiming a name it cannot support.
func resolveActorNames(ctx context.Context, svc core.Service, tasks []core.Task) map[string]string {
	names := map[string]string{}
	for _, t := range tasks {
		for _, id := range []string{t.AssigneeActorID, t.ClaimedByActorID} {
			if id == "" {
				continue
			}
			if _, done := names[id]; done {
				continue
			}
			names[id] = ""
			actor, err := svc.GetActor(ctx, id)
			if err != nil || actor.Handle == "" {
				continue
			}
			names[id] = actor.Handle
		}
	}
	return names
}

// stream returns a writer that emits records as they are produced.
func (g *globals) stream(cmd *cobra.Command) output.Stream {
	return output.NewStreamWithStyle(g.formatName(), cmd.OutOrStdout(), g.colorMode(), g.timeStyle())
}

// diag writes a diagnostic to standard error unless quiet was requested.
func (g *globals) diag(cmd *cobra.Command, format string, args ...any) {
	if g.quiet {
		return
	}
	errw := cmd.ErrOrStderr()
	line := output.NewPainter(g.colorMode(), errw).Muted(fmt.Sprintf(format, args...))
	_, _ = fmt.Fprintln(errw, line)
}

// exactArgs accepts precisely n positional arguments.
func exactArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) != n {
			return usagef(cmd, "%s takes %d argument(s), got %d", cmd.CommandPath(), n, len(args))
		}
		return nil
	}
}

// minArgs accepts n or more positional arguments.
func minArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) < n {
			return usagef(cmd, "%s takes at least %d argument(s), got %d", cmd.CommandPath(), n, len(args))
		}
		return nil
	}
}

// rangeArgs accepts between min and max positional arguments.
func rangeArgs(minN, maxN int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) < minN || len(args) > maxN {
			return usagef(cmd, "%s takes between %d and %d arguments, got %d",
				cmd.CommandPath(), minN, maxN, len(args))
		}
		return nil
	}
}

// noArgs rejects any positional argument.
func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return usagef(cmd, "%s takes no arguments", cmd.CommandPath())
	}
	return nil
}

// readAll reads every byte of r.
func readAll(r io.Reader) (string, error) {
	b, err := io.ReadAll(r)
	if e := (*core.Error)(nil); errors.As(err, &e) {
		return "", err
	}
	if err != nil {
		return "", core.Internal("reading standard input").Wrap(err)
	}
	return string(b), nil
}

// body returns value, or the contents of standard input when value is "-".
func body(cmd *cobra.Command, value string) (string, error) {
	if value != StdinMarker {
		return value, nil
	}
	return readAll(cmd.InOrStdin())
}

// passwordArg returns value, or what standard input holds when value is "-",
// less one trailing newline. Empty input is refused rather than sent on as a
// password nobody typed.
func passwordArg(cmd *cobra.Command, value string) (string, error) {
	if value != StdinMarker {
		return value, nil
	}
	read, err := readAll(cmd.InOrStdin())
	if err != nil {
		return "", err
	}
	read = strings.TrimSuffix(strings.TrimSuffix(read, "\n"), "\r")
	if read == "" {
		return "", usagef(cmd, "--password -: standard input held no password")
	}
	return read, nil
}

// readRefs parses positional task references, expanding "-" from standard input.
func readRefs(cmd *cobra.Command, args []string) ([]core.TaskRef, error) {
	raw := make([]string, 0, len(args))
	for _, arg := range args {
		if arg != StdinMarker {
			raw = append(raw, arg)
			continue
		}
		lines, err := scanRefs(cmd.InOrStdin())
		if err != nil {
			return nil, err
		}
		raw = append(raw, lines...)
	}
	if len(raw) == 0 {
		return nil, core.Invalid("no task references were supplied")
	}
	refs := make([]core.TaskRef, 0, len(raw))
	for _, token := range raw {
		ref, err := core.ParseTaskRef(token)
		if err != nil {
			return nil, err
		}
		refs = append(refs, ref)
	}
	return refs, nil
}

// scanRefs reads whitespace-separated references from r.
func scanRefs(r io.Reader) ([]string, error) {
	var out []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		out = append(out, strings.Fields(scanner.Text())...)
	}
	if err := scanner.Err(); err != nil {
		return nil, core.Internal("reading references from standard input").Wrap(err)
	}
	return out, nil
}

// outcome is one reference's result in a bulk operation.
type outcome struct {
	Ref    string `json:"ref" yaml:"ref"`
	Status string `json:"status" yaml:"status"`
	Code   string `json:"code,omitempty" yaml:"code,omitempty"`
	Error  string `json:"error,omitempty" yaml:"error,omitempty"`
}

// taskOutcome is an outcome whose subject is a task, so a table shows its ref
// upper case while the JSON keeps the stored one. Copy names the new task a
// bulk copy created.
type taskOutcome struct {
	Ref    string `json:"ref" yaml:"ref" show:"ref"`
	Status string `json:"status" yaml:"status"`
	Code   string `json:"code,omitempty" yaml:"code,omitempty"`
	Error  string `json:"error,omitempty" yaml:"error,omitempty"`
	Copy   string `json:"copy,omitempty" yaml:"copy,omitempty" show:"ref"`
	Moved  string `json:"moved,omitempty" yaml:"moved,omitempty" show:"ref"`
	// OpenDependencies is what a move to done left the task still waiting on.
	OpenDependencies []core.OpenDependency `json:"open_dependencies,omitempty" yaml:"open_dependencies,omitempty" table:"-"`
}

// Bulk outcome statuses.
const (
	statusOK      = "ok"
	statusFailed  = "failed"
	statusPlanned = "planned"
)

// bulk applies fn to every reference, reports each outcome and fails if any did.
func (g *globals) bulk(cmd *cobra.Command, refs []core.TaskRef, fn func(core.TaskRef) error) error {
	return g.bulkMoves(cmd, refs, func(ref core.TaskRef) (string, error) { return "", fn(ref) })
}

// bulkMoves is bulk for an action that gives each task a new reference, which
// its outcome names.
func (g *globals) bulkMoves(cmd *cobra.Command, refs []core.TaskRef, fn func(core.TaskRef) (string, error)) error {
	return g.bulkOutcomes(cmd, refs, func(ref core.TaskRef) (taskOutcome, error) {
		moved, err := fn(ref)
		return taskOutcome{Moved: moved}, err
	})
}

// bulkOutcomes is bulk for an action whose outcome carries more than whether
// it landed: fn fills in what is particular to the action.
func (g *globals) bulkOutcomes(cmd *cobra.Command, refs []core.TaskRef, fn func(core.TaskRef) (taskOutcome, error)) error {
	results := make([]taskOutcome, 0, len(refs))
	var failure error
	for _, ref := range refs {
		row, err := fn(ref)
		if err == nil {
			row.Ref, row.Status = ref.String(), statusOK
			results = append(results, row)
			continue
		}
		results = append(results, taskOutcome{
			Ref:    ref.String(),
			Status: statusFailed,
			Code:   string(core.KindOf(err)),
			Error:  err.Error(),
		})
		if failure == nil {
			failure = err
		}
	}
	if err := g.render(cmd, results); err != nil {
		return err
	}
	return failure
}

// warnStillWaits says on standard error, unless quiet, that a task a move
// just finished still waits on open work. The move stands either way.
func (g *globals) warnStillWaits(cmd *cobra.Command, task *core.Task) {
	if task == nil {
		return
	}
	if sentence := task.StillWaitsOn(); sentence != "" {
		g.diag(cmd, "%s", sentence)
	}
}

// plan describes what a dry run would have done.
type plan struct {
	Action string         `json:"action" yaml:"action"`
	Target string         `json:"target,omitempty" yaml:"target,omitempty"`
	Status string         `json:"status" yaml:"status"`
	Code   string         `json:"code,omitempty" yaml:"code,omitempty"`
	Error  string         `json:"error,omitempty" yaml:"error,omitempty"`
	Detail map[string]any `json:"detail,omitempty" yaml:"detail,omitempty"`
	DryRun bool           `json:"dry_run" yaml:"dry_run"`
}

// newPlan builds a dry-run report entry.
func newPlan(action, target string, detail map[string]any) plan {
	return plan{Action: action, Target: target, Status: statusPlanned, Detail: detail, DryRun: true}
}

// dryBulk checks every reference resolves and reports the change it would make.
func (g *globals) dryBulk(cmd *cobra.Command, conn *connect.Conn, ctx context.Context,
	refs []core.TaskRef, action string, detail map[string]any,
) error {
	return g.dryEach(cmd, refs, action, detail, func(ref core.TaskRef) error {
		_, err := conn.Service.GetTask(ctx, ref)
		return err
	})
}

// dryEach reports the change each reference would get, failing the ones check
// refuses with the error the real call would give.
func (g *globals) dryEach(cmd *cobra.Command, refs []core.TaskRef, action string, detail map[string]any,
	check func(core.TaskRef) error,
) error {
	plans := make([]plan, 0, len(refs))
	var failure error
	for _, ref := range refs {
		entry := newPlan(action, ref.String(), detail)
		if err := check(ref); err != nil {
			entry.Status, entry.Code, entry.Error = statusFailed, string(core.KindOf(err)), err.Error()
			if failure == nil {
				failure = err
			}
		}
		plans = append(plans, entry)
	}
	if err := g.render(cmd, plans); err != nil {
		return err
	}
	return failure
}

// listWriter emits records as they are produced. Only the table format is
// buffered, because a table cannot size its columns until it has every row.
type listWriter[T any] struct {
	g      *globals
	cmd    *cobra.Command
	stream output.Stream
	rows   []T

	// names labels the actors the buffered rows refer to. It is resolved at
	// close, when every row is in hand, so one lookup covers a whole listing
	// however many rows mention the same person.
	names func([]T) map[string]string
}

// csvAnnotation marks the one command whose records have a CSV column set.
const csvAnnotation = "tix.csv"

// newList returns a writer for a listing of T.
func newList[T any](g *globals, cmd *cobra.Command) *listWriter[T] {
	l := &listWriter[T]{g: g, cmd: cmd}
	if format := g.formatName(); format != output.FormatTable && format != output.FormatCSV {
		l.stream = g.stream(cmd)
	}
	return l
}

// Write emits one record.
func (l *listWriter[T]) Write(record T) error {
	if l.stream != nil {
		return l.stream.Write(record)
	}
	l.rows = append(l.rows, record)
	return nil
}

// Close finishes the listing.
func (l *listWriter[T]) Close() error {
	if l.stream != nil {
		return l.stream.Close()
	}
	if l.names != nil {
		return output.NewWithNames(l.g.formatName(), l.g.colorMode(), l.g.timeStyle(), l.names(l.rows)).
			Format(l.cmd.OutOrStdout(), l.rows)
	}
	return l.g.render(l.cmd, l.rows)
}

// fail abandons the listing and returns the original error.
//
// It deliberately does not close the stream. Closing finishes the document,
// and a finished document is an answer: a failed `task ls -o json` used to put
// "[]" on standard output beside its error on standard error, so a pipeline
// reading only stdout, which is the usual shape of one, read a valid empty
// array and concluded there were no tasks.
//
// A listing that fails part way through cannot unsend what it already wrote.
// The JSON array is left unterminated on purpose, so a consumer parsing stdout
// gets a syntax error rather than a short array it would believe. NDJSON and
// YAML are record-oriented and have no terminator to withhold; every line
// already written is true on its own, and the exit status carries the rest.
func (*listWriter[T]) fail(err error) error { return err }
