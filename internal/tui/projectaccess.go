// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"context"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/output"
)

// accessRefused is what the project screen says when the access read is
// refused, which is the ordinary answer for a reader who may not manage the
// project rather than a failure.
const accessRefused = "you may not manage who uses this project"

// AccessRefusal turns a failed access read into the line the screen draws.
func AccessRefusal(err error) string {
	if core.IsKind(err, core.KindForbidden) {
		return accessRefused
	}
	return err.Error()
}

// accessLines states who may use the project beyond their tenant role: whether
// it is restricted and every grant on it. A reader never offered the read gets
// no section, and a refused read is said rather than drawn as no grants.
func accessLines(state ProjectState) []ProjectLine {
	if !state.AccessRead {
		return nil
	}
	head := ProjectLine{Text: "access:", Heading: true}
	if state.AccessErr != "" || state.Access == nil {
		return []ProjectLine{head, {Text: "  " + orNone(state.AccessErr), Dim: true}}
	}
	a := state.Access
	out := []ProjectLine{head, projectRow("restricted", RestrictionNote(a.Restricted)),
		{Text: "  grants (" + strconv.Itoa(len(a.Grants)) + "):", Heading: true}}
	if len(a.Grants) == 0 {
		return append(out, ProjectLine{Text: "    none; tenant roles apply", Dim: true})
	}
	for _, g := range a.Grants {
		out = append(out, ProjectLine{Text: "    " + pad(g.Subject, projectLabelWidth) + string(g.Role)})
	}
	return out
}

// RestrictionNote says what a project's restriction means for who sees it.
func RestrictionNote(restricted bool) string {
	if restricted {
		return "yes, only tenant admins and the grants below see it"
	}
	return "no, the whole tenant sees it"
}

// GrantForm gathers one grant: who it is for, typed, and the role, picked from
// the roles the service accepts.
func GrantForm(project string) Form {
	roles := make([]string, 0, len(core.ProjectRoles))
	for _, r := range core.ProjectRoles {
		roles = append(roles, string(r))
	}
	return Form{
		Kind: formGrant, Title: "grant access to " + output.ShowKey(project),
		Note: "a handle, or group:NAME; none hides the project from them",
		Fields: []FormField{
			{Key: "subject", Label: "subject", Kind: FieldText, Limit: 256},
			{Key: "role", Label: "role", Options: roles, Value: string(core.ProjectRoleViewer)},
		},
	}
}

// UngrantForm picks the grant a removal acts on. It is closed when the project
// holds no grant, because a picker with nothing in it leads nowhere.
func UngrantForm(project string, grants []core.ProjectGrant) Form {
	subjects := make([]string, 0, len(grants))
	for _, g := range grants {
		subjects = append(subjects, g.Subject)
	}
	if len(subjects) == 0 {
		return Form{}
	}
	return Form{
		Kind: formUngrant, Title: "remove a grant on " + output.ShowKey(project),
		Fields: []FormField{{Key: "subject", Label: "subject", Options: subjects, Value: subjects[0]}},
	}
}

// handleAccessKey runs the access actions, refusing them while the screen
// holds no access to act on.
func (m Model) handleAccessKey(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	if m.setup == nil {
		m.err = "no project is open"
		return m, nil
	}
	if m.setup.access == nil {
		m.err = m.setup.accessErr
		if m.err == "" {
			m.err = accessRefused
		}
		return m, nil
	}
	ref := m.setup.project.Key
	switch {
	case key.Matches(msg, m.keys.Assign):
		return m.openForm(GrantForm(ref))
	case key.Matches(msg, m.keys.Untag):
		form := UngrantForm(ref, m.setup.access.Grants)
		if !form.Open() {
			m.err = "this project holds no grants; " + m.keys.Assign.Help().Key + " grants one"
			return m, nil
		}
		m.form, m.err = form, ""
		return m, nil
	default:
		return m.askRestriction()
	}
}

