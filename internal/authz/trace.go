// SPDX-License-Identifier: AGPL-3.0-or-later

package authz

import (
	"errors"

	"github.com/heliopsy/tix/internal/core"
)

// StepKind names the check of a decision one step records.
type StepKind string

// The checks Policy.decide reads, in the order it reads them.
const (
	// StepAction is an action the policy does not decide by a scope.
	StepAction StepKind = "action"
	// StepPin is a token pinned to one project.
	StepPin StepKind = "token_project"
	// StepEveryProject is an action reaching every project of the tenant.
	StepEveryProject StepKind = "every_project"
	// StepLevel is a task's access level against the actor's ceiling.
	StepLevel StepKind = "level"
	// StepVisibility is a task against the actor's visibility modes.
	StepVisibility StepKind = "visibility"
	// StepProject is a project a grant or a restriction decides.
	StepProject StepKind = "project"
	// StepProjectRole is the scopes the actor's role in a project carries.
	StepProjectRole StepKind = "project_role"
	// StepScope is the scope the actor holds by its tenant role or token.
	StepScope StepKind = "scope"
)

// Step is one check of a decision and what it found.
type Step struct {
	Kind StepKind
	// Allowed is true for a check that passed or allowed the action.
	Allowed bool
	// Final is true for the check that ended the decision.
	Final bool
	// Reason says what the check found.
	Reason string
	// Err is the refusal this check made, nil when it passed.
	Err error
}

// Decision is a verdict with the trace of the checks behind it.
type Decision struct {
	// Err is what Can returns: nil when allowed, else the first refusal.
	Err error
	// Steps are the checks in the order they were read.
	Steps []Step
}

// trail records the checks of one decision. A nil trail records nothing and
// tells the decision to stop at the first refusal, which is Can.
type trail struct {
	steps []Step
	first error
}

// refuse records a refusal and reports whether the decision stops here.
func (t *trail) refuse(kind StepKind, err error) bool {
	if t == nil {
		return true
	}
	if t.first == nil {
		t.first = err
	}
	t.steps = append(t.steps, Step{Kind: kind, Reason: message(err), Err: err})
	return false
}

// pass records a check that let the decision go on.
func (t *trail) pass(kind StepKind, reason string) {
	if t != nil {
		t.steps = append(t.steps, Step{Kind: kind, Allowed: true, Reason: reason})
	}
}

// end records a refusal that ends the decision, and returns the verdict.
func (t *trail) end(kind StepKind, err error) error {
	if t == nil {
		return err
	}
	if t.first == nil {
		t.first = err
	}
	t.steps = append(t.steps, Step{Kind: kind, Final: true, Reason: message(err), Err: err})
	return t.first
}

// allow records the check that allowed the action, and returns the verdict:
// an earlier refusal still stands.
func (t *trail) allow(kind StepKind, reason string) error {
	if t == nil {
		return nil
	}
	t.steps = append(t.steps, Step{Kind: kind, Allowed: true, Final: true, Reason: reason})
	return t.first
}

// message is a refusal's message without its kind.
func message(err error) string {
	var e *core.Error
	if errors.As(err, &e) {
		return e.Message
	}
	return err.Error()
}
