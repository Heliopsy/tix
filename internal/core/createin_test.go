// SPDX-License-Identifier: AGPL-3.0-or-later

package core

import (
	"slices"
	"strings"
	"testing"
)

func createInFlow(createIn ...string) WorkflowDefinition {
	return WorkflowDefinition{
		Initial: "todo",
		States: []State{
			{Key: "triage"}, {Key: "todo"}, {Key: "doing"}, {Key: "done", Terminal: true},
		},
		Transitions: []Transition{{From: "triage", To: "todo"}, {From: "todo", To: "doing"}, {From: "doing", To: "done"}},
		CreateIn:    createIn,
	}
}

func TestCreateInValidation(t *testing.T) {
	tests := []struct {
		name     string
		createIn []string
		want     string
	}{
		{"absent allows any state", nil, ""},
		{"listing the initial state", []string{"triage", "todo"}, ""},
		{"an undefined state", []string{"todo", "ready"}, `create_in names "ready", which is not a state of this workflow; its states are triage, todo, doing, done`},
		{"a state twice", []string{"todo", "todo"}, `create_in names "todo" more than once`},
		{"without the initial state", []string{"triage"}, `create_in must include the initial state "todo"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := WorkflowInput{Key: "k", Definition: createInFlow(tt.createIn...)}.Validate()
			switch {
			case tt.want == "" && err != nil:
				t.Fatalf("refused: %v", err)
			case tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want) || !IsKind(err, KindInvalid)):
				t.Fatalf("err = %v, want an invalid error containing %q", err, tt.want)
			}
		})
	}
}

func TestCanCreateIn(t *testing.T) {
	tests := []struct {
		name     string
		createIn []string
		state    string
		want     bool
	}{
		{"any state when unset", nil, "done", true},
		{"an undefined state never", nil, "ghost", false},
		{"a listed state", []string{"triage", "todo"}, "triage", true},
		{"an unlisted state", []string{"triage", "todo"}, "done", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := createInFlow(tt.createIn...).CanCreateIn(tt.state); got != tt.want {
				t.Errorf("CanCreateIn(%q) = %v, want %v", tt.state, got, tt.want)
			}
		})
	}
}

func TestCreateStatesFollowTheWorkflowOrder(t *testing.T) {
	if got := createInFlow("todo", "triage").CreateStates(); !slices.Equal(got, []string{"triage", "todo"}) {
		t.Errorf("CreateStates = %v", got)
	}
	if got := createInFlow().CreateStates(); !slices.Equal(got, []string{"triage", "todo", "doing", "done"}) {
		t.Errorf("CreateStates without create_in = %v", got)
	}
}

func TestNotCreatableNamesTheAllowedStatesAndTheWayThere(t *testing.T) {
	err := createInFlow("triage", "todo").NotCreatable("done")
	if !IsKind(err, KindInvalid) {
		t.Fatalf("kind = %s", KindOf(err))
	}
	for _, want := range []string{`"done"`, "triage, todo", "tix task mv REF done --hops"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("message lacks %q: %s", want, err.Error())
		}
	}
	if got, _ := err.Details["create_in"].([]string); !slices.Equal(got, []string{"triage", "todo"}) {
		t.Errorf("detail create_in = %#v", err.Details["create_in"])
	}
}