// askRestriction asks before restricting the project or opening it again,
// saying who it hides the project from or shows it to.
func (m Model) askRestriction() (Model, tea.Cmd) {
	ref := m.setup.project.Key
	c := Confirm{Kind: confirmRestrict, Target: output.ShowKey(ref), projectRef: ref,
		Note: "only tenant admins and its grants will see it"}
	if m.setup.access.Restricted {
		c.Kind, c.Note = confirmUnrestrict, "the whole tenant will see it"
	}
	return m.askConfirm(c, "there is no project named to restrict")
}

// applyGrant sends the grant the form gathered.
func (m Model) applyGrant(form Form) (Model, tea.Cmd) {
	subject := strings.TrimSpace(form.Value("subject"))
	if subject == "" {
		next, cmd := m.openForm(form)
		next.err = "a grant needs a subject: a handle or group:NAME"
		return next, cmd
	}
	in := core.ProjectGrantInput{Subject: subject, Role: core.ProjectRole(form.Value("role"))}
	return m, m.putProjectGrant(in)
}

// confirmUngrant names the grant a removal takes away before it happens.
func (m Model) confirmUngrant(form Form) (Model, tea.Cmd) {
	ref := m.setupRef()
	subject := form.Value("subject")
	return m.askConfirm(Confirm{Kind: confirmRemoveGrant, Target: subject,
		Note: "on " + output.ShowKey(ref), projectRef: ref, subject: subject},
		"there is no grant named to remove")
}

// putProjectGrant sets one subject's role on the project the screen is on.
func (m Model) putProjectGrant(in core.ProjectGrantInput) tea.Cmd {
	ref := m.setupRef()
	if m.svc == nil || ref == "" {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	sentence := "granted " + in.Subject + " " + string(in.Role) + " on " + output.ShowKey(ref)
	return func() tea.Msg {
		_, err := svc.PutProjectGrant(ctx, ref, in)
		return actionMsg{kind: actionGrant, label: in.Subject, sentence: sentence, err: err}
	}
}

// removeProjectGrant takes one subject's grant off a project.
func (m Model) removeProjectGrant(ref, subject string) tea.Cmd {
	if m.svc == nil || ref == "" || subject == "" {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	return func() tea.Msg {
		return actionMsg{kind: actionUngrant, label: subject,
			sentence: "removed the grant of " + subject + " on " + output.ShowKey(ref),
			err:      svc.RemoveProjectGrant(ctx, ref, subject)}
	}
}

// setProjectRestricted restricts a project or opens it to the tenant again.
func (m Model) setProjectRestricted(ref string, restricted bool) tea.Cmd {
	if m.svc == nil || ref == "" {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	kind, sentence := actionUnrestrict, "opened "+output.ShowKey(ref)+" to the tenant"
	if restricted {
		kind, sentence = actionRestrict, "restricted "+output.ShowKey(ref)
	}
	return func() tea.Msg {
		_, err := svc.SetProjectRestricted(ctx, ref, core.ProjectRestrictionInput{Restricted: restricted})
		return actionMsg{kind: kind, label: output.ShowKey(ref), sentence: sentence, err: err}
	}
}

// readAccess fills a project read with its access, when the reader may ask.
func readAccess(svc core.Service, ctx context.Context, out *projectMsg, ref string) {
	out.accessRead = true
	access, err := svc.GetProjectAccess(ctx, ref)
	switch {
	case err != nil:
		out.accessErr = AccessRefusal(err)
	case access == nil:
		out.accessErr = accessRefused
	default:
		out.access = access
	}
}

// The project screen's access actions, as the help names them.
const (
	descGrant    = "grant access"
	descUngrant  = "remove grant"
	descRestrict = "restrict/open"
)

// isAccessDesc reports whether a project screen action changes its access.
func isAccessDesc(desc string) bool {
	return desc == descGrant || desc == descUngrant || desc == descRestrict
}
