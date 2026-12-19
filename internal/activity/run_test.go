// SPDX-License-Identifier: AGPL-3.0-or-later

package activity_test

import (
	"context"
	"html/template"
	"slices"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/activity"
	"github.com/heliopsy/tix/internal/core"
)

func entry(actor, action, kind, id string) core.AuditEntry {
	return core.AuditEntry{ActorID: actor, Action: action, SubjectType: kind, SubjectID: id}
}

func comment(actor, action, id string) core.AuditEntry {
	e := entry(actor, action, "comment", id)
	e.TaskID = "t1"
	return e
}

func plainSubject(s activity.Subject) string { return s.Label }

func TestRunSentenceCountsWhatARunDid(t *testing.T) {
	t.Parallel()
	page := activity.NewPage(context.Background(), newDirectory(true), projects, nil)
	tokens := make([]core.AuditEntry, 25)
	for i := range tokens {
		tokens[i] = entry("a1", "token.create", "api_token", string(rune('a'+i)))
	}
	for _, tc := range []struct {
		name string
		run  []core.AuditEntry
		want string
	}{
		{"many records of one kind", tokens, "raj created 25 API tokens"},
		{"one task worked through", []core.AuditEntry{
			entry("a1", "task.update", "task", "t1"), comment("a1", "comment.create", "c1"),
			entry("a1", "task.update", "task", "t1"), comment("a1", "comment.create", "c2"),
			entry("a1", "task.update", "task", "t1"),
		}, "raj updated INFRA-5 3 times and commented twice"},
		{"a comment first", []core.AuditEntry{
			comment("a1", "comment.create", "c1"), entry("a1", "task.transition", "task", "t1"),
		}, "raj commented on INFRA-5 and moved it"},
		{"one record again and again", []core.AuditEntry{
			entry("a1", "sync.run", "sync_source", "s1"), entry("a1", "sync.run", "sync_source", "s1"),
		}, "raj changed a sync source twice"},
		{"sign-ins", []core.AuditEntry{
			entry("a1", "user.login", "session", "x"), entry("a1", "user.login", "session", "y"),
			entry("a1", "user.login", "session", "z"),
		}, "raj signed in 3 times"},
		{"a kind opening on an acronym", []core.AuditEntry{
			entry("a1", "sshkey.revoke", "ssh_key", "k1"), entry("a1", "sshkey.revoke", "ssh_key", "k2"),
		}, "raj deleted 2 SSH keys"},
	} {
		got := page.RunSentence("raj", plainSubject, tc.run, template.HTMLEscapeString)
		if got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestSameRunKeepsToOneActorAndOneThing(t *testing.T) {
	t.Parallel()
	page := activity.NewPage(context.Background(), newDirectory(true), projects, nil)
	for _, tc := range []struct {
		name string
		a, b core.AuditEntry
		want bool
	}{
		{"same action on records of one kind", entry("a1", "token.create", "api_token", "x"),
			entry("a1", "token.create", "api_token", "y"), true},
		{"another actor", entry("a1", "token.create", "api_token", "x"),
			entry("a2", "token.create", "api_token", "y"), false},
		{"another action", entry("a1", "token.create", "api_token", "x"),
			entry("a1", "token.revoke", "api_token", "x"), false},
		{"a task and its comment", entry("a1", "task.update", "task", "t1"),
			comment("a1", "comment.create", "c1"), true},
		{"a task and a record off it", entry("a1", "task.update", "task", "t1"),
			entry("a1", "task.update", "api_token", "t1"), false},
	} {
		if got := page.SameRun(tc.a, tc.b); got != tc.want {
			t.Errorf("%s: SameRun = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestWordedLeavesOnlyTheActionsASentenceCannotSay(t *testing.T) {
	t.Parallel()
	for action, want := range map[string]bool{
		"task.create": true, "token.create": true, "task.transition": true, "user.login": true,
		"sync.run": false, "webhook.ping": false, "inbox.read": false,
	} {
		if got := activity.Worded(action); got != want {
			t.Errorf("Worded(%q) = %v, want %v", action, got, want)
		}
	}
}

func at(e core.AuditEntry, seq int64, when string) core.AuditEntry {
	e.Seq = seq
	e.OccurredAt, _ = time.Parse(time.RFC3339, when)
	e.Display = &core.AuditDisplay{Summary: "one entry"}
	return e
}

// Runs break where SameRun does and at midnight in the reader's zone, and
// Fold marks every entry of a run of two or more with the same counted run,
// worded oldest first, and leaves a lone entry alone.
func TestFoldMarksEachRunWithinADay(t *testing.T) {
	t.Parallel()
	sofia, err := time.LoadLocation("Europe/Sofia")
	if err != nil {
		t.Skip("no zone database")
	}
	entries := []core.AuditEntry{
		at(entry("a1", "token.create", "api_token", "x"), 6, "2026-03-02T09:00:00Z"),
		at(entry("a1", "token.create", "api_token", "y"), 5, "2026-03-02T08:00:00Z"),
		at(entry("a1", "token.create", "api_token", "z"), 4, "2026-03-01T23:00:00Z"),
		at(entry("a1", "token.create", "api_token", "w"), 3, "2026-03-01T21:00:00Z"),
		at(entry("a1", "task.update", "task", "t1"), 2, "2026-03-01T20:00:00Z"),
		at(comment("a2", "comment.create", "c1"), 1, "2026-03-01T19:00:00Z"),
	}
	page := activity.NewPage(context.Background(), newDirectory(true), projects, entries)
	for _, tc := range []struct {
		zone  *time.Location
		sizes []int
	}{
		{time.UTC, []int{2, 2, 1, 1}},
		{sofia, []int{3, 1, 1, 1}},
	} {
		var sizes []int
		for _, run := range page.Runs(entries, tc.zone) {
			sizes = append(sizes, len(run))
		}
		if !slices.Equal(sizes, tc.sizes) {
			t.Errorf("in %s the runs hold %v, want %v", tc.zone, sizes, tc.sizes)
		}
	}

	folded := slices.Clone(entries)
	page.Fold(folded, sofia)
	want := core.AuditRun{Count: 3, FirstSeq: 4, LastSeq: 6, Summary: "raj created 3 API tokens"}
	for i, e := range folded[:3] {
		if e.Display.Run == nil || *e.Display.Run != want {
			t.Errorf("entry %d carries run %+v, want %+v", i, e.Display.Run, want)
		}
		if e.Display.Summary != "one entry" {
			t.Errorf("entry %d lost its own sentence: %q", i, e.Display.Summary)
		}
	}
	for i, e := range folded[3:] {
		if e.Display.Run != nil {
			t.Errorf("lone entry %d carries a run: %+v", i+3, e.Display.Run)
		}
	}
	if entries[0].Display.Run != nil {
		t.Error("Fold wrote through to the caller's displays")
	}
}
