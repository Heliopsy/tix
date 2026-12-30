// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// sightFixture is the access fixture with an agent "bot" owned by mo, a
// token for it, a task assigned to it and one mo holds a claim on.
type sightFixture struct {
	*levelFixture
	bot              *core.Actor
	tok              *core.Actor
	assigned, heldMo *core.Task
}

func newSightFixture(t *testing.T) *sightFixture {
	t.Helper()
	f := &sightFixture{levelFixture: newLevelFixture(t), bot: &core.Actor{Kind: core.ActorAgent, Handle: "bot"}}
	f.store(t, func(ctx context.Context, tx store.Tx) error {
		if err := tx.CreateActor(ctx, f.bot); err != nil {
			return err
		}
		if err := tx.AddMember(ctx, &core.Membership{ActorID: f.bot.ID, Role: core.RoleMember}); err != nil {
			return err
		}
		return tx.SetActorOwner(ctx, f.bot.ID, f.moA.ID)
	})
	f.tok = ownToken(t, f.l, f.scope, f.bot.ID, "bot-token", core.RoleMember.Scopes())
	f.assigned = mustCreateTask(t, f.l, f.admin, core.CreateTaskInput{Title: "for the bot", ProjectRef: "infra",
		AssigneeActorID: "bot"})
	f.heldMo = mustCreateTask(t, f.l, f.admin, core.CreateTaskInput{Title: "mo is on it", ProjectRef: "infra"})
	if _, err := f.l.ClaimTask(f.mo, core.TaskRef{ID: f.heldMo.ID}, core.ClaimInput{}); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *sightFixture) visibility(t *testing.T, on bool) {
	t.Helper()
	if _, err := f.l.SetTenantFeature(f.admin, "", core.FeatureAgentVisibility, core.SetTenantFeatureInput{Enabled: on}); err != nil {
		t.Fatalf("turning visibility %v: %v", on, err)
	}
}

func (f *sightFixture) agentMode(t *testing.T, mode core.VisibilityMode) {
	t.Helper()
	f.store(t, func(ctx context.Context, tx store.Tx) error { return tx.SetActorVisibility(ctx, f.bot.ID, mode) })
}

func (f *sightFixture) tokenMode(t *testing.T, mode core.VisibilityMode) {
	t.Helper()
	f.store(t, func(ctx context.Context, tx store.Tx) error { return tx.SetTokenVisibility(ctx, f.tok.TokenID, mode) })
}

func (f *sightFixture) titles(t *testing.T) []string {
	t.Helper()
	titles, _ := visibleTitles(t, f.l, taskContext(f.tok), core.TaskFilter{ProjectKeys: []string{"infra"}})
	slices.Sort(titles)
	return titles
}

func TestModesAreIgnoredWhileTheFlagIsOffAndNarrowWhenOn(t *testing.T) {
	f := newSightFixture(t)
	every := []string{"board minutes", "for the bot", "mo is on it", "open work"}
	f.agentMode(t, core.VisibilityAssigned)
	if got := f.titles(t); !slices.Equal(got, every) {
		t.Fatalf("with the flag off the agent sees %v, want %v", got, every)
	}
	f.visibility(t, true)
	cases := []struct {
		agent, token core.VisibilityMode
		want         []string
	}{
		{core.VisibilityGrant, core.VisibilityGrant, every},
		{core.VisibilityAssigned, core.VisibilityGrant, []string{"for the bot"}},
		{core.VisibilityClaimable, core.VisibilityGrant, []string{"board minutes", "for the bot", "open work"}},
		{core.VisibilityGrant, core.VisibilityClaimable, []string{"board minutes", "for the bot", "open work"}},
		{core.VisibilityClaimable, core.VisibilityAssigned, []string{"for the bot"}},
		{core.VisibilityAssigned, core.VisibilityGrant, []string{"for the bot"}},
	}
	for _, tc := range cases {
		f.agentMode(t, tc.agent)
		f.tokenMode(t, tc.token)
		if got := f.titles(t); !slices.Equal(got, tc.want) {
			t.Errorf("agent %s, token %s: sees %v, want %v", tc.agent, tc.token, got, tc.want)
		}
	}
	f.visibility(t, false)
	if got := f.titles(t); !slices.Equal(got, every) {
		t.Errorf("turning the flag off again still narrows the agent: %v", got)
	}
}

