// SPDX-License-Identifier: AGPL-3.0-or-later

package core

import (
	"testing"
	"time"
)

func TestParseVisibilityMode(t *testing.T) {
	for in, want := range map[string]VisibilityMode{
		"": VisibilityGrant, "grant": VisibilityGrant, "Claimable": VisibilityClaimable, "ASSIGNED": VisibilityAssigned,
	} {
		if got, err := ParseVisibilityMode(in); err != nil || got != want {
			t.Errorf("ParseVisibilityMode(%q) = %q, %v", in, got, err)
		}
	}
	if _, err := ParseVisibilityMode("mine"); !IsKind(err, KindInvalid) {
		t.Errorf("an unknown mode: %v", err)
	}
}

func TestSightModesCombineByNarrowing(t *testing.T) {
	if NewSight("t", "a", VisibilityGrant, "") != nil {
		t.Error("grant everywhere narrowed the sight")
	}
	cases := []struct {
		modes []VisibilityMode
		mode  string
	}{
		{[]VisibilityMode{VisibilityClaimable}, "claimable"},
		{[]VisibilityMode{VisibilityGrant, VisibilityAssigned}, "assigned"},
		{[]VisibilityMode{VisibilityAssigned, VisibilityClaimable}, "claimable+assigned"},
	}
	for _, tc := range cases {
		if got := NewSight("t", "a", tc.modes...).Mode(); got != tc.mode {
			t.Errorf("%v reads %q, want %q", tc.modes, got, tc.mode)
		}
	}
	if got := (*Sight)(nil).Mode(); got != "grant" {
		t.Errorf("a nil sight reads %q", got)
	}
}

func TestASightAdmitsWhatEveryModeAccepts(t *testing.T) {
	claimable := NewSight("t", "me", VisibilityClaimable)
	assigned := NewSight("t", "me", VisibilityAssigned)
	both := NewSight("t", "me", VisibilityClaimable, VisibilityAssigned)
	cases := []struct {
		name                 string
		facts                SightFacts
		claim, assign, inter bool
	}{
		{"open to a claim", SightFacts{Claimable: true}, true, false, false},
		{"assigned, open", SightFacts{AssigneeID: "me", Claimable: true}, true, true, true},
		{"assigned, held by another", SightFacts{AssigneeID: "me", HolderID: "you"}, false, true, false},
		{"held by me", SightFacts{HolderID: "me", AssigneeID: "you"}, true, true, true},
		{"created by me", SightFacts{CreatorID: "me"}, true, true, true},
		{"nothing of mine", SightFacts{AssigneeID: "you", HolderID: "you"}, false, false, false},
	}
	for _, tc := range cases {
		if got := claimable.Admits(tc.facts); got != tc.claim {
			t.Errorf("%s: claimable admits %v", tc.name, got)
		}
		if got := assigned.Admits(tc.facts); got != tc.assign {
			t.Errorf("%s: assigned admits %v", tc.name, got)
		}
		if got := both.Admits(tc.facts); got != tc.inter {
			t.Errorf("%s: both admit %v", tc.name, got)
		}
		if !(*Sight)(nil).Admits(tc.facts) {
			t.Errorf("%s: a nil sight refused it", tc.name)
		}
	}
}

func TestFactsOfReadTheTaskAtAnInstant(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	past, future := now.Add(-time.Minute), now.Add(time.Minute)
	cases := []struct {
		name      string
		task      Task
		holder    string
		claimable bool
	}{
		{"open", Task{}, "", true},
		{"held", Task{ClaimedByActorID: "a", LeaseExpiresAt: &future}, "a", false},
		{"lapsed", Task{ClaimedByActorID: "a", LeaseExpiresAt: &past}, "", true},
		{"snoozed", Task{SnoozedUntil: &future}, "", false},
		{"awake", Task{SnoozedUntil: &now}, "", true},
		{"finished", Task{CompletedAt: &past}, "", false},
		{"trashed", Task{DeletedAt: &past}, "", false},
		{"blocked", Task{Blocked: true}, "", false},
	}
	for _, tc := range cases {
		f := FactsOf(&tc.task, now)
		if f.HolderID != tc.holder || f.Claimable != tc.claimable {
			t.Errorf("%s: %+v", tc.name, f)
		}
	}
}

func TestModesReadEmptyAsGrantAndInputsRefuseAnUnknownOne(t *testing.T) {
	if VisibilityMode("").Or() != VisibilityGrant || VisibilityAssigned.Or() != VisibilityAssigned {
		t.Error("Or does not read the empty mode as grant")
	}
	if !VisibilityMode("").Valid() || VisibilityMode("mine").Valid() {
		t.Error("Valid misjudges the empty or an unknown mode")
	}
	if (*Sight)(nil).At(time.Now()) != nil || (*Sight)(nil).Narrowed() {
		t.Error("a nil sight narrowed something")
	}
	if !(*Sight)(nil).AdmitsTask(&Task{}) || !NewSight("t", "a", VisibilityAssigned).AdmitsTask(nil) {
		t.Error("AdmitsTask refused a task without a sight or no task at all")
	}
	if NewSight("t", "a", VisibilityAssigned).AdmitsTask(&Task{AssigneeActorID: "b"}) {
		t.Error("an assigned sight admitted somebody else's task")
	}
	bad := VisibilityMode("mine")
	for name, err := range map[string]error{
		"token":        CreateTokenInput{Name: "t", Scopes: []Scope{ScopeTaskRead}, Visibility: bad}.Validate(),
		"agent":        CreateAgentInput{Handle: "bot", Visibility: bad}.Validate(),
		"agent mode":   SetAgentVisibilityInput{Visibility: bad}.Validate(),
		"no mode":      SetAgentVisibilityInput{}.Validate(),
		"unknown kind": validVisibility(bad),
	} {
		if !IsKind(err, KindInvalid) {
			t.Errorf("%s: %v, want invalid", name, err)
		}
	}
	if err := (SetAgentVisibilityInput{Visibility: VisibilityClaimable}).Validate(); err != nil {
		t.Errorf("a known mode was refused: %v", err)
	}
}
