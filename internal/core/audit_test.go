// SPDX-License-Identifier: AGPL-3.0-or-later

package core

import (
	"slices"
	"testing"
)

func TestAuditKindsAreACopyOfOneList(t *testing.T) {
	t.Parallel()
	kinds := AuditKinds()
	kinds[0].Label = "changed"
	kinds[0].Actions[0] = "changed"
	if k, _ := AuditKindOf(kinds[0].Type); k.Label == "changed" || k.Actions[0] == "changed" {
		t.Error("a caller's copy changed the shared list")
	}
	types := AuditKindTypes()
	if len(types) != len(kinds) || !slices.Contains(types, "task") || !slices.Contains(types, "user_invite") {
		t.Errorf("kind types = %v", types)
	}
	if _, ok := AuditKindOf("spaceship"); ok {
		t.Error("an unknown kind was found")
	}
	for _, k := range kinds {
		if k.Label == "" || k.Noun == "" || len(k.Actions) == 0 {
			t.Errorf("kind %s is missing words or actions: %+v", k.Type, k)
		}
	}
}

func TestAuditActionMatchesAPrefixOnlyWithAStar(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		pattern, action string
		want            bool
	}{
		{"task.update", "task.update", true},
		{"task.update", "task.updated", false},
		{"task.*", "task.lease_expire", true},
		{"task.*", "taskx.create", false},
		{"*", "anything", true},
	} {
		if got := AuditActionMatches(tc.pattern, tc.action); got != tc.want {
			t.Errorf("AuditActionMatches(%q, %q) = %v", tc.pattern, tc.action, got)
		}
	}
}

func TestAuditActionsListEachActionOnceWithItsKinds(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	var shared AuditAction
	for _, a := range AuditActions() {
		if seen[a.Value] {
			t.Errorf("%s is listed twice", a.Value)
		}
		seen[a.Value] = true
		if a.Label == "" || len(a.Kinds) == 0 {
			t.Errorf("%s has no label or kind: %+v", a.Value, a)
		}
		if a.Value == "bundle.import" {
			shared = a
		}
	}
	if len(shared.Kinds) < 2 {
		t.Errorf("bundle.import is recorded against many kinds, listed with %v", shared.Kinds)
	}
	for action, want := range map[string]string{
		"task.update": "Task update", "user.totp.clear": "User TOTP clear", "sshkey.enroll": "SSH key enroll",
		"plain": "Plain",
	} {
		if got := AuditActionLabel(action); got != want {
			t.Errorf("AuditActionLabel(%q) = %q, want %q", action, got, want)
		}
	}
}

func TestEveryRecordedChannelAndSurfaceHasALabel(t *testing.T) {
	t.Parallel()
	for _, s := range AuditSources {
		if s.Label() == "" || s.Label() == string(s) && s != SourceSystem {
			t.Errorf("source %s reads %q", s, s.Label())
		}
	}
	if Source("odd").Label() != "odd" {
		t.Error("an unknown source does not read as itself")
	}
	if ViaSSH.Label() == "" || ViaKind("odd").Label() != "odd" {
		t.Errorf("via labels: ssh %q, odd %q", ViaSSH.Label(), ViaKind("odd").Label())
	}
}

func TestAnExclusionIsEmptyOnlyWithNothingInIt(t *testing.T) {
	t.Parallel()
	if !(AuditExclusion{}).Empty() {
		t.Error("the zero exclusion is not empty")
	}
	for _, x := range []AuditExclusion{
		{ActorIDs: []string{"a"}}, {Tokens: []string{"ci"}}, {Words: []AuditWord{{Text: "w"}}}, {TaskIDs: []string{"t"}},
	} {
		if x.Empty() {
			t.Errorf("%+v reads as empty", x)
		}
	}
}