func TestATokenNeverWidensItsAgentsMode(t *testing.T) {
	f := newSightFixture(t)
	f.visibility(t, true)
	f.agentMode(t, core.VisibilityAssigned)
	f.tokenMode(t, core.VisibilityClaimable)
	if _, err := f.l.UpdateTask(f.admin, core.TaskRef{ID: f.assigned.ID}, core.UpdateTaskInput{}); err != nil {
		t.Fatal(err)
	}
	blocked := mustCreateTask(t, f.l, f.admin, core.CreateTaskInput{Title: "assigned but waiting", ProjectRef: "infra",
		AssigneeActorID: "bot"})
	if err := f.l.AddDependency(f.admin, core.TaskRef{ID: blocked.ID}, core.TaskRef{ID: f.infraT.ID}); err != nil {
		t.Fatal(err)
	}
	if got := f.titles(t); slices.Contains(got, blocked.Title) {
		t.Errorf("a claimable token saw an assigned task nobody could claim: %v", got)
	}
	f.tokenMode(t, core.VisibilityGrant)
	if got := f.titles(t); !slices.Contains(got, blocked.Title) {
		t.Errorf("an assigned agent lost a task assigned to it: %v", got)
	}
}

func TestATaskOutsideTheModeIsMissingEverywhere(t *testing.T) {
	f := newSightFixture(t)
	f.levels(t, false)
	f.visibility(t, true)
	f.agentMode(t, core.VisibilityAssigned)
	bot := taskContext(f.tok)
	hidden := f.infraT
	if _, err := f.l.AddComment(f.admin, core.TaskRef{ID: hidden.ID}, "@bot have a look"); err != nil {
		t.Fatal(err)
	}
	if err := f.l.AddDependency(f.admin, core.TaskRef{ID: f.assigned.ID}, core.TaskRef{ID: hidden.ID}); err != nil {
		t.Fatal(err)
	}

	t.Run("direct fetch answers like an unknown task", func(t *testing.T) {
		_, hiddenErr := f.l.GetTask(bot, core.MustParseTaskRef(hidden.Ref))
		_, unknownErr := f.l.GetTask(bot, core.MustParseTaskRef("infra-99"))
		if !core.IsKind(hiddenErr, core.KindNotFound) ||
			strings.ReplaceAll(hiddenErr.Error(), hidden.Ref, "infra-99") != unknownErr.Error() {
			t.Errorf("a hidden task answers %v, an unknown one %v", hiddenErr, unknownErr)
		}
		if _, err := f.l.ListComments(bot, core.TaskRef{ID: hidden.ID}); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("ListComments: %v", err)
		}
		if _, err := f.l.ClaimTask(bot, core.TaskRef{ID: hidden.ID}, core.ClaimInput{}); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("ClaimTask: %v", err)
		}
		if _, err := f.l.GetTask(bot, core.TaskRef{ID: f.assigned.ID}); err != nil {
			t.Errorf("the assigned task: %v", err)
		}
	})

	t.Run("links, inbox, events and audit", func(t *testing.T) {
		task, err := f.l.GetTask(bot, core.TaskRef{ID: f.assigned.ID})
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(task.DependsOn, hidden.ID) || slices.Contains(task.WaitingOn, hidden.Ref) || !task.Blocked {
			t.Errorf("the assigned task names its hidden dependency: %v %v, blocked %v", task.DependsOn, task.WaitingOn, task.Blocked)
		}
		items, _, err := f.l.ListInbox(bot, core.InboxFilter{})
		if err != nil {
			t.Fatal(err)
		}
		for _, it := range items {
			if it.TaskID == hidden.ID {
				t.Errorf("the mention of a hidden task reached the inbox: %+v", it)
			}
		}
		events, err := f.l.PollEvents(bot, core.EventPollInput{SinceSeq: 1, Limit: 200})
		if err != nil {
			t.Fatal(err)
		}
		sawAssigned := false
		for _, e := range events.Events {
			if e.SubjectID == hidden.ID || e.Payload["ref"] == hidden.Ref {
				t.Errorf("the event %s %s reaches the agent", e.Type, e.SubjectID)
			}
			sawAssigned = sawAssigned || e.SubjectID == f.assigned.ID
		}
		if !sawAssigned {
			t.Error("the events of the assigned task are missing too")
		}
		audit, _, err := f.l.ListAudit(bot, core.AuditFilter{Page: core.Page{Limit: 200}})
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range audit {
			if a.TaskID == hidden.ID {
				t.Errorf("the audit entry %s on %s reaches the agent", a.Action, a.SubjectID)
			}
		}
		if _, _, err := f.l.ListAudit(bot, core.AuditFilter{TaskIDs: []string{hidden.Ref}}); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("naming the hidden task in an audit filter: %v", err)
		}
	})

	t.Run("claim-next offers only what the mode allows", func(t *testing.T) {
		also := mustCreateTask(t, f.l, f.admin, core.CreateTaskInput{Title: "also for the bot", ProjectRef: "infra",
			AssigneeActorID: "bot"})
		claimed := map[string]bool{}
		for range 4 {
			c, err := f.l.ClaimNext(bot, core.ClaimNextInput{ProjectRefs: []string{"infra"}})
			if err != nil {
				break
			}
			claimed[c.Task.ID] = true
		}
		if claimed[hidden.ID] || claimed[f.hidden.ID] || !claimed[also.ID] || len(claimed) != 1 {
			t.Errorf("claim-next handed out %v, want only %s", claimed, also.ID)
		}
	})

	t.Run("exports and stats", func(t *testing.T) {
		var csv strings.Builder
		if err := f.l.ExportTasks(bot, core.TaskExportInput{ProjectRef: "infra"}, &csv); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(csv.String(), hidden.Title) || !strings.Contains(csv.String(), f.assigned.Title) {
			t.Errorf("the task export under assigned:\n%s", csv.String())
		}
		stats, err := f.l.Stats(bot, core.StatsInput{})
		if err != nil || stats.Created != 2 {
			t.Errorf("Stats counts %d created, want the two assigned tasks (%v)", stats.Created, err)
		}
	})
}

