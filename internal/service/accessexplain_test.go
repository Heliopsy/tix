// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// explainFixture is the level fixture with an agent "bot" owned by mo, an
// admin member "ada", and a single sign-on provider.
type explainFixture struct {
	*levelFixture
	bot, adaA *core.Actor
	ada       context.Context
	provider  core.SSOProvider
}

func newExplainFixture(t *testing.T) *explainFixture {
	t.Helper()
	f := &explainFixture{levelFixture: newLevelFixture(t), bot: &core.Actor{Kind: core.ActorAgent, Handle: "bot"}}
	f.adaA = seedTaskActor(t, f.l, f.scope, "ada", core.RoleAdmin)
	f.ada = taskContext(f.adaA)
	f.provider = core.SSOProvider{Key: "kc", Kind: core.SSOKindOIDC, DisplayName: "Keycloak", Enabled: true,
		DefaultRole: core.RoleViewer, Issuer: "https://id.example.com", ClientID: "tix",
		SealedSecret: "sealed", SecretNonce: "nonce", SecretHint: "abcd"}
	f.store(t, func(ctx context.Context, tx store.Tx) error {
		if err := tx.AddMember(ctx, &core.Membership{ActorID: f.adaA.ID, Role: core.RoleAdmin}); err != nil {
			return err
		}
		if err := tx.CreateActor(ctx, f.bot); err != nil {
			return err
		}
		if err := tx.AddMember(ctx, &core.Membership{ActorID: f.bot.ID, Role: core.RoleMember}); err != nil {
			return err
		}
		if err := tx.SetActorOwner(ctx, f.bot.ID, f.moA.ID); err != nil {
			return err
		}
		return tx.CreateSSOProvider(ctx, &f.provider)
	})
	f.bot.OwnerID = f.moA.ID
	return f
}

// mintToken stores a token for the actor issued by issuer, shaped by edit.
func (f *explainFixture) mintToken(t *testing.T, actorID, issuer, name string, edit func(*core.APIToken)) *core.APIToken {
	t.Helper()
	minted, err := auth.MintAPIToken(f.l.clock, f.scope.TenantID, core.CreateTokenInput{Name: name, ActorID: actorID,
		Scopes: []core.Scope{core.ScopeAll}})
	if err != nil {
		t.Fatal(err)
	}
	row := minted.Issued.APIToken
	row.IssuedBy = issuer
	if edit != nil {
		edit(&row)
	}
	f.store(t, func(ctx context.Context, tx store.Tx) error { return tx.CreateToken(ctx, &row, minted.Hash) })
	return &row
}

