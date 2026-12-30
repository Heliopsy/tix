// SPDX-License-Identifier: AGPL-3.0-or-later

package core

import (
	"slices"
	"strings"
	"time"
)

// ProjectRole is what a grant lets its subject do in one project.
type ProjectRole string

// Project roles, each holding everything the one before it holds.
const (
	// ProjectRoleNone keeps the project out of its subject's sight.
	ProjectRoleNone ProjectRole = "none"
	// ProjectRoleViewer reads the project, its tasks and its events.
	ProjectRoleViewer ProjectRole = "viewer"
	// ProjectRoleMember creates, edits, transitions and claims tasks, and
	// comments and attaches artifacts.
	ProjectRoleMember ProjectRole = "member"
	// ProjectRoleMaintainer also deletes tasks and imports them.
	ProjectRoleMaintainer ProjectRole = "maintainer"
	// ProjectRoleManager also changes the project, its fields and who may
	// use it, reclaims leases and approves.
	ProjectRoleManager ProjectRole = "manager"
)

// ProjectRoles lists every project role, least privileged first.
var ProjectRoles = []ProjectRole{
	ProjectRoleNone, ProjectRoleViewer, ProjectRoleMember, ProjectRoleMaintainer, ProjectRoleManager,
}

// Valid reports whether r is a known project role.
func (r ProjectRole) Valid() bool { return slices.Contains(ProjectRoles, r) }

// Rank orders project roles: a higher rank holds every scope of a lower one.
// An unknown role ranks below none.
func (r ProjectRole) Rank() int { return slices.Index(ProjectRoles, r) }

// Scopes returns the project scopes the role grants.
func (r ProjectRole) Scopes() []Scope {
	viewer := []Scope{ScopeTaskRead, ScopeProjectRead, ScopeWorkflowRead, ScopeEventSubscribe}
	member := append(slices.Clone(viewer), ScopeTaskWrite, ScopeTaskTransition, ScopeTaskClaim,
		ScopeCommentWrite, ScopeArtifactWrite, ScopeExport)
	maintainer := append(slices.Clone(member), ScopeTaskDelete, ScopeImport)
	switch r {
	case ProjectRoleViewer:
		return viewer
	case ProjectRoleMember:
		return member
	case ProjectRoleMaintainer:
		return maintainer
	case ProjectRoleManager:
		return append(maintainer, ScopeProjectWrite, ScopeTaskReclaim, ScopeTaskApprove)
	default:
		return nil
	}
}

// ProjectRoleFor is the highest project role whose scopes the set holds
// every one of, which is how a set of scopes reads as a role.
func ProjectRoleFor(scopes []Scope) ProjectRole {
	held := func(s Scope) bool { return slices.Contains(scopes, s) || slices.Contains(scopes, ScopeAll) }
	best := ProjectRoleNone
	for _, r := range ProjectRoles[1:] {
		if !allHeld(r.Scopes(), held) {
			break
		}
		best = r
	}
	return best
}

func allHeld(scopes []Scope, held func(Scope) bool) bool {
	for _, s := range scopes {
		if !held(s) {
			return false
		}
	}
	return true
}

// GroupSubjectPrefix marks a grant subject that names a group rather than an
// actor. A handle never holds a colon, so the two cannot be confused.
const GroupSubjectPrefix = "group:"

// MaxGroupName bounds a group named in a grant, as SCIM bounds its names.
const MaxGroupName = MaxSCIMName

// ProjectGrant gives one actor, or every member of one group, a role in a
// project, replacing what their tenant role would give them there.
type ProjectGrant struct {
	// ProjectID is the project the grant is on.
	ProjectID string `json:"project_id" yaml:"project_id"`
	// Subject names who the grant is for: an actor's handle, or group:NAME.
	Subject string `json:"subject" yaml:"subject"`
	// ActorID is the actor a grant to one actor is for. Empty for a group.
	ActorID string `json:"actor_id,omitempty" yaml:"actor_id,omitempty"`
	// Group is the group a grant to a group is for, as it was typed. Empty
	// for an actor.
	Group string `json:"group,omitempty" yaml:"group,omitempty"`
	// Role is what the grant lets its subject do in the project.
	Role ProjectRole `json:"role" yaml:"role"`
	// Ceiling is the highest task access level the grant reaches. Empty
	// keeps the subject's own ceiling, and it is left out while the tenant
	// has task access levels off.
	Ceiling AccessLevel `json:"ceiling,omitempty" yaml:"ceiling,omitempty"`
	// CreatedBy is the actor who last set the grant.
	CreatedBy string `json:"created_by,omitempty" yaml:"created_by,omitempty"`
	// Source is what wrote the grant: empty when it was put by hand, else
	// sso:<provider id> for one a provider's project mapping wrote at sign-in.
	Source string `json:"source,omitempty" yaml:"source,omitempty"`
	// UpdatedAt is when the grant was last set, RFC 3339.
	UpdatedAt time.Time `json:"updated_at" yaml:"updated_at"`
}