func TestAnAgentReadsBackWhatItCreatesUnderAnyMode(t *testing.T) {
	f := newSightFixture(t)
	f.visibility(t, true)
	f.agentMode(t, core.VisibilityAssigned)
	bot := taskContext(f.tok)
	made, err := f.l.CreateTask(bot, core.CreateTaskInput{Title: "found while working", ProjectRef: "infra"})
	if err != nil {
		t.Fatalf("an assigned agent may still create a task: %v", err)
	}
	if _, err := f.l.GetTask(bot, core.TaskRef{ID: made.ID}); err != nil {
		t.Errorf("reading back the created task: %v", err)
	}
	if got := f.titles(t); !slices.Contains(got, made.Title) {
		t.Errorf("the created task is not listed: %v", got)
	}
}

func TestClaimableFollowsTheQueueAsItMoves(t *testing.T) {
	f := newSightFixture(t)
	f.levels(t, false)
	f.visibility(t, true)
	f.agentMode(t, core.VisibilityClaimable)
	bot := taskContext(f.tok)
	if _, err := f.l.GetTask(bot, core.TaskRef{ID: f.heldMo.ID}); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("a task another worker holds: %v", err)
	}
	claim, err := f.l.ClaimTask(bot, core.TaskRef{ID: f.infraT.ID}, core.ClaimInput{Start: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.l.GetTask(bot, core.TaskRef{ID: f.infraT.ID}); err != nil {
		t.Errorf("the task the agent holds: %v", err)
	}
	if _, err := f.l.GetTask(f.mo, core.TaskRef{ID: f.infraT.ID}); err != nil {
		t.Errorf("a person without a mode lost the task: %v", err)
	}
	if err := f.l.ReleaseLease(bot, core.TaskRef{ID: f.infraT.ID}, claim.LeaseToken, core.ReleaseInput{Status: "done"}); err != nil {
		t.Fatalf("releasing as done: %v", err)
	}
	if _, err := f.l.GetTask(bot, core.TaskRef{ID: f.infraT.ID}); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("a finished task stays in a claimable agent's sight: %v", err)
	}
}

