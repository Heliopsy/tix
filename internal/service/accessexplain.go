// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// widestToken is the identifier of the token an agent named by handle is
// explained through. It never reaches the store: the explanation hands the
// token to the access computation itself.
const widestToken = "\x00widest"

// taskActions are the actions an explanation of a task may ask about.
var taskActions = []authz.Action{
	authz.ActionTaskRead, authz.ActionTaskUpdate, authz.ActionTaskTransition, authz.ActionTaskClaim,
	authz.ActionTaskDelete, authz.ActionTaskReclaim, authz.ActionTaskApprove, authz.ActionTaskStar,
	authz.ActionTaskLevel, authz.ActionCommentWrite, authz.ActionArtifactWrite,
}

// projectActions are the actions an explanation of a project may ask about.
var projectActions = []authz.Action{
	authz.ActionProjectRead, authz.ActionProjectWrite, authz.ActionProjectGrant, authz.ActionProjectDelete,
	authz.ActionTaskRead, authz.ActionTaskCreate, authz.ActionTaskClaim, authz.ActionTaskLevel,
	authz.ActionTaskImport, authz.ActionTaskExport, authz.ActionWorkflowRead, authz.ActionFieldWrite,
	authz.ActionEventSubscribe,
}

// claimGuarded are the task actions a token minted with require_claim makes
// only under a live claim, as mutation.requireClaim refuses them.
var claimGuarded = map[authz.Action]bool{
	authz.ActionTaskUpdate: true, authz.ActionTaskTransition: true, authz.ActionTaskDelete: true,
}

// explainTarget is what an explanation is about, as the caller reads it.
type explainTarget struct {
	task    *core.Task
	project *core.Project
}

// explainSubject is who an explanation is about, as a request would
// authenticate them.
type explainSubject struct {
	desc core.AccessSubject
	// holder is the stored actor: the person or agent, or the token's actor.
	holder *core.Actor
	// acting is the actor a request would carry before access is read.
	acting *core.Actor
	// tok is the token the request would present, nil for a sign-in.
	tok *core.APIToken
	// refusal is set when the credential would not authenticate at all.
	refusal *core.AccessFactor
}

