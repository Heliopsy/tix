// SPDX-License-Identifier: AGPL-3.0-or-later

package core

import (
	"slices"
	"strings"
)

// AccessExplainInput names the decision ExplainAccess explains.
type AccessExplainInput struct {
	// Subject is who is asked about: a person's or agent's handle, a token as
	// token:NAME or its identifier, or empty for the caller.
	Subject string `json:"subject,omitempty" yaml:"subject,omitempty"`
	// Target is a task reference or a project key. Required.
	Target string `json:"target" yaml:"target"`
	// Action is an authorization action such as task.read or task.update.
	// Empty is task.read for a task and project.read for a project.
	Action string `json:"action,omitempty" yaml:"action,omitempty"`
}

// Validate checks the input.
func (in AccessExplainInput) Validate() error {
	if strings.TrimSpace(in.Target) == "" {
		return Invalid("a target is required: a task reference or a project key").WithDetail(DetailField, "target")
	}
	return nil
}

// AccessVerdict is what the request an explanation explains would get.
type AccessVerdict string

// Verdicts.
const (
	// AccessAllowed is a request that would be let through.
	AccessAllowed AccessVerdict = "allowed"
	// AccessRefused is a request refused as forbidden.
	AccessRefused AccessVerdict = "refused"
	// AccessHidden is a request answered as not found, the target hidden.
	AccessHidden AccessVerdict = "hidden"
)

// FactorOutcome is what one factor of an explanation did to the decision.
type FactorOutcome string

// Factor outcomes.
const (
	// FactorAllows is the factor that let the request through.
	FactorAllows FactorOutcome = "allows"
	// FactorPasses is a check the request passed.
	FactorPasses FactorOutcome = "passes"
	// FactorRefuses is a check that refused the request.
	FactorRefuses FactorOutcome = "refuses"
	// FactorNotes is context that decides nothing on its own.
	FactorNotes FactorOutcome = "notes"
	// FactorOff is a factor that does not apply because its flag is off.
	FactorOff FactorOutcome = "off"
)

// AccessFactor is one thing an access decision read, and what it found.
type AccessFactor struct {
	// Factor names what was read: feature, standing, tenant_role, token,
	// restricted, grant, ceiling, level, visibility, token_project,
	// every_project, project, project_role, scope or require_claim.
	Factor string `json:"factor" yaml:"factor"`
	// Outcome is allows, passes, refuses, notes or off.
	Outcome FactorOutcome `json:"outcome" yaml:"outcome"`
	// Summary says what was found, in a sentence.
	Summary string `json:"summary" yaml:"summary"`
	// Value is the value read, such as a role, a level or a mode.
	Value string `json:"value,omitempty" yaml:"value,omitempty"`
	// Source is where the value came from, such as a grant to a group and
	// the provider that named the group.
	Source string `json:"source,omitempty" yaml:"source,omitempty"`
	// Fix is, on a refusal, what would change it.
	Fix string `json:"fix,omitempty" yaml:"fix,omitempty"`
}

// AccessSubject is who an explanation is about.
type AccessSubject struct {
	// Kind is person, agent or token.
	Kind string `json:"kind" yaml:"kind"`
	// ActorID and Handle name the actor, the token's actor for a token.
	ActorID string `json:"actor_id" yaml:"actor_id"`
	Handle  string `json:"handle" yaml:"handle"`
	// TokenID and TokenName name the token, for a token.
	TokenID   string `json:"token_id,omitempty" yaml:"token_id,omitempty"`
	TokenName string `json:"token_name,omitempty" yaml:"token_name,omitempty"`
	// Credential says what the subject was explained as: a session, the
	// named token, or for an agent named by handle the widest token it could
	// hold.
	Credential string `json:"credential" yaml:"credential"`
}

// AccessTarget is what an explanation is about.
type AccessTarget struct {
	// Kind is task or project.
	Kind string `json:"kind" yaml:"kind"`
	// Ref is the task's reference or the project's key.
	Ref string `json:"ref" yaml:"ref"`
	// ProjectID and ProjectKey name the project.
	ProjectID  string `json:"project_id" yaml:"project_id"`
	ProjectKey string `json:"project_key" yaml:"project_key"`
	// Level is the task's access level while the tenant has levels on.
	Level AccessLevel `json:"level,omitempty" yaml:"level,omitempty"`
}

// AccessExplanation is whether a subject may perform an action on a target,
// and why.
type AccessExplanation struct {
	Subject AccessSubject `json:"subject" yaml:"subject"`
	Target  AccessTarget  `json:"target" yaml:"target"`
	// Action is the authorization action explained.
	Action string `json:"action" yaml:"action"`
	// Verdict is allowed, refused (forbidden) or hidden (not found).
	Verdict AccessVerdict `json:"verdict" yaml:"verdict"`
	// Allowed is true when the verdict is allowed.
	Allowed bool `json:"allowed" yaml:"allowed"`
	// Refusal is the first factor that refused, on a refusal.
	Refusal *AccessFactor `json:"refusal,omitempty" yaml:"refusal,omitempty"`
	// Factors are every factor read, in the order the decision reads them.
	Factors []AccessFactor `json:"factors" yaml:"factors"`
}

// TokenActor is the actor a request authenticated by the token acts as. A
// token's actor reads as an agent whoever it was minted for, and holds the
// token's scopes and pin. The verifier and an explanation both build it here.
func TokenActor(tok *APIToken) *Actor {
	return &Actor{
		ID:        tok.ActorID,
		TenantID:  tok.TenantID,
		Kind:      ActorAgent,
		Handle:    tok.Name,
		Scopes:    slices.Clone(tok.Scopes),
		TokenID:   tok.ID,
		TokenName: tok.Name,
		ProjectID: tok.ProjectID,
	}
}

// PersonActor is the actor a person's interactive sign-in acts as: their
// role in the tenant is their authority. A browser session and an
// explanation both build it here.
func PersonActor(actorID, tenantID, handle string, role Role) *Actor {
	return &Actor{ID: actorID, TenantID: tenantID, Kind: ActorUser, Handle: handle, Role: role}
}