// ProjectAccess is who may use a project beyond what their tenant role says.
type ProjectAccess struct {
	// Project is the project's key.
	Project string `json:"project" yaml:"project"`
	// Restricted is true when only tenant admins and the subjects of a grant
	// may see the project.
	Restricted bool `json:"restricted" yaml:"restricted"`
	// Grants are the project's grants, actors first and then groups, each by
	// name.
	Grants []ProjectGrant `json:"grants" yaml:"grants"`
}

// ProjectGrantInput sets the role of one subject in a project.
type ProjectGrantInput struct {
	// Subject is an actor's handle or identifier, or group:NAME. Required.
	Subject string `json:"subject" yaml:"subject"`
	// Role is the project role to give. none keeps the project out of the
	// subject's sight. Required.
	Role ProjectRole `json:"role" yaml:"role"`
	// Ceiling sets the highest task access level the grant reaches. Omitted
	// keeps the ceiling an existing grant holds, and an empty value clears
	// it, so the subject keeps its own. Refused while levels are off.
	Ceiling *AccessLevel `json:"ceiling,omitempty" yaml:"ceiling,omitempty"`
}

// Validate checks the input's shape.
func (in ProjectGrantInput) Validate() error {
	if _, _, err := ParseGrantSubject(in.Subject); err != nil {
		return err
	}
	if err := validCeiling(in.Ceiling); err != nil {
		return err
	}
	if !in.Role.Valid() {
		return Invalid("role %q is not one of none, viewer, member, maintainer, manager", in.Role).
			WithDetail(DetailField, "role")
	}
	return nil
}

// ProjectRestrictionInput says whether a project is restricted.
type ProjectRestrictionInput struct {
	// Restricted keeps the project to tenant admins and the subjects of its
	// grants when true, and opens it to the whole tenant when false.
	Restricted bool `json:"restricted" yaml:"restricted"`
}

// ParseGrantSubject splits a grant subject into an actor reference or a
// group name, exactly one of which is set.
func ParseGrantSubject(subject string) (actor, group string, err error) {
	subject = strings.TrimSpace(subject)
	if name, ok := cutPrefixFold(subject, GroupSubjectPrefix); ok {
		name = strings.TrimSpace(name)
		switch {
		case name == "":
			return "", "", Invalid("a group subject needs a name after %s", GroupSubjectPrefix).
				WithDetail(DetailField, "subject")
		case len(name) > MaxGroupName:
			return "", "", Invalid("a group name is at most %d bytes", MaxGroupName).
				WithDetail(DetailField, "subject")
		}
		return "", name, nil
	}
	if subject == "" {
		return "", "", Invalid("a subject is required: a handle or %sNAME", GroupSubjectPrefix).
			WithDetail(DetailField, "subject")
	}
	return subject, "", nil
}

// GroupKey is the form a group name is matched in, ignoring case.
func GroupKey(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

func cutPrefixFold(s, prefix string) (string, bool) {
	if len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix) {
		return s[len(prefix):], true
	}
	return s, false
}

// ProjectScopes is what an actor holds in the projects where a grant or a
// restriction replaces its tenant authority, keyed by project identifier. A
// project absent from it is decided by the actor's tenant authority alone.
type ProjectScopes map[string][]Scope

// Hides reports whether the actor may not read the project at all.
func (p ProjectScopes) Hides(projectID string) bool {
	s, ok := p[projectID]
	return ok && !slices.Contains(s, ScopeTaskRead)
}

// Hidden lists the projects the actor may not read, in a stable order.
func (p ProjectScopes) Hidden() []string { return p.Lacking(ScopeTaskRead) }

// Lacking lists the projects where the actor does not hold the scope, in a
// stable order.
func (p ProjectScopes) Lacking(s Scope) []string {
	var out []string
	for id, held := range p {
		if !slices.Contains(held, s) {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

// Granting lists the projects where the actor holds the scope, in a stable
// order.
func (p ProjectScopes) Granting(s Scope) []string {
	var out []string
	for id, held := range p {
		if slices.Contains(held, s) {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

// Equal reports whether two sets grant the same in every project.
func (p ProjectScopes) Equal(q ProjectScopes) bool {
	if len(p) != len(q) {
		return false
	}
	for id, s := range p {
		t, ok := q[id]
		if !ok || !slices.Equal(s, t) {
			return false
		}
	}
	return true
}
