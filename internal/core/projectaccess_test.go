// SPDX-License-Identifier: AGPL-3.0-or-later

package core

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestProjectRolesNestAndRank(t *testing.T) {
	for i, r := range ProjectRoles {
		if !r.Valid() || r.Rank() != i {
			t.Errorf("%s: valid=%v rank=%d, want rank %d", r, r.Valid(), r.Rank(), i)
		}
		if i == 0 {
			continue
		}
		for _, s := range ProjectRoles[i-1].Scopes() {
			if !slices.Contains(r.Scopes(), s) {
				t.Errorf("%s lacks %s that %s holds", r, s, ProjectRoles[i-1])
			}
		}
		if got := ProjectRoleFor(r.Scopes()); got != r {
			t.Errorf("ProjectRoleFor(%s scopes) = %s", r, got)
		}
	}
	if ProjectRole("owner").Valid() || ProjectRole("owner").Rank() != -1 || ProjectRole("owner").Scopes() != nil {
		t.Error("an unknown role reads as known")
	}
	if got := ProjectRoleFor([]Scope{ScopeAll}); got != ProjectRoleManager {
		t.Errorf("ProjectRoleFor(*) = %s", got)
	}
	if got := ProjectRoleFor([]Scope{ScopeTaskRead}); got != ProjectRoleNone {
		t.Errorf("ProjectRoleFor(task:read) = %s", got)
	}
}

func TestGrantSubjectsAndInputs(t *testing.T) {
	for _, tc := range []struct {
		subject, actor, group string
		bad                   bool
	}{
		{subject: "ada", actor: "ada"},
		{subject: " group: Eng ", group: "Eng"},
		{subject: "GROUP:ops", group: "ops"},
		{subject: "group:", bad: true},
		{subject: "  ", bad: true},
		{subject: "group:" + strings.Repeat("x", MaxGroupName+1), bad: true},
	} {
		actor, group, err := ParseGrantSubject(tc.subject)
		if (err != nil) != tc.bad || actor != tc.actor || group != tc.group {
			t.Errorf("%q: actor=%q group=%q err=%v", tc.subject, actor, group, err)
		}
		if err != nil && !IsKind(err, KindInvalid) {
			t.Errorf("%q: error kind %v", tc.subject, err)
		}
	}
	if GroupKey("  Eng ") != "eng" {
		t.Error("GroupKey does not fold")
	}
	if err := (ProjectGrantInput{Subject: "ada", Role: ProjectRoleViewer}).Validate(); err != nil {
		t.Errorf("a good grant: %v", err)
	}
	err := (ProjectGrantInput{Subject: "ada", Role: "owner"}).Validate()
	var e *Error
	if !errors.As(err, &e) || e.Details[DetailField] != "role" {
		t.Errorf("a bad role: %v", err)
	}
	if err := (ProjectGrantInput{Subject: "", Role: ProjectRoleViewer}).Validate(); !IsKind(err, KindInvalid) {
		t.Errorf("an empty subject: %v", err)
	}
}

func TestProjectScopesReadsAndCompares(t *testing.T) {
	p := ProjectScopes{"b": ProjectRoleViewer.Scopes(), "a": nil, "c": ProjectRoleMember.Scopes()}
	if !p.Hides("a") || p.Hides("b") || p.Hides("z") {
		t.Error("Hides is wrong")
	}
	if got := p.Hidden(); !slices.Equal(got, []string{"a"}) {
		t.Errorf("Hidden = %v", got)
	}
	if got := p.Lacking(ScopeTaskWrite); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("Lacking = %v", got)
	}
	if got := p.Granting(ScopeTaskRead); !slices.Equal(got, []string{"b", "c"}) {
		t.Errorf("Granting = %v", got)
	}
	same := ProjectScopes{"a": nil, "b": ProjectRoleViewer.Scopes(), "c": ProjectRoleMember.Scopes()}
	if !p.Equal(same) || p.Equal(ProjectScopes{"a": nil}) ||
		p.Equal(ProjectScopes{"a": nil, "b": nil, "d": nil}) ||
		p.Equal(ProjectScopes{"a": nil, "b": ProjectRoleMember.Scopes(), "c": ProjectRoleMember.Scopes()}) {
		t.Error("Equal is wrong")
	}
	pinned := &Actor{ProjectID: "x"}
	if !pinned.HidesProject("y") || pinned.HidesProject("x") || pinned.HidesProject("") || pinned.ReadsEveryProject() {
		t.Error("a pinned actor's reach is wrong")
	}
	open := &Actor{Projects: ProjectScopes{"b": ProjectRoleViewer.Scopes()}}
	if !open.ReadsEveryProject() || (&Actor{Projects: p}).ReadsEveryProject() {
		t.Error("ReadsEveryProject is wrong")
	}
}