// tokenContext is a request authenticated by the token, built the way the
// server's credential lookup and verifier build it.
func (f *explainFixture) tokenContext(t *testing.T, tok *core.APIToken) context.Context {
	t.Helper()
	var actor *core.Actor
	if err := f.l.store.View(context.Background(), f.scope, func(tx store.Tx) error {
		standing, err := TokenStanding(context.Background(), tx, tok)
		if err != nil || standing == nil {
			t.Fatalf("token %s has no standing: %v", tok.Name, err)
		}
		actor = core.TokenActor(standing)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return taskContext(actor)
}

// newTask creates a task in the project at the level, assigned as named.
func (f *explainFixture) newTask(t *testing.T, project string, level core.AccessLevel, assignee string) *core.Task {
	t.Helper()
	task := mustCreateTask(t, f.l, f.admin, core.CreateTaskInput{Title: "cell", ProjectRef: project,
		AssigneeActorID: assignee})
	f.setLevel(t, task, level)
	return task
}

// explainSubjectCase is one subject: how an explanation names it and the
// request it stands for.
type explainSubjectCase struct {
	name string
	ref  string
	ctx  context.Context
}

// explainScenario is one tenant set-up, the subjects to ask about and the
// task each cell gets.
type explainScenario struct {
	name     string
	setup    func(t *testing.T, f *explainFixture) []explainSubjectCase
	project  string
	level    core.AccessLevel
	assignee string
}

var explainedActions = []string{"read", "update", "transition", "claim", "delete"}

// perform runs the real request an action names and reports its verdict.
func perform(t *testing.T, l *Local, ctx context.Context, action string, task *core.Task) core.AccessVerdict {
	t.Helper()
	ref := core.TaskRef{ID: task.ID}
	title := "changed"
	var err error
	switch action {
	case "read":
		_, err = l.GetTask(ctx, ref)
	case "update":
		_, err = l.UpdateTask(ctx, ref, core.UpdateTaskInput{Title: &title})
	case "transition":
		_, err = l.TransitionTask(ctx, ref, core.TransitionInput{To: "doing"})
	case "claim":
		_, err = l.ClaimTask(ctx, ref, core.ClaimInput{})
	case "delete":
		err = l.DeleteTask(ctx, ref, core.DeleteTaskInput{})
	}
	switch {
	case err == nil:
		return core.AccessAllowed
	case core.IsKind(err, core.KindNotFound):
		return core.AccessHidden
	case core.IsKind(err, core.KindForbidden):
		return core.AccessRefused
	}
	t.Fatalf("%s answered %v, which says nothing about access", action, err)
	return ""
}

func explainScenarios() []explainScenario {
	member := func(f *explainFixture) explainSubjectCase { return explainSubjectCase{"mo", "mo", f.mo} }
	viewer := func(f *explainFixture) explainSubjectCase { return explainSubjectCase{"vi", "vi", f.vi} }
	admin := func(f *explainFixture) explainSubjectCase { return explainSubjectCase{"ada", "ada", f.ada} }
	agent := func(t *testing.T, f *explainFixture) explainSubjectCase {
		widest := f.mintToken(t, f.bot.ID, f.moA.ID, "widest", nil)
		return explainSubjectCase{"bot", "bot", f.tokenContext(t, widest)}
	}
	token := func(t *testing.T, f *explainFixture, name string, edit func(*core.APIToken)) explainSubjectCase {
		tok := f.mintToken(t, f.bot.ID, f.moA.ID, name, edit)
		return explainSubjectCase{"token " + name, "token:" + name, f.tokenContext(t, tok)}
	}
	return []explainScenario{
		{name: "every flag off", project: "infra", level: core.LevelRestricted,
			setup: func(t *testing.T, f *explainFixture) []explainSubjectCase {
				return []explainSubjectCase{member(f), viewer(f), agent(t, f),
					token(t, f, "reader", func(tok *core.APIToken) { tok.Scopes = []core.Scope{core.ScopeTaskRead} })}
			}},
		{name: "levels on, a confidential task", project: "infra", level: core.LevelConfidential,
			setup: func(t *testing.T, f *explainFixture) []explainSubjectCase {
				f.levels(t, true)
				return []explainSubjectCase{member(f), viewer(f), admin(f), agent(t, f),
					token(t, f, "capped", func(tok *core.APIToken) { tok.Ceiling = core.LevelInternal })}
			}},
		{name: "a member ceiling below the task", project: "infra", level: core.LevelInternal,
			setup: func(t *testing.T, f *explainFixture) []explainSubjectCase {
				f.levels(t, true)
				f.store(t, func(ctx context.Context, tx store.Tx) error {
					return tx.SetMemberCeiling(ctx, f.moA.ID, core.LevelPublic)
				})
				return []explainSubjectCase{member(f), agent(t, f)}
			}},
		{name: "a grant with a ceiling on a restricted task", project: "infra", level: core.LevelRestricted,
			setup: func(t *testing.T, f *explainFixture) []explainSubjectCase {
				f.levels(t, true)
				restricted := core.LevelRestricted
				if _, err := f.l.PutProjectGrant(f.admin, "infra", core.ProjectGrantInput{Subject: "mo",
					Role: core.ProjectRoleManager, Ceiling: &restricted}); err != nil {
					t.Fatal(err)
				}
				return []explainSubjectCase{member(f), viewer(f), agent(t, f)}
			}},
		{name: "a restricted project reached through an SSO group", project: "secret", level: core.LevelPublic,
			setup: func(t *testing.T, f *explainFixture) []explainSubjectCase {
				f.restrict(t, "secret", true)
				f.grant(t, "secret", "group:Platform", core.ProjectRoleMember)
				f.store(t, func(ctx context.Context, tx store.Tx) error {
					return tx.SetSSOGroups(ctx, f.viA.ID, f.provider.ID, []string{"platform"})
				})
				return []explainSubjectCase{member(f), viewer(f), admin(f), agent(t, f)}
			}},
		{name: "an assigned agent", project: "infra", level: core.LevelPublic,
			setup: func(t *testing.T, f *explainFixture) []explainSubjectCase {
				f.visibility(t, true)
				f.store(t, func(ctx context.Context, tx store.Tx) error {
					return tx.SetActorVisibility(ctx, f.bot.ID, core.VisibilityAssigned)
				})
				return []explainSubjectCase{agent(t, f), member(f)}
			}},
		{name: "an assigned agent's own task", project: "infra", level: core.LevelPublic, assignee: "bot",
			setup: func(t *testing.T, f *explainFixture) []explainSubjectCase {
				f.visibility(t, true)
				f.store(t, func(ctx context.Context, tx store.Tx) error {
					return tx.SetActorVisibility(ctx, f.bot.ID, core.VisibilityAssigned)
				})
				return []explainSubjectCase{agent(t, f),
					token(t, f, "queue", func(tok *core.APIToken) { tok.Visibility = core.VisibilityClaimable })}
			}},
		{name: "tokens: claim required, pinned, read-only", project: "infra", level: core.LevelPublic,
			setup: func(t *testing.T, f *explainFixture) []explainSubjectCase {
				return []explainSubjectCase{
					token(t, f, "careful", func(tok *core.APIToken) { tok.RequireClaim = true }),
					token(t, f, "elsewhere", func(tok *core.APIToken) { tok.ProjectID = f.secret.ID }),
					token(t, f, "here", func(tok *core.APIToken) { tok.ProjectID = f.infra.ID }),
					token(t, f, "reader", func(tok *core.APIToken) { tok.Scopes = []core.Scope{core.ScopeTaskRead} }),
				}
			}},
	}
}

func (f *explainFixture) visibility(t *testing.T, on bool) {
	t.Helper()
	if _, err := f.l.SetTenantFeature(f.admin, "", core.FeatureAgentVisibility, core.SetTenantFeatureInput{Enabled: on}); err != nil {
		t.Fatal(err)
	}
}

// TestExplainAgreesWithTheRequestItExplains holds every verdict to the
// outcome of performing the action, across roles, grants, groups, ceilings,
// levels, modes, tokens and flags. Every verdict appears at least once.
func TestExplainAgreesWithTheRequestItExplains(t *testing.T) {
	seen := map[core.AccessVerdict]int{}
	for _, sc := range explainScenarios() {
		t.Run(sc.name, func(t *testing.T) {
			f := newExplainFixture(t)
			for _, subject := range sc.setup(t, f) {
				for _, action := range explainedActions {
					task := f.newTask(t, sc.project, sc.level, sc.assignee)
					got, err := f.l.ExplainAccess(f.admin, core.AccessExplainInput{Subject: subject.ref,
						Target: task.Ref, Action: action})
					if err != nil {
						t.Fatalf("%s %s: %v", subject.name, action, err)
					}
					want := perform(t, f.l, subject.ctx, action, task)
					seen[want]++
					if got.Verdict != want {
						t.Errorf("%s %s: explain says %s, the request was %s (refusal %+v)", subject.name, action,
							got.Verdict, want, got.Refusal)
					}
					if (got.Refusal == nil) != (want == core.AccessAllowed) {
						t.Errorf("%s %s: verdict %s with refusal %+v", subject.name, action, want, got.Refusal)
					}
				}
			}
		})
	}
	for _, v := range []core.AccessVerdict{core.AccessAllowed, core.AccessRefused, core.AccessHidden} {
		if seen[v] == 0 {
			t.Errorf("no cell came out %s, so the matrix does not cover it", v)
		}
	}
}

func TestExplainingYourselfOnAHiddenTaskAnswersLikeAnUnknownReference(t *testing.T) {
	f := newExplainFixture(t)
	f.levels(t, true)
	_, unknown := f.l.ExplainAccess(f.vi, core.AccessExplainInput{Target: "infra-999"})
	got, err := f.l.ExplainAccess(f.vi, core.AccessExplainInput{Target: f.hidden.Ref})
	if got != nil || !core.IsKind(err, core.KindNotFound) || !core.IsKind(unknown, core.KindNotFound) {
		t.Fatalf("a hidden task answered %+v, %v; an unknown one %v", got, err, unknown)
	}
	if strings.Contains(err.Error(), f.hidden.Title) || strings.Contains(err.Error(), "level") {
		t.Errorf("the not-found tells something about the task: %v", err)
	}
}

func TestExplainingSomebodyElseNeedsAuthorityAndIsAudited(t *testing.T) {
	f := newExplainFixture(t)
	if _, err := f.l.ExplainAccess(f.vi, core.AccessExplainInput{Subject: "mo", Target: f.infraT.Ref}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("a viewer explained a colleague: %v", err)
	}
	if n := explainAudits(t, f); n != 0 {
		t.Errorf("a refused explanation wrote %d audit entries", n)
	}
	if _, err := f.l.ExplainAccess(f.mo, core.AccessExplainInput{Subject: "bot", Target: f.infraT.Ref}); err != nil {
		t.Errorf("an owner could not explain their agent: %v", err)
	}
	if _, err := f.l.ExplainAccess(f.mo, core.AccessExplainInput{Target: f.infraT.Ref}); err != nil {
		t.Errorf("explaining yourself failed: %v", err)
	}
	if n := explainAudits(t, f); n != 1 {
		t.Errorf("%d access.explain entries, want the owner's one; explaining yourself is not audited", n)
	}
	f.grant(t, "infra", "vi", core.ProjectRoleManager)
	if _, err := f.l.ExplainAccess(f.vi, core.AccessExplainInput{Subject: "mo", Target: f.infraT.Ref}); err != nil {
		t.Errorf("a project manager could not explain a member there: %v", err)
	}
	if _, err := f.l.ExplainAccess(f.vi, core.AccessExplainInput{Subject: "mo", Target: f.secretT.Ref}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("a manager of infra explained a member on another project: %v", err)
	}
}

func TestExplainingSomebodyElseNeverShowsATaskTheCallerCannotRead(t *testing.T) {
	f := newExplainFixture(t)
	f.levels(t, true)
	f.grant(t, "infra", "mo", core.ProjectRoleManager)
	got, err := f.l.ExplainAccess(f.mo, core.AccessExplainInput{Subject: "ada", Target: f.hidden.Ref})
	if got != nil || !core.IsKind(err, core.KindNotFound) {
		t.Fatalf("a manager learned of a task above their ceiling through an admin: %+v, %v", got, err)
	}
	if n := explainAudits(t, f); n != 0 {
		t.Errorf("a not-found explanation wrote %d audit entries", n)
	}
}

func TestExplainNamesTheGroupItsProviderAndTheCeilingThatWouldChangeIt(t *testing.T) {
	f := newExplainFixture(t)
	f.levels(t, true)
	f.restrict(t, "secret", true)
	f.grant(t, "secret", "group:Platform", core.ProjectRoleMember)
	f.store(t, func(ctx context.Context, tx store.Tx) error {
		return tx.SetSSOGroups(ctx, f.viA.ID, f.provider.ID, []string{"platform"})
	})
	f.setLevel(t, f.secretT, core.LevelConfidential)
	got, err := f.l.ExplainAccess(f.admin, core.AccessExplainInput{Subject: "vi", Target: f.secretT.Ref})
	if err != nil {
		t.Fatal(err)
	}
	if got.Verdict != core.AccessHidden || got.Refusal == nil || got.Refusal.Factor != "level" {
		t.Fatalf("verdict %s, refusal %+v", got.Verdict, got.Refusal)
	}
	if !strings.Contains(got.Refusal.Fix, "ceiling confidential on project secret") {
		t.Errorf("the fix does not name the ceiling and project: %q", got.Refusal.Fix)
	}
	grant := factorOf(got, "grant")
	if grant == nil || !strings.Contains(grant.Source, "group:Platform (from SSO provider kc)") {
		t.Errorf("the deciding grant is %+v, want the group and its provider", grant)
	}
	ceiling := factorOf(got, "ceiling")
	if ceiling == nil || ceiling.Value != string(core.LevelInternal) || !strings.Contains(ceiling.Source, "viewer role's default") {
		t.Errorf("the ceiling is %+v, want internal from the viewer role's default", ceiling)
	}
	for _, flag := range got.Factors[:2] {
		if flag.Factor != "feature" {
			t.Errorf("the factors do not open on the flags: %+v", got.Factors[:2])
		}
	}
	if got.Factors[1].Outcome != core.FactorOff {
		t.Errorf("agent visibility is off and reads %s", got.Factors[1].Outcome)
	}
}

func TestExplainListsEveryRefusalWithTheFirstAsTheRefusal(t *testing.T) {
	f := newExplainFixture(t)
	f.levels(t, true)
	f.visibility(t, true)
	f.store(t, func(ctx context.Context, tx store.Tx) error {
		return tx.SetActorVisibility(ctx, f.bot.ID, core.VisibilityAssigned)
	})
	got, err := f.l.ExplainAccess(f.mo, core.AccessExplainInput{Subject: "bot", Target: f.hidden.Ref})
	if !core.IsKind(err, core.KindNotFound) {
		t.Fatalf("mo cannot read the restricted task, yet explained it: %+v %v", got, err)
	}
	task := f.newTask(t, "infra", core.LevelConfidential, "")
	got, err = f.l.ExplainAccess(f.mo, core.AccessExplainInput{Subject: "bot", Target: task.Ref})
	if err != nil {
		t.Fatal(err)
	}
	var refusing []string
	for _, x := range got.Factors {
		if x.Outcome == core.FactorRefuses {
			refusing = append(refusing, x.Factor)
		}
	}
	if strings.Join(refusing, ",") != "visibility" || got.Refusal.Factor != "visibility" {
		t.Errorf("refusing factors %v, refusal %+v; the bot reaches confidential as mo does", refusing, got.Refusal)
	}
	if !strings.Contains(got.Refusal.Fix, "assign "+task.Ref+" to bot") {
		t.Errorf("the fix is %q", got.Refusal.Fix)
	}
}

func factorOf(e *core.AccessExplanation, name string) *core.AccessFactor {
	for i := range e.Factors {
		if e.Factors[i].Factor == name {
			return &e.Factors[i]
		}
	}
	return nil
}

func explainAudits(t *testing.T, f *explainFixture) int {
	t.Helper()
	n := 0
	if err := f.l.store.View(context.Background(), f.scope, func(tx store.Tx) error {
		entries, err := tx.ListAudit(context.Background(), core.AuditFilter{Page: core.Page{Limit: 1000}})
		for _, e := range entries {
			if e.Action == "access.explain" {
				n++
			}
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return n
}