func TestAMappedCeilingFollowsTheCurrentGroups(t *testing.T) {
	f := newSCIMFixture(t)
	if _, err := f.l.SetTenantFeature(f.admin, "", core.FeatureTaskAccessLevels, core.SetTenantFeatureInput{Enabled: true}); err != nil {
		t.Fatal(err)
	}
	for _, m := range []core.SCIMGroupRoleInput{
		{Group: "Sec", Role: core.RoleMember, Ceiling: core.LevelRestricted},
		{Group: "Eng", Role: core.RoleMember, Ceiling: core.LevelInternal},
	} {
		if _, err := f.l.MapSCIMGroup(f.admin, m); err != nil {
			t.Fatal(err)
		}
	}
	jo := f.create(t, core.SCIMUser{UserName: "jo@example.com", Active: true})
	kim := f.create(t, core.SCIMUser{UserName: "kim@example.com", Active: true})
	ceiling := func(id string) (core.AccessLevel, string) {
		t.Helper()
		var level core.AccessLevel
		var source string
		if err := f.l.store.View(context.Background(), f.scope, func(tx store.Tx) error {
			var err error
			level, source, err = tx.MemberCeilingSource(context.Background(), id)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return level, source
	}
	sec, err := f.l.SCIMCreateGroup(f.provider, core.SCIMGroup{DisplayName: "Sec",
		Members: []core.SCIMRef{{ID: jo.ID}, {ID: kim.ID}}})
	if err != nil {
		t.Fatal(err)
	}
	eng, err := f.l.SCIMCreateGroup(f.provider, core.SCIMGroup{DisplayName: "Eng", Members: []core.SCIMRef{{ID: jo.ID}}})
	if err != nil {
		t.Fatal(err)
	}
	if l, _ := ceiling(jo.ID); l != core.LevelRestricted {
		t.Fatalf("in Sec and Eng jo reaches %q, want restricted", l)
	}
	if _, err := f.l.SetMemberCeiling(f.admin, kim.ID, core.MemberCeilingInput{Ceiling: core.LevelPublic}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.l.SCIMUpdateGroup(f.provider, sec.ID, func(g *core.SCIMGroup) error {
		g.Members = nil
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if l, src := ceiling(jo.ID); l != core.LevelInternal || src != scimCeilingSource {
		t.Errorf("out of Sec jo reaches %q from %q, want internal from Eng", l, src)
	}
	if l, src := ceiling(kim.ID); l != core.LevelPublic || src != "" {
		t.Errorf("a ceiling an admin set by hand became %q from %q", l, src)
	}
	if err := f.l.SCIMDeleteGroup(f.provider, eng.ID); err != nil {
		t.Fatal(err)
	}
	if l, src := ceiling(jo.ID); l != "" || src != "" {
		t.Errorf("in no mapped group jo keeps %q from %q", l, src)
	}
}

func TestAnSSOSignInRecomputesTheMappedCeiling(t *testing.T) {
	f := newSSOFixture(t, nil)
	ctx := authContext(f.admin)
	if _, err := f.l.SetTenantFeature(ctx, "", core.FeatureTaskAccessLevels, core.SetTenantFeatureInput{Enabled: true}); err != nil {
		t.Fatal(err)
	}
	mapping := map[string]core.AccessLevel{"sec": core.LevelRestricted, "eng": core.LevelInternal}
	if _, err := f.l.UpdateSSOProvider(ctx, "kc", core.UpdateSSOProviderInput{CeilingMapping: &mapping}); err != nil {
		t.Fatal(err)
	}
	member := seedUser(t, f.l, f.admin, "grace@example.com")
	ceiling := func() core.AccessLevel {
		t.Helper()
		var level core.AccessLevel
		if err := f.l.store.View(context.Background(), f.scope, func(tx store.Tx) error {
			var err error
			level, err = tx.MemberCeiling(context.Background(), member.ID)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return level
	}
	claims := person("sub-g", "grace@example.com", true)
	for _, step := range []struct {
		groups []string
		want   core.AccessLevel
	}{
		{[]string{"sec", "eng"}, core.LevelRestricted},
		{[]string{"eng"}, core.LevelInternal},
		{[]string{"staff"}, ""},
	} {
		claims["groups"] = step.groups
		if _, err := f.signInSSO(t, claims); err != nil {
			t.Fatalf("sign-in with %v: %v", step.groups, err)
		}
		if got := ceiling(); got != step.want {
			t.Errorf("signed in with %v the ceiling is %q, want %q", step.groups, got, step.want)
		}
	}
	if _, err := f.l.SetMemberCeiling(ctx, member.ID, core.MemberCeilingInput{Ceiling: core.LevelPublic}); err != nil {
		t.Fatal(err)
	}
	claims["groups"] = []string{"sec"}
	if _, err := f.signInSSO(t, claims); err != nil {
		t.Fatal(err)
	}
	if got := ceiling(); got != core.LevelPublic {
		t.Errorf("a sign-in replaced the ceiling an admin set by hand with %q", got)
	}
}

func TestAWebhookAnAgentOwnsIsSentWhatItsModeShows(t *testing.T) {
	f := newSightFixture(t)
	endpoint := core.WebhookEndpoint{URL: "https://hooks.example.com/bot", Secret: "s3cret-s3cret-s3cret",
		EventTypes: []string{"*"}, Active: true, CreatedBy: f.bot.ID}
	f.store(t, func(ctx context.Context, tx store.Tx) error { return tx.PutWebhook(ctx, &endpoint) })
	f.visibility(t, true)
	f.agentMode(t, core.VisibilityAssigned)
	touch := func(task *core.Task, title string) int {
		t.Helper()
		before := deliveriesTo(t, f.levelFixture, endpoint.ID)
		if _, err := f.l.UpdateTask(f.admin, core.TaskRef{ID: task.ID}, core.UpdateTaskInput{Title: new(title)}); err != nil {
			t.Fatal(err)
		}
		return deliveriesTo(t, f.levelFixture, endpoint.ID) - before
	}
	if n := touch(f.infraT, "open work, renamed"); n != 0 {
		t.Errorf("an assigned agent's endpoint was sent %d events about a task outside its mode", n)
	}
	if n := touch(f.assigned, "for the bot, renamed"); n != 1 {
		t.Errorf("an assigned agent's endpoint was sent %d events about its own task, want 1", n)
	}
	f.agentMode(t, core.VisibilityGrant)
	if n := touch(f.infraT, "open work, again"); n != 1 {
		t.Errorf("back on grant the endpoint was sent %d events, want 1", n)
	}
}

func TestOnlyTheOwnerOrATenantAdminSetsAnAgentsMode(t *testing.T) {
	f := newSightFixture(t)
	assigned := core.SetAgentVisibilityInput{Visibility: core.VisibilityAssigned}
	if _, err := f.l.SetAgentVisibility(f.mo, "bot", assigned); !core.IsKind(err, core.KindInvalid) {
		t.Errorf("with the flag off: %v, want invalid", err)
	}
	f.visibility(t, true)
	got, err := f.l.SetAgentVisibility(f.mo, "bot", assigned)
	if err != nil || got.Visibility != core.VisibilityAssigned {
		t.Fatalf("the owner set the mode: %v, %+v", err, got)
	}
	if _, err := f.l.SetAgentVisibility(f.vi, "bot", core.SetAgentVisibilityInput{Visibility: core.VisibilityGrant}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("a person who does not own the agent: %v, want forbidden", err)
	}
	if _, err := f.l.SetAgentVisibility(taskContext(f.tok), "bot", core.SetAgentVisibilityInput{Visibility: core.VisibilityGrant}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("the agent widening itself: %v, want forbidden", err)
	}
	if _, err := f.l.SetAgentVisibility(f.admin, "mo", assigned); !core.IsKind(err, core.KindInvalid) {
		t.Errorf("a person given a mode: %v, want invalid", err)
	}
	cleared, err := f.l.SetAgentVisibility(f.admin, "bot", core.SetAgentVisibilityInput{Visibility: core.VisibilityGrant})
	if err != nil || cleared.Visibility != "" {
		t.Fatalf("a tenant admin cleared the mode: %v, %+v", err, cleared)
	}
	entries, _, err := f.l.ListAudit(f.admin, core.AuditFilter{Actions: []string{"agent.visibility"}, Page: core.Page{Limit: 10}})
	if err != nil || len(entries) != 2 {
		t.Errorf("agent.visibility entries = %d (%v), want 2", len(entries), err)
	}
}

func TestATokensModeIsKeptOnRotationAndNeverWidenedByItsMinter(t *testing.T) {
	f := newSightFixture(t)
	claimable := core.CreateTokenInput{Name: "queue", ActorID: "bot", Scopes: []core.Scope{core.ScopeTaskRead},
		Visibility: core.VisibilityClaimable}
	if _, err := f.l.CreateToken(f.mo, claimable); !core.IsKind(err, core.KindInvalid) {
		t.Errorf("minting a mode with the flag off: %v, want invalid", err)
	}
	f.visibility(t, true)
	tok, err := f.l.CreateToken(f.mo, claimable)
	if err != nil || tok.Visibility != core.VisibilityClaimable {
		t.Fatalf("minting a claimable token: %v, %+v", err, tok)
	}
	rotated, err := f.l.RotateToken(f.mo, tok.ID, core.RotateTokenInput{})
	if err != nil || rotated.Visibility != core.VisibilityClaimable {
		t.Fatalf("rotating dropped the mode: %v, %+v", err, rotated)
	}
	f.tokenMode(t, core.VisibilityAssigned)
	minter := *f.tok
	minter.Scopes = append(minter.Scopes, core.ScopeAccountRead, core.ScopeTokenAdmin)
	wider := core.CreateTokenInput{Name: "wide", ActorID: "bot", Scopes: []core.Scope{core.ScopeTaskRead}}
	if _, err := f.l.CreateToken(taskContext(&minter), wider); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("an assigned token minted a grant token: %v, want forbidden", err)
	}
	who, err := f.l.WhoAmI(taskContext(f.tok))
	if err != nil || who.EffectiveVisibility != "assigned" {
		t.Errorf("whoami reports %q (%v), want assigned", who.EffectiveVisibility, err)
	}
	f.agentMode(t, core.VisibilityClaimable)
	if who, _ := f.l.WhoAmI(taskContext(f.tok)); who.EffectiveVisibility != "claimable+assigned" {
		t.Errorf("whoami reports %q for both modes", who.EffectiveVisibility)
	}
	f.visibility(t, false)
	if who, _ := f.l.WhoAmI(taskContext(f.tok)); who.EffectiveVisibility != "" {
		t.Errorf("whoami reports %q with the flag off", who.EffectiveVisibility)
	}
	tokens, err := f.l.ListTokens(f.mo, "bot")
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range tokens {
		if k.Visibility != "" {
			t.Errorf("a token lists mode %q with the flag off", k.Visibility)
		}
	}
}

func TestAnAgentStartsWithAModeAndItsInboxFollowsIt(t *testing.T) {
	f := newSightFixture(t)
	assigned := core.CreateAgentInput{Handle: "triage", Visibility: core.VisibilityAssigned}
	if _, err := f.l.CreateAgent(f.mo, assigned); !core.IsKind(err, core.KindInvalid) {
		t.Errorf("creating an agent with a mode while the flag is off: %v, want invalid", err)
	}
	f.visibility(t, true)
	made, err := f.l.CreateAgent(f.mo, assigned)
	if err != nil || made.Visibility != core.VisibilityAssigned {
		t.Fatalf("creating an assigned agent: %v, %+v", err, made)
	}
	if read, err := f.l.GetActor(f.mo, made.ID); err != nil || read.Visibility != core.VisibilityAssigned {
		t.Errorf("reading the agent back: %v, %+v", err, read)
	}
	if _, err := f.l.AddComment(f.admin, core.TaskRef{ID: f.infraT.ID}, "@bot see this"); err != nil {
		t.Fatal(err)
	}
	var itemID string
	f.store(t, func(ctx context.Context, tx store.Tx) error {
		items, err := tx.ListInbox(ctx, f.bot.ID, core.InboxFilter{Page: core.Page{Limit: 10}})
		for _, it := range items {
			if it.TaskID == f.infraT.ID {
				itemID = it.ID
			}
		}
		return err
	})
	if itemID == "" {
		t.Fatal("the mention wrote no inbox item for the agent")
	}
	bot := taskContext(f.tok)
	if _, err := f.l.ReadInboxItem(bot, itemID); err != nil {
		t.Fatalf("a grant agent reading its item: %v", err)
	}
	f.agentMode(t, core.VisibilityAssigned)
	if _, err := f.l.ReadInboxItem(bot, itemID); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("an item about a task outside the mode: %v, want not found", err)
	}
	if n, err := f.l.CountInbox(bot); err != nil || n.Unread != 1 {
		t.Errorf("the unread count under assigned = %+v (%v), want the assigned task's one", n, err)
	}
}
