// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"regexp"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// internalText matches what a user-facing error must never carry: a ULID,
// driver or SQL wording, an SQLSTATE code, a Go type name or a broken verb.
var internalText = regexp.MustCompile(`\b[0-9A-HJKMNP-TV-Z]{26}\b|(?i)constraint failed|unique|sqlite|\bpq:|pgx|sqlstate|\(\d{4,5}\)|\b(core|store|sql|sqlb|service)\.[A-Z]\w*|%!`)

// leaksInternals fails the test when err is nil or its message carries
// anything internalText matches.
func leaksInternals(t *testing.T, what string, err error) {
	t.Helper()
	if err == nil {
		t.Errorf("%s: no error", what)
		return
	}
	if found := internalText.FindString(err.Error()); found != "" {
		t.Errorf("%s: the error shows %q: %v", what, found, err)
	}
}

// Every refusal on the relation paths names tasks the way a reader does, given
// references the way the CLI and the web pass them, plus one by ID. The
// kind-only assertions elsewhere let raw identifiers and a SQLite constraint
// message through for months.
func TestRelationRefusalsCarryNoInternals(t *testing.T) {
	l, ctx, _, _, _ := newTaskFixture(t)
	one := mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "one"})
	two := mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "two"})
	three := mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "three"})
	child := mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "child", ParentRef: one.Ref})
	gone := mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "gone"})
	if err := l.DeleteTask(ctx, core.TaskRef{ID: gone.ID}, core.DeleteTaskInput{}); err != nil {
		t.Fatalf("DeleteTask: %v", err)
	}
	id := func(task *core.Task) core.TaskRef { return core.MustParseTaskRef(task.Ref) }
	missing := core.MustParseTaskRef("infra-99")
	for _, step := range [][2]*core.Task{{two, one}, {three, two}} {
		if err := l.AddDependency(ctx, id(step[0]), id(step[1])); err != nil {
			t.Fatalf("AddDependency: %v", err)
		}
	}
	text := func(s string) *string { return &s }
	_, createDup := l.CreateTask(ctx, core.CreateTaskInput{Title: "x", DependsOn: []string{one.Ref, one.Ref, "infra-99"}})
	_, createGone := l.CreateTask(ctx, core.CreateTaskInput{Title: "x", DependsOn: []string{gone.Ref}})
	_, createBad := l.CreateTask(ctx, core.CreateTaskInput{Title: "x", DependsOn: []string{"nope"}})
	_, createParent := l.CreateTask(ctx, core.CreateTaskInput{Title: "x", ParentRef: gone.Ref})
	_, editCycle := l.UpdateTask(ctx, id(one), core.UpdateTaskInput{ParentRef: text(child.Ref)})
	_, editSelf := l.UpdateTask(ctx, id(one), core.UpdateTaskInput{ParentRef: text(one.Ref)})
	_, editMissing := l.UpdateTask(ctx, id(one), core.UpdateTaskInput{ParentRef: text("infra-99")})
	_, listMissing := l.ListDependencies(ctx, missing)

	cases := []struct {
		what string
		err  error
	}{
		{"dep add repeated", l.AddDependency(ctx, id(two), id(one))},
		{"dep add by ID repeated", l.AddDependency(ctx, core.TaskRef{ID: two.ID}, core.TaskRef{ID: one.ID})},
		{"dep add direct cycle", l.AddDependency(ctx, id(one), id(two))},
		{"dep add transitive cycle", l.AddDependency(ctx, id(one), id(three))},
		{"dep add self", l.AddDependency(ctx, id(one), id(one))},
		{"dep add unknown", l.AddDependency(ctx, id(one), missing)},
		{"dep add trashed", l.AddDependency(ctx, id(one), id(gone))},
		{"dep rm missing edge", l.RemoveDependency(ctx, id(three), id(one))},
		{"dep rm unknown", l.RemoveDependency(ctx, id(one), missing)},
		{"dep ls unknown", listMissing},
		{"task add depends on unknown", createDup},
		{"task add depends on trashed", createGone},
		{"task add depends on unparsable", createBad},
		{"task add under trashed parent", createParent},
		{"task edit parent cycle", editCycle},
		{"task edit parent self", editSelf},
		{"task edit parent unknown", editMissing},
		{"task rm with subtasks", l.DeleteTask(ctx, id(one), core.DeleteTaskInput{})},
	}
	for _, tc := range cases {
		leaksInternals(t, tc.what, tc.err)
	}
}