// ExplainAccess answers whether a subject may perform an action on a task or
// a project, and why; see core.Service.
func (l *Local) ExplainAccess(ctx context.Context, in core.AccessExplainInput) (*core.AccessExplanation, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	caller, err := l.caller(ctx)
	if err != nil {
		return nil, err
	}
	target, err := l.targetOf(ctx, strings.TrimSpace(in.Target))
	if err != nil {
		return nil, err
	}
	action, err := explainedAction(in.Action, target.task != nil)
	if err != nil {
		return nil, err
	}
	var out *core.AccessExplanation
	var subject explainSubject
	err = l.read(ctx, caller, func(tx store.Tx) error {
		ctx, err := l.instanceGroupsIn(ctx, tx)
		if err != nil {
			return err
		}
		if subject, err = l.subjectOf(ctx, tx, strings.TrimSpace(in.Subject)); err != nil {
			return err
		}
		if subject.holder.ID != caller.ID {
			if err := l.mayExplainOther(caller, subject, target); err != nil {
				return err
			}
		}
		out, err = l.explainIn(ctx, tx, subject, target, action)
		return err
	})
	if err != nil {
		return nil, err
	}
	if subject.holder.ID != caller.ID {
		if err := l.auditExplain(ctx, caller, out, target); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// targetOf reads the target the way the caller would read it, so a target
// hidden from the caller answers exactly as one that does not exist.
func (l *Local) targetOf(ctx context.Context, ref string) (explainTarget, error) {
	if parsed, err := core.ParseTaskRef(ref); err == nil {
		task, err := l.getTask(ctx, parsed)
		switch {
		case err == nil:
			project, err := l.homeOf(ctx, task)
			return explainTarget{task: task, project: project}, err
		case parsed.ID == "" || !core.IsKind(err, core.KindNotFound):
			return explainTarget{}, err
		}
	}
	project, err := l.GetProject(ctx, ref)
	if err != nil {
		return explainTarget{}, err
	}
	return explainTarget{project: project}, nil
}

// homeOf is the project of a task the caller has already read.
func (l *Local) homeOf(ctx context.Context, task *core.Task) (*core.Project, error) {
	var out *core.Project
	err := l.store.View(ctx, core.TenantScope{TenantID: task.TenantID}, func(tx store.Tx) error {
		var err error
		out, err = tx.GetProject(ctx, task.ProjectID)
		return err
	})
	return out, err
}

// explainedAction reads the action asked about, defaulting to reading the
// target.
func explainedAction(name string, task bool) (authz.Action, error) {
	allowed, def := projectActions, authz.ActionProjectRead
	if task {
		allowed, def = taskActions, authz.ActionTaskRead
	}
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return def, nil
	}
	if !strings.Contains(name, ".") {
		name = "task." + name
		if !task && slices.Contains(allowed, authz.Action("project."+strings.TrimPrefix(name, "task."))) {
			name = "project." + strings.TrimPrefix(name, "task.")
		}
	}
	if a := authz.Action(name); slices.Contains(allowed, a) {
		return a, nil
	}
	names := make([]string, len(allowed))
	for i, a := range allowed {
		names[i] = string(a)
	}
	return "", core.Invalid("action %q does not apply here; one of %s", name, strings.Join(names, ", ")).
		WithDetail(core.DetailField, "action")
}

// subjectOf resolves the subject into the actor a request would carry: the
// caller as authenticated, a person as their sign-in, a token as the token,
// and an agent named by handle as the widest token it could hold.
func (l *Local) subjectOf(ctx context.Context, tx store.Tx, ref string) (explainSubject, error) {
	if ref == "" {
		return l.selfSubject(ctx, tx)
	}
	if name, ok := strings.CutPrefix(ref, "token:"); ok {
		return l.tokenSubject(ctx, tx, strings.TrimSpace(name))
	}
	actor, err := lookupActor(ctx, tx, ref)
	if core.IsKind(err, core.KindNotFound) {
		if sub, terr := l.tokenSubject(ctx, tx, ref); terr == nil {
			return sub, nil
		}
	}
	if err != nil {
		return explainSubject{}, err
	}
	if actor.Kind == core.ActorAgent {
		return l.agentSubject(ctx, tx, actor)
	}
	return personSubject(ctx, tx, actor)
}

// selfSubject is the caller exactly as this request authenticated it.
func (l *Local) selfSubject(ctx context.Context, tx store.Tx) (explainSubject, error) {
	raw, err := core.RequireActor(ctx)
	if err != nil {
		return explainSubject{}, err
	}
	acting := *raw
	acting.Projects, acting.Levels, acting.LevelsOn, acting.Sight, acting.SightOn = nil, nil, false, nil, false
	holder, err := tx.GetActor(ctx, raw.ID)
	if core.IsKind(err, core.KindNotFound) {
		holder, err = raw, nil
	}
	if err != nil {
		return explainSubject{}, err
	}
	out := explainSubject{holder: holder, acting: &acting}
	if out.tok, err = presentedBy(tx, raw).token(ctx); err != nil {
		return explainSubject{}, err
	}
	out.desc = core.AccessSubject{Kind: subjectKind(holder), ActorID: holder.ID, Handle: holder.Handle,
		Credential: "this request's own credential"}
	if out.tok != nil {
		out.desc.Kind, out.desc.TokenID, out.desc.TokenName = "token", out.tok.ID, out.tok.Name
		out.desc.Credential = "the token this request presented"
	}
	return out, nil
}

// personSubject is a person as their sign-in would act.
func personSubject(ctx context.Context, tx store.Tx, person *core.Actor) (explainSubject, error) {
	out := explainSubject{holder: person, desc: core.AccessSubject{Kind: "person", ActorID: person.ID, // #nosec G101 -- names a kind of sign-in, not a credential
		Handle: person.Handle, Credential: "a sign-in: the browser, the terminal over ssh, or tix login"}}
	withdrawn, err := StandingWithdrawn(ctx, tx, person.ID)
	if err != nil {
		return explainSubject{}, err
	}
	role, err := memberRole(ctx, tx, person.ID)
	if err != nil {
		return explainSubject{}, err
	}
	out.acting = core.PersonActor(person.ID, person.TenantID, person.Handle, role)
	if withdrawn {
		out.refusal = &core.AccessFactor{Factor: "standing", Outcome: core.FactorRefuses,
			Summary: person.Handle + " is disabled, in this tenant or on their account, so no credential of theirs works",
			Fix:     "enable " + person.Handle + " again"}
	}
	return out, nil
}

// agentSubject is an agent as the widest token it could hold acts: one
// minted by its owner with every scope, pinned to no project, with no
// ceiling or mode of its own. Its real tokens can only narrow that.
func (l *Local) agentSubject(ctx context.Context, tx store.Tx, agent *core.Actor) (explainSubject, error) {
	widest := &core.APIToken{ID: widestToken, TenantID: agent.TenantID, ActorID: agent.ID, Name: agent.Handle,
		Scopes: []core.Scope{core.ScopeAll}, IssuedBy: agent.OwnerID}
	out, err := l.tokenStandingSubject(ctx, tx, agent, widest)
	out.desc = core.AccessSubject{Kind: "agent", ActorID: agent.ID, Handle: agent.Handle, // #nosec G101 -- describes a token, holds none
		Credential: "the widest token it could hold: every scope, issued by its owner, no pin, ceiling or mode; " +
			"name one of its tokens as token:NAME to explain that token"}
	return out, err
}

// tokenSubject is a token named by identifier or name.
func (l *Local) tokenSubject(ctx context.Context, tx store.Tx, ref string) (explainSubject, error) {
	if ref == "" {
		return explainSubject{}, core.Invalid("name a token after token:").WithDetail(core.DetailField, "subject")
	}
	tok, err := tx.GetToken(ctx, ref)
	if core.IsKind(err, core.KindNotFound) {
		named, lerr := tx.ListLiveTokensByName(ctx, ref)
		switch {
		case lerr != nil:
			return explainSubject{}, lerr
		case len(named) == 0:
			return explainSubject{}, core.NotFound("actor or api token %q", ref)
		case len(named) > 1:
			return explainSubject{}, core.Conflict("%d tokens are named %q; pass the token's identifier", len(named), ref)
		}
		tok, err = &named[0], nil
	}
	if err != nil {
		return explainSubject{}, err
	}
	holder, err := tx.GetActor(ctx, tok.ActorID)
	if err != nil {
		return explainSubject{}, err
	}
	out, err := l.tokenStandingSubject(ctx, tx, holder, tok)
	out.desc = core.AccessSubject{Kind: "token", ActorID: holder.ID, Handle: holder.Handle, TokenID: tok.ID,
		TokenName: tok.Name, Credential: "the token " + tok.Name}
	if err == nil && out.refusal == nil && !tok.Active(l.clock.Now()) {
		state := "expired"
		if tok.Revoked(l.clock.Now()) {
			state = "revoked"
		}
		out.refusal = &core.AccessFactor{Factor: "token", Outcome: core.FactorRefuses, Value: state,
			Summary: "the token " + tok.Name + " is " + state + ", so it authenticates nothing",
			Fix:     "a live token: tix token rotate " + tok.Name + " or tix token create"}
	}
	return out, err
}

// tokenStandingSubject is a token as the verifier would let it act: narrowed
// by TokenStanding to what the people behind it hold today.
func (l *Local) tokenStandingSubject(ctx context.Context, tx store.Tx, holder *core.Actor, tok *core.APIToken) (explainSubject, error) {
	out := explainSubject{holder: holder, tok: tok, acting: core.TokenActor(tok)}
	standing, err := TokenStanding(ctx, tx, tok)
	if err != nil {
		return explainSubject{}, err
	}
	if standing == nil {
		out.refusal = &core.AccessFactor{Factor: "standing", Outcome: core.FactorRefuses,
			Summary: "the token's actor, or a person it answers to, is disabled or no longer a member, so it authenticates nothing",
			Fix:     "the people behind the token enabled and members of the tenant again"}
		return out, nil
	}
	out.acting = core.TokenActor(standing)
	if tok.ID == widestToken {
		out.acting.Handle = holder.Handle
	}
	return out, nil
}

// subjectKind names a stored actor as an explanation does.
func subjectKind(a *core.Actor) string {
	if a.Kind == core.ActorAgent {
		return "agent"
	}
	return "person"
}

// mayExplainOther decides whether the caller may explain somebody else: a
// tenant admin, a manager of the target's project, or the agent's owner.
func (l *Local) mayExplainOther(caller *core.Actor, subject explainSubject, target explainTarget) error {
	if l.policy.Can(caller, authz.ActionTenantAdmin, authz.Resource{TenantID: caller.TenantID}) == nil {
		return nil
	}
	if l.policy.Can(caller, authz.ActionProjectGrant, authz.Resource{TenantID: caller.TenantID,
		ProjectID: target.project.ID}) == nil {
		return nil
	}
	if subject.holder.Kind == core.ActorAgent && subject.holder.OwnerID != "" && subject.holder.OwnerID == caller.ID {
		return nil
	}
	return core.Forbidden("explaining somebody else's access needs a tenant admin, a manager of project %s, "+
		"or the agent's owner", target.project.Key).WithDetail("action", string(authz.ActionProjectGrant))
}

// auditExplain records that the caller explained somebody else's access. An
// entry about a task carries the task, so it reads only to those who may
// read the task.
func (l *Local) auditExplain(ctx context.Context, caller *core.Actor, out *core.AccessExplanation, target explainTarget) error {
	return l.write(ctx, caller, func(m *mutation) error {
		after := map[string]any{"subject": out.Subject.Handle, "target": out.Target.Ref, "action": out.Action,
			"verdict": string(out.Verdict)}
		if out.Subject.TokenName != "" {
			after["token"] = out.Subject.TokenName
		}
		if err := m.Audit("access.explain", "actor", out.Subject.ActorID, nil, after); err != nil {
			return err
		}
		entry := m.audits[len(m.audits)-1]
		entry.ProjectID = target.project.ID
		if target.task != nil {
			entry.TaskID = target.task.ID
		}
		return nil
	})
}

// explainIn computes the verdict exactly as the request would, through the
// same access computation, policy and claim requirement, then breaks it
// down into the factors behind it.
func (l *Local) explainIn(ctx context.Context, tx store.Tx, subject explainSubject, target explainTarget, action authz.Action) (*core.AccessExplanation, error) {
	out := &core.AccessExplanation{Subject: subject.desc, Action: string(action), Factors: []core.AccessFactor{}}
	out.Target = core.AccessTarget{Kind: "project", Ref: target.project.Key, ProjectID: target.project.ID,
		ProjectKey: target.project.Key}
	if target.task != nil {
		out.Target.Kind, out.Target.Ref, out.Target.Level = "task", target.task.Ref, target.task.Level
	}
	acc, err := l.accessWith(ctx, tx, subject.acting, presentedAs(subject.tok))
	if err != nil {
		return nil, err
	}
	if !acc.levelsOn {
		out.Target.Level = ""
	}
	x := &explainer{l: l, tx: tx, subject: subject, target: target, action: action, acc: acc,
		acting: acc.on(subject.acting, l.clock.Now())}
	out.Factors = append(out.Factors, x.features()...)
	if subject.refusal != nil {
		out.Factors = append(out.Factors, *subject.refusal)
		return finish(out, core.AccessRefused), nil
	}
	standing, err := x.context(ctx)
	if err != nil {
		return nil, err
	}
	out.Factors = append(out.Factors, standing...)
	verdict, steps := x.decide()
	out.Factors = append(out.Factors, steps...)
	return finish(out, verdict), nil
}

// finish sets the verdict and names the first refusal.
func finish(out *core.AccessExplanation, verdict core.AccessVerdict) *core.AccessExplanation {
	out.Verdict, out.Allowed = verdict, verdict == core.AccessAllowed
	for i := range out.Factors {
		if out.Factors[i].Outcome == core.FactorRefuses {
			f := out.Factors[i]
			out.Refusal = &f
			break
		}
	}
	if verdict == core.AccessAllowed {
		out.Refusal = nil
	}
	return out
}

// explainer holds what one explanation reads.
type explainer struct {
	l       *Local
	tx      store.Tx
	subject explainSubject
	target  explainTarget
	action  authz.Action
	acc     access
	acting  *core.Actor
}

// decide is the verdict, by the checks a request makes in the order it makes
// them, and the factors those checks read.
func (x *explainer) decide() (core.AccessVerdict, []core.AccessFactor) {
	pre := x.l.policy.Explain(x.acting, x.action, authz.Resource{TenantID: x.acting.TenantID})
	res := authz.Resource{TenantID: x.acting.TenantID, ProjectID: x.target.project.ID}
	if x.target.task != nil {
		res = x.l.taskResource(x.target.task)
	}
	main := x.l.policy.Explain(x.acting, x.action, res)
	var factors []core.AccessFactor
	if pre.Err != nil {
		factors = append(factors, x.steps(pre.Steps)...)
	}
	factors = append(factors, x.steps(main.Steps)...)
	claim := x.claimFactor()
	if claim != nil {
		factors = append(factors, *claim)
	}
	task := x.target.task
	switch {
	case pre.Err != nil:
		return verdictOf(pre.Err), factors
	case task == nil && x.acting.HidesProject(x.target.project.ID):
		return core.AccessHidden, factors
	case main.Err != nil && task != nil && hidesTask(x.acting, task):
		return core.AccessHidden, factors
	case main.Err != nil:
		return verdictOf(main.Err), factors
	case claim != nil && claim.Outcome == core.FactorRefuses:
		return core.AccessRefused, factors
	}
	return core.AccessAllowed, factors
}

// verdictOf is the verdict a refusal amounts to.
func verdictOf(err error) core.AccessVerdict {
	if core.IsKind(err, core.KindNotFound) {
		return core.AccessHidden
	}
	return core.AccessRefused
}

// claimFactor is require_claim on a change to a task, nil where it does not
// apply.
func (x *explainer) claimFactor() *core.AccessFactor {
	task, tok := x.target.task, x.subject.tok
	if task == nil || !claimGuarded[x.action] || tok == nil {
		return nil
	}
	if !tok.RequireClaim {
		return &core.AccessFactor{Factor: "require_claim", Outcome: core.FactorPasses,
			Summary: "the token was not minted with require_claim"}
	}
	if !claimRequired(x.acting, tok, task, x.l.clock.Now()) {
		return &core.AccessFactor{Factor: "require_claim", Outcome: core.FactorPasses,
			Summary: "the token requires a claim, and " + x.subject.holder.Handle + " holds a live one on " + task.Ref}
	}
	return &core.AccessFactor{Factor: "require_claim", Outcome: core.FactorRefuses,
		Summary: "the token requires a claim on " + task.Ref + " before changing it, and " +
			x.subject.holder.Handle + " holds none",
		Fix: "a live claim on " + task.Ref + " held by " + x.subject.holder.Handle + ": tix claim task " + task.Ref}
}

// features names the flags that decide which factors apply.
func (x *explainer) features() []core.AccessFactor {
	flag := func(name core.Feature, on bool, what string) core.AccessFactor {
		f := core.AccessFactor{Factor: "feature", Value: string(name), Outcome: core.FactorNotes,
			Summary: string(name) + " is on, so " + what + " apply"}
		if !on {
			f.Outcome, f.Summary = core.FactorOff, string(name)+" is off, so "+what+" do not apply"
		}
		return f
	}
	return []core.AccessFactor{
		flag(core.FeatureTaskAccessLevels, x.acc.levelsOn, "task levels and ceilings"),
		flag(core.FeatureAgentVisibility, x.acc.sightOn, "visibility modes"),
	}
}

// context is the standing the decision reads: the tenant role, the token,
// the project's restriction and the deciding grant, the ceiling and the
// visibility modes.
func (x *explainer) context(ctx context.Context) ([]core.AccessFactor, error) {
	var out []core.AccessFactor
	role, err := x.roleFactors(ctx)
	if err != nil {
		return nil, err
	}
	out = append(out, role...)
	grant, err := x.grantFactors(ctx)
	if err != nil {
		return nil, err
	}
	out = append(out, grant...)
	if x.acc.levelsOn {
		ceiling, err := x.ceilingFactors(ctx)
		if err != nil {
			return nil, err
		}
		out = append(out, ceiling...)
	}
	if x.acc.sightOn {
		modes, err := x.modeFactors(ctx)
		if err != nil {
			return nil, err
		}
		out = append(out, modes...)
	}
	return out, nil
}

// roleFactors are the tenant role and, for a token, what the token carries.
func (x *explainer) roleFactors(ctx context.Context) ([]core.AccessFactor, error) {
	holder := x.subject.holder
	role, err := memberRole(ctx, x.tx, holder.ID)
	if err != nil {
		return nil, err
	}
	f := core.AccessFactor{Factor: "tenant_role", Outcome: core.FactorNotes, Value: string(role)}
	switch role {
	case "":
		f.Summary = holder.Handle + " is not a member of the tenant"
	case core.RoleAdmin:
		f.Summary = holder.Handle + " is a tenant admin: no grant, restriction or ceiling narrows them"
	default:
		f.Summary = holder.Handle + " is a " + string(role) + " of the tenant"
	}
	if role != "" {
		source, _, err := x.tx.MemberRoleSource(ctx, holder.ID)
		if err != nil && !core.IsKind(err, core.KindNotFound) {
			return nil, err
		}
		if source != "" {
			f.Source = "mapped from their groups at " + providerName(ctx, x.tx, source)
			f.Summary += ", " + f.Source
		}
	}
	out := []core.AccessFactor{f}
	tok := x.subject.tok
	if tok == nil {
		return out, nil
	}
	scopes := make([]string, len(x.acting.Scopes))
	for i, s := range x.acting.Scopes {
		scopes[i] = string(s)
	}
	carries := core.AccessFactor{Factor: "token", Outcome: core.FactorNotes, Value: strings.Join(scopes, " "),
		Summary: "the token carries " + strings.Join(scopes, ", ") + " after its people's roles narrow it"}
	if tok.ID == widestToken {
		carries.Summary = "the widest token " + holder.Handle + " could hold carries " + strings.Join(scopes, ", ")
	}
	out = append(out, carries)
	if tok.ProjectID != "" {
		key := tok.ProjectID
		if p, err := x.tx.GetProject(ctx, tok.ProjectID); err == nil {
			key = p.Key
		}
		out = append(out, core.AccessFactor{Factor: "token", Outcome: core.FactorNotes, Value: key,
			Summary: "the token is pinned to project " + key})
	}
	people := tokenAnswersTo(holder, tok)
	for _, id := range people {
		name := id
		if p, err := x.tx.GetActor(ctx, id); err == nil {
			name = p.Handle
		}
		out = append(out, core.AccessFactor{Factor: "token", Outcome: core.FactorNotes, Value: name,
			Summary: "the token answers to " + name + ": it does no more in any project than they may"})
	}
	return out, nil
}

// grantFactors are the project's restriction and the rule deciding the
// subject's role there.
func (x *explainer) grantFactors(ctx context.Context) ([]core.AccessFactor, error) {
	p := x.target.project
	restricted := core.AccessFactor{Factor: "restricted", Outcome: core.FactorNotes, Value: "no",
		Summary: "project " + p.Key + " is not restricted"}
	if p.Restricted {
		restricted.Value = "yes"
		restricted.Summary = "project " + p.Key + " is restricted: only tenant admins and the subjects of its grants see it"
	}
	out := []core.AccessFactor{restricted}
	if !mayBeNarrowed(x.acting) {
		return append(out, core.AccessFactor{Factor: "grant", Outcome: core.FactorNotes, Value: "admin",
			Summary: "no grant decides a tenant admin's role"}), nil
	}
	own, err := x.grantFactor(ctx, x.subject.holder, true)
	if err != nil {
		return nil, err
	}
	out = append(out, own)
	if x.subject.tok == nil {
		return out, nil
	}
	for _, id := range tokenAnswersTo(x.subject.holder, x.subject.tok) {
		person, err := x.tx.GetActor(ctx, id)
		if err != nil {
			return nil, err
		}
		theirs, err := x.grantFactor(ctx, person, false)
		if err != nil {
			return nil, err
		}
		out = append(out, theirs)
	}
	held := x.acting.Projects[p.ID]
	if held != nil {
		out = append(out, core.AccessFactor{Factor: "grant", Outcome: core.FactorNotes,
			Value:   string(core.ProjectRoleFor(held)),
			Summary: "together that leaves the token the scopes of a " + string(core.ProjectRoleFor(held)) + " on " + p.Key})
	}
	return out, nil
}

// grantFactor is the rule deciding one actor's role in the target project,
// with the grant and the group behind it.
func (x *explainer) grantFactor(ctx context.Context, who *core.Actor, subject bool) (core.AccessFactor, error) {
	p := x.target.project
	found, err := x.tx.ProjectStanding(ctx, who.ID)
	if err != nil {
		return core.AccessFactor{}, err
	}
	role, from := authz.ProjectStanding{Restricted: found.Restricted, Direct: found.Direct,
		Groups: found.Groups}.Decides(p.ID)
	f := core.AccessFactor{Factor: "grant", Outcome: core.FactorNotes, Value: string(role)}
	whose := who.Handle
	if !subject {
		whose = who.Handle + ", whom the token answers to,"
	}
	switch from {
	case authz.RoleFromDirect:
		f.Source = "grant to " + who.Handle
		subj := grantSubjectOf(&core.ProjectGrant{ProjectID: p.ID, ActorID: who.ID})
		if g, err := x.tx.GetProjectGrant(ctx, p.ID, subj); err == nil && g.Source != "" {
			f.Source += " (mapped from their groups at " + providerName(ctx, x.tx, g.Source) + ")"
		}
		f.Summary = "a grant to " + who.Handle + " makes " + whose + " a " + string(role) + " of " + p.Key
	case authz.RoleFromGroup:
		groups, err := x.groupGrants(ctx, who.ID, role)
		if err != nil {
			return core.AccessFactor{}, err
		}
		f.Source = strings.Join(groups, "; ")
		f.Summary = "a grant to " + f.Source + " makes " + whose + " a " + string(role) + " of " + p.Key
	case authz.RoleFromRestricted:
		f.Value = string(core.ProjectRoleNone)
		f.Summary = "nothing grants " + whose + " a role on restricted project " + p.Key + ", so it is hidden"
	default:
		f.Value = ""
		f.Summary = "no grant on " + p.Key + " names " + whose + " or their groups, so their tenant role decides there"
	}
	return f, nil
}

// groupGrants names the grants to the actor's groups on the target project
// that carry the deciding role, each with where the actor's membership came
// from.
func (x *explainer) groupGrants(ctx context.Context, actorID string, role core.ProjectRole) ([]string, error) {
	origins, err := x.tx.GroupOrigins(ctx, actorID)
	if err != nil {
		return nil, err
	}
	from := map[string][]string{}
	for _, o := range origins {
		from[o.Key] = append(from[o.Key], o.Source)
	}
	grants, err := x.tx.ListProjectGrants(ctx, x.target.project.ID)
	if err != nil {
		return nil, err
	}
	providers, err := x.tx.ListSSOProviders(ctx)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, g := range grants {
		sources, member := from[core.GroupKey(g.Group)]
		if g.Group == "" || !member || g.Role != role {
			continue
		}
		var names []string
		for _, s := range sources {
			names = append(names, originName(s, providers))
		}
		out = append(out, "group:"+g.Group+" (from "+strings.Join(names, " and ")+")")
	}
	return out, nil
}

// originName words where a group membership came from.
func originName(source string, providers []core.SSOProvider) string {
	id, ok := strings.CutPrefix(source, "sso:")
	if !ok {
		return "SCIM"
	}
	for _, p := range providers {
		if p.ID == id {
			return providerWord(p)
		}
	}
	return "an SSO provider since removed"
}

// ceilingFactors are the ceiling in the target project and what made it.
func (x *explainer) ceilingFactors(ctx context.Context) ([]core.AccessFactor, error) {
	p := x.target.project
	effective := x.acting.Levels.For(p.ID)
	if x.acting.Levels == nil {
		effective = core.LevelRestricted
	}
	roles, err := x.tx.RoleCeilings(ctx)
	if err != nil {
		return nil, err
	}
	var parts []string
	if !x.acting.HasScope(core.ScopeTenantAdmin) {
		own, err := x.memberCeilingSource(ctx, roles, x.subject.holder, scopeRole(x.acting))
		if err != nil {
			return nil, err
		}
		parts = append(parts, own)
	} else {
		parts = append(parts, x.subject.holder.Handle+" reaches every level as a tenant admin")
	}
	if tok := x.subject.tok; tok != nil {
		for _, id := range tokenAnswersTo(x.subject.holder, tok) {
			person, err := x.tx.GetActor(ctx, id)
			if err != nil {
				return nil, err
			}
			theirs, err := x.memberCeilingSource(ctx, roles, person, "")
			if err != nil {
				return nil, err
			}
			parts = append(parts, "held to "+theirs)
		}
		if tok.Ceiling != "" {
			parts = append(parts, "the token caps every project at "+string(tok.Ceiling))
		}
	}
	f := core.AccessFactor{Factor: "ceiling", Outcome: core.FactorNotes, Value: string(effective),
		Source:  strings.Join(parts, "; "),
		Summary: "the ceiling on " + p.Key + " is " + string(effective)}
	out := []core.AccessFactor{f}
	if task := x.target.task; task != nil {
		out = append(out, core.AccessFactor{Factor: "level", Outcome: core.FactorNotes, Value: string(task.Level),
			Summary: task.Ref + " is " + string(task.Level)})
	}
	return out, nil
}

// memberCeilingSource words one actor's ceiling in the target project and
// where it came from, through the same rules memberLevels applies.
func (x *explainer) memberCeilingSource(ctx context.Context, roles map[core.Role]core.AccessLevel, who *core.Actor, fallback core.Role) (string, error) {
	p := x.target.project
	mc, err := memberCeilingOf(ctx, x.tx, roles, who.ID, fallback)
	if err != nil {
		return "", err
	}
	if mc.role == core.RoleAdmin {
		return who.Handle + ", a tenant admin, who reaches every level", nil
	}
	tenant := string(mc.tenant) + " from the " + string(mc.role) + " role's default"
	if _, set := roles[mc.role]; set && !mc.own {
		tenant = string(mc.tenant) + " from the tenant's " + string(mc.role) + " ceiling"
	}
	if mc.own {
		_, source, err := x.tx.MemberCeilingSource(ctx, who.ID)
		if err != nil {
			return "", err
		}
		tenant = string(mc.tenant) + " from their member ceiling, " + ceilingWriter(ctx, x.tx, source)
	}
	level, from := grantCeilingIn(mc.tenant, mc.standing, p.ID)
	switch from {
	case ceilingFromGrant:
		return fmt.Sprintf("%s reaches %s through their grant on %s", who.Handle, level, p.Key), nil
	case ceilingFromGroup:
		return fmt.Sprintf("%s reaches %s through the highest ceiling of their groups' grants on %s", who.Handle, level, p.Key), nil
	}
	return who.Handle + " reaches " + tenant, nil
}

// ceilingWriter words what wrote a member ceiling.
func ceilingWriter(ctx context.Context, tx store.Tx, source string) string {
	switch source {
	case "":
		return "set by hand"
	case "scim":
		return "mapped from their SCIM groups"
	}
	return "mapped from their groups at " + providerName(ctx, tx, source)
}

// providerName words the provider a sso:ID source names.
func providerName(ctx context.Context, tx store.Tx, source string) string {
	if p, err := tx.GetSSOProvider(ctx, strings.TrimPrefix(source, "sso:")); err == nil {
		return providerWord(*p)
	}
	return "an SSO provider since removed"
}

// providerWord names a provider as an explanation does: an instance provider
// the tenant opted in to, or the tenant's own.
func providerWord(p core.SSOProvider) string {
	if p.Instance != nil {
		return "instance provider " + p.Key
	}
	return "SSO provider " + p.Key
}

// modeFactors are the visibility modes that apply and what they read of the
// task.
func (x *explainer) modeFactors(ctx context.Context) ([]core.AccessFactor, error) {
	own, err := x.tx.ActorVisibility(ctx, x.subject.holder.ID)
	if err != nil {
		return nil, err
	}
	parts := []string{x.subject.holder.Handle + "'s own mode is " + string(own.Or())}
	if tok := x.subject.tok; tok != nil {
		parts = append(parts, "the token's is "+string(tok.Visibility.Or()))
	}
	f := core.AccessFactor{Factor: "visibility_mode", Outcome: core.FactorNotes, Value: x.acting.Sight.Mode(),
		Source:  strings.Join(parts, "; "),
		Summary: "the visibility mode that applies is " + x.acting.Sight.Mode()}
	return []core.AccessFactor{f}, nil
}

// steps turns the policy's trace into factors, each refusal with what would
// change it.
func (x *explainer) steps(steps []authz.Step) []core.AccessFactor {
	out := make([]core.AccessFactor, 0, len(steps))
	for _, s := range steps {
		f := core.AccessFactor{Factor: string(s.Kind), Outcome: core.FactorPasses, Summary: s.Reason}
		switch {
		case s.Err != nil:
			f.Outcome, f.Fix = core.FactorRefuses, x.fix(s.Kind)
		case s.Final:
			f.Outcome = core.FactorAllows
		}
		x.word(&f, s)
		out = append(out, f)
	}
	return out
}

// word adds to a policy step what the policy read for it.
func (x *explainer) word(f *core.AccessFactor, s authz.Step) {
	p, task := x.target.project, x.target.task
	switch s.Kind {
	case authz.StepLevel:
		if !x.acc.levelsOn {
			f.Outcome, f.Summary = core.FactorOff, "task levels are off, so no ceiling hides "+task.Ref
			return
		}
		f.Value = string(task.Level)
		f.Summary = fmt.Sprintf("%s is %s and the ceiling on %s is %s", task.Ref, task.Level, p.Key,
			x.acting.Levels.For(p.ID))
	case authz.StepVisibility:
		if !x.acc.sightOn {
			f.Outcome, f.Summary = core.FactorOff, "visibility modes are off, so no mode hides "+task.Ref
			return
		}
		f.Value = x.acting.Sight.Mode()
		f.Summary = x.modeReading(task) + ", under the mode " + x.acting.Sight.Mode()
	case authz.StepProject:
		f.Value = string(core.ProjectRoleFor(x.acting.Projects[p.ID]))
	case authz.StepScope, authz.StepProjectRole:
		scope, _ := x.action.Scope()
		f.Value = string(scope)
		f.Summary += ": " + string(scope)
	}
}

// modeReading says which condition of the visibility modes admits or hides
// the task.
func (x *explainer) modeReading(task *core.Task) string {
	facts := core.FactsOf(task, x.l.clock.Now())
	me := x.acting.ID
	switch {
	case facts.HolderID == me:
		return "the subject holds a live claim on " + task.Ref
	case facts.CreatorID == me:
		return "the subject created " + task.Ref
	}
	var said []string
	if x.acting.Sight.Narrowed() && x.acting.Sight.Claimable {
		if facts.Claimable {
			said = append(said, task.Ref+" is open to a claim")
		} else {
			said = append(said, task.Ref+" is not open to a claim (held, finished, snoozed or blocked)")
		}
	}
	if x.acting.Sight.Narrowed() && x.acting.Sight.Assigned {
		if facts.AssigneeID == me {
			said = append(said, task.Ref+" is assigned to the subject")
		} else {
			said = append(said, task.Ref+" is not assigned to the subject")
		}
	}
	if len(said) == 0 {
		return "no mode narrows the subject"
	}
	return strings.Join(said, " and ")
}

// fix is what would change a refusal of one kind.
func (x *explainer) fix(kind authz.StepKind) string {
	p, who := x.target.project, x.subject.holder.Handle
	scope, _ := x.action.Scope()
	switch kind {
	case authz.StepPin:
		if x.action.ProjectConfinable() {
			return "a token pinned to project " + p.Key + ", or one pinned to none"
		}
		return "a token pinned to no project"
	case authz.StepEveryProject:
		return "nothing in any project hidden from " + who
	case authz.StepLevel:
		return x.levelFix()
	case authz.StepVisibility:
		switch {
		case x.acting.Sight.Narrowed() && x.acting.Sight.Assigned:
			return "assign " + x.target.task.Ref + " to " + who + ", or the visibility mode grant"
		default:
			return x.target.task.Ref + " open to a claim, or the visibility mode grant"
		}
	case authz.StepProject:
		return "a grant on project " + p.Key + " to " + who + ", or to a group they are in, with a role other than none"
	case authz.StepProjectRole:
		return fmt.Sprintf("a grant of %s on project %s", lowestRoleWith(scope), p.Key)
	case authz.StepScope:
		if x.subject.tok != nil {
			return "a token carrying " + string(scope)
		}
		if x.action.ProjectGranted() {
			return fmt.Sprintf("a grant of %s on project %s, or a tenant role carrying %s", lowestRoleWith(scope), p.Key, scope)
		}
		return "a tenant role carrying " + string(scope)
	}
	return ""
}

// levelFix names the ceiling that would reach the task, and the holder that
// would have to carry it.
func (x *explainer) levelFix() string {
	p, task, who := x.target.project, x.target.task, x.subject.holder.Handle
	want := "a grant with ceiling " + string(task.Level) + " on project " + p.Key + " to " + who +
		", or a member ceiling of " + string(task.Level)
	if tok := x.subject.tok; tok != nil {
		if tok.Ceiling != "" && tok.Ceiling.Rank() < task.Level.Rank() {
			return "a token with no ceiling below " + string(task.Level)
		}
		if len(tokenAnswersTo(x.subject.holder, tok)) > 0 {
			want += ", for " + who + " and for every person the token answers to"
		}
	}
	return want
}

// lowestRoleWith is the least project role carrying the scope.
func lowestRoleWith(scope core.Scope) core.ProjectRole {
	for _, r := range core.ProjectRoles[1:] {
		if slices.Contains(r.Scopes(), scope) {
			return r
		}
	}
	return core.ProjectRoleManager
}
