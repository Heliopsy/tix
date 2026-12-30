// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"sync"
	"time"

	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// accessMemoFor is how long one actor's project scopes are reused, on the
// second factor gate's reasoning: a request asks the policy many times, some
// of them inside a transaction it holds, and those answer from what was read
// before it opened. This process forgets every entry as soon as it changes a
// grant, a restriction or a membership, so only a change made by another
// server of the installation waits for it.
const accessMemoFor = 5 * time.Second

// accessMemoCap bounds the memo, as gateMemoCap bounds the gate's.
const accessMemoCap = 4096

// accessMemo remembers the project scopes each live actor was last read with.
type accessMemo struct {
	mu   sync.Mutex
	memo map[*core.Actor]accessEntry
}

type accessEntry struct {
	access
	at time.Time
}

// access is what narrows one actor: its project scopes and its access level
// ceilings, with whether the tenant has levels on, and the sight its
// visibility modes leave it.
type access struct {
	scopes   core.ProjectScopes
	levels   *core.LevelCeilings
	levelsOn bool
	sight    *core.Sight
	sightOn  bool
}

// on returns a copy of the actor carrying the access, its sight judged at now.
func (a access) on(actor *core.Actor, now time.Time) *core.Actor {
	out := *actor
	out.Projects, out.Levels, out.LevelsOn, out.Sight = a.scopes, a.levels, a.levelsOn, a.sight.At(now)
	out.SightOn = a.sightOn
	return &out
}

func (m *accessMemo) recall(a *core.Actor, now time.Time) (access, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.memo[a]
	if !ok || now.Sub(e.at) >= accessMemoFor || now.Before(e.at) {
		return access{}, false
	}
	return e.access, true
}

func (m *accessMemo) remember(a *core.Actor, s access, now time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.memo == nil {
		m.memo = map[*core.Actor]accessEntry{}
	}
	if len(m.memo) >= accessMemoCap {
		for k, e := range m.memo {
			if now.Sub(e.at) >= accessMemoFor || now.Before(e.at) {
				delete(m.memo, k)
			}
		}
		if len(m.memo) >= accessMemoCap {
			clear(m.memo)
		}
	}
	m.memo[a] = accessEntry{access: s, at: now}
}

func (m *accessMemo) forget() {
	m.mu.Lock()
	defer m.mu.Unlock()
	clear(m.memo)
}

// accessOf is what narrows the actor, from the memo when it was read a
// moment ago and otherwise from the store, outside any transaction.
func (l *Local) accessOf(ctx context.Context, actor *core.Actor) (access, error) {
	if actor == nil || actor.Kind == core.ActorSystem || actor.TenantID == "" {
		return access{}, nil
	}
	now := l.clock.Now()
	if s, ok := l.access.recall(actor, now); ok {
		return s, nil
	}
	var out access
	err := l.store.View(ctx, core.TenantScope{TenantID: actor.TenantID}, func(tx store.Tx) error {
		var err error
		out, err = l.accessIn(ctx, tx, actor)
		return err
	})
	if err != nil {
		return access{}, err
	}
	l.access.remember(actor, out, now)
	return out, nil
}

// accessIn reads what narrows the actor through tx.
func (l *Local) accessIn(ctx context.Context, tx store.Tx, actor *core.Actor) (access, error) {
	return l.accessWith(ctx, tx, actor, presentedBy(tx, actor))
}

// accessWith reads what narrows the actor through tx, the token it presented
// read through tok.
func (l *Local) accessWith(ctx context.Context, tx store.Tx, actor *core.Actor, tok *presented) (access, error) {
	ctx, err := l.instanceGroupsIn(ctx, tx)
	if err != nil {
		return access{}, err
	}
	scopes, err := projectScopesWith(ctx, tx, actor, tok)
	if err != nil {
		return access{}, err
	}
	levels, on, err := l.levelsWith(ctx, tx, actor, tok)
	if err != nil {
		return access{}, err
	}
	sight, sightOn, err := l.sightWith(ctx, tx, actor, tok)
	if err != nil {
		return access{}, err
	}
	return access{scopes: scopes, levels: levels, levelsOn: on, sight: sight, sightOn: sightOn}, nil
}

// warmAccess reads the project scopes of the actor and of the one the
// context carries before a transaction opens, so the policy asked inside it
// answers from memory.
func (l *Local) warmAccess(ctx context.Context, actor *core.Actor) {
	if actor != nil && actor.Projects == nil && actor.Levels == nil && actor.Sight == nil {
		_, _ = l.accessOf(ctx, actor)
	}
	if inCtx, ok := core.ActorFrom(ctx); ok && inCtx != actor {
		_, _ = l.accessOf(ctx, inCtx)
	}
}

// withProjects returns a copy of the actor carrying its project scopes and
// level ceilings, or the actor itself when nothing narrows it.
func (l *Local) withProjects(ctx context.Context, actor *core.Actor) (*core.Actor, error) {
	got, err := l.accessOf(ctx, actor)
	if err != nil || got.scopes == nil && got.levels == nil && !got.levelsOn && got.sight == nil && !got.sightOn {
		return actor, err
	}
	return got.on(actor, l.clock.Now()), nil
}

// ActorWithProjects returns the actor carrying what its grants and the
// tenant's restricted projects let it do in each project, for a transport
// that holds an actor longer than one call, such as an event stream, and
// filters what it sends by it.
func (l *Local) ActorWithProjects(ctx context.Context, actor *core.Actor) (*core.Actor, error) {
	if actor == nil {
		return nil, core.Unauthenticated("no authenticated actor")
	}
	got, err := l.accessOf(ctx, actor)
	if err != nil {
		return nil, err
	}
	return got.on(actor, l.clock.Now()), nil
}

// refreshProjects re-reads the project scopes of a long-lived subscriber from
// the store, past the memo, after a change to who may see a project. On a
// failed read it hides every project, so a subscriber never sees more than
// it did.
func (l *Local) refreshProjects(ctx context.Context, actor *core.Actor) *core.Actor {
	out := *actor
	if actor.Kind == core.ActorSystem || actor.TenantID == "" {
		return &out
	}
	var got access
	err := l.store.View(ctx, core.TenantScope{TenantID: actor.TenantID}, func(tx store.Tx) error {
		var err error
		got, err = l.accessIn(ctx, tx, actor)
		return err
	})
	if err != nil {
		out.ProjectID = hiddenEverywhere
		return &out
	}
	return got.on(actor, l.clock.Now())
}

// hiddenEverywhere pins an actor whose project scopes could not be read to
// a project that cannot exist, so it sees none.
const hiddenEverywhere = "\x00unreadable"

// caller is the actor the context carries, with its project scopes.
func (l *Local) caller(ctx context.Context) (*core.Actor, error) {
	actor, err := core.RequireActor(ctx)
	if err != nil {
		return nil, err
	}
	return l.withProjects(ctx, actor)
}

// mayBeNarrowed reports whether a grant or a restriction could decide
// anything for the actor. The system and a tenant admin are never narrowed.
func mayBeNarrowed(actor *core.Actor) bool {
	return actor != nil && actor.Kind != core.ActorSystem && !actor.HasScope(core.ScopeTenantAdmin) &&
		actor.TenantID != ""
}

// projectScopesIn reads the actor's project scopes through tx. A token is
// also held to the project access of each person it answers to, its issuer
// and its agent's owner, so an agent cannot reach a project, or do more in
// one, than the person behind it.
func projectScopesIn(ctx context.Context, tx store.Tx, actor *core.Actor) (core.ProjectScopes, error) {
	return projectScopesWith(ctx, tx, actor, presentedBy(tx, actor))
}

// projectScopesWith is projectScopesIn with the presented token read
// through tok.
func projectScopesWith(ctx context.Context, tx store.Tx, actor *core.Actor, tok *presented) (core.ProjectScopes, error) {
	if !mayBeNarrowed(actor) {
		return nil, nil
	}
	out, err := ownProjectScopes(ctx, tx, actor, tok)
	if err != nil || actor.TokenID == "" {
		return out, err
	}
	people, err := tokenPeople(ctx, tx, tok)
	if err != nil {
		return nil, err
	}
	for _, id := range people {
		theirs, err := personProjectScopes(ctx, tx, id)
		if err != nil {
			return nil, err
		}
		out = authz.New().NarrowProjects(actor, out, theirs)
	}
	return out, nil
}

// ownProjectScopes is what the actor's own grants and the tenant's
// restrictions let it do in each project.
func ownProjectScopes(ctx context.Context, tx store.Tx, actor *core.Actor, tok *presented) (core.ProjectScopes, error) {
	found, err := tx.ProjectStanding(ctx, actor.ID)
	if err != nil {
		return nil, err
	}
	if len(found.Restricted) == 0 && len(found.Direct) == 0 && len(found.Groups) == 0 {
		return nil, nil
	}
	standing := authz.ProjectStanding{Restricted: found.Restricted, Direct: found.Direct, Groups: found.Groups}
	if actor.TokenID != "" {
		if err := tokenStanding(ctx, tx, actor, tok, &standing); err != nil {
			return nil, err
		}
	}
	return authz.New().ProjectScopes(actor, standing), nil
}

// tokenPeople are the people the token the actor authenticated with answers
// to besides its own actor.
func tokenPeople(ctx context.Context, tx store.Tx, presented *presented) ([]string, error) {
	tok, err := presented.token(ctx)
	if err != nil || tok == nil {
		return nil, err
	}
	holder, err := tx.GetActor(ctx, tok.ActorID)
	if err != nil {
		return nil, err
	}
	return tokenAnswersTo(holder, tok), nil
}

// personProjectScopes is what a person's session would hold in each project
// a grant or a restriction decides. A tenant admin, and anybody who is no
// longer a member, narrows nothing here: TokenStanding has already stopped
// the token of a person who left.
func personProjectScopes(ctx context.Context, tx store.Tx, personID string) (core.ProjectScopes, error) {
	role, err := memberRole(ctx, tx, personID)
	if err != nil || role == "" || role == core.RoleAdmin {
		return nil, err
	}
	found, err := tx.ProjectStanding(ctx, personID)
	if err != nil {
		return nil, err
	}
	session := &core.Actor{ID: personID, Role: role}
	return authz.New().ProjectScopes(session, authz.ProjectStanding{
		Restricted: found.Restricted, Direct: found.Direct, Groups: found.Groups}), nil
}

// tokenStanding fills in what a token's owner adds to the standing: a tenant
// admin behind it is never narrowed, and a person's own token may be raised
// by a grant as far as the scopes it was minted with.
func tokenStanding(ctx context.Context, tx store.Tx, actor *core.Actor, presented *presented, st *authz.ProjectStanding) error {
	owner, err := tx.GetActor(ctx, actor.ID)
	if core.IsKind(err, core.KindNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if owner.UserID == "" {
		return nil
	}
	role, err := userRole(ctx, tx, owner.ID)
	if err != nil {
		return err
	}
	if role == core.RoleAdmin {
		st.TenantAdmin = true
		return nil
	}
	tok, err := presented.token(ctx)
	if err != nil || tok == nil {
		return err
	}
	if tok.IssuedBy == "" || tok.IssuedBy == tok.ActorID {
		st.Granted = append([]core.Scope{}, tok.Scopes...)
	}
	return nil
}

// callerHides reports whether the caller in ctx may not see the project,
// reading its grants through tx when the caller does not carry them.
func callerHides(ctx context.Context, tx store.Tx, projectID string) (bool, error) {
	actor, ok := core.ActorFrom(ctx)
	if !ok || projectID == "" {
		return false, nil
	}
	if actor.ScopedToProject() && actor.ProjectID != projectID {
		return true, nil
	}
	if actor.Projects != nil {
		return actor.Projects.Hides(projectID), nil
	}
	scopes, err := projectScopesIn(ctx, tx, actor)
	if err != nil {
		return false, err
	}
	return scopes.Hides(projectID), nil
}

// presented is the token an actor authenticated with, read from the store
// once, the first time an access computation asks for it.
type presented struct {
	tx   store.Tx
	id   string
	read bool
	tok  *core.APIToken
	err  error
}

// presentedBy reads the token the actor presented through tx, when asked.
func presentedBy(tx store.Tx, actor *core.Actor) *presented {
	if actor == nil || actor.TokenID == "" {
		return &presented{read: true}
	}
	return &presented{tx: tx, id: actor.TokenID}
}

// presentedAs is a token known already, such as one an explanation supposes.
func presentedAs(tok *core.APIToken) *presented { return &presented{read: true, tok: tok} }

// token is the presented token, nil for none or one the store does not hold.
func (p *presented) token(ctx context.Context) (*core.APIToken, error) {
	if p.read {
		return p.tok, p.err
	}
	p.read = true
	p.tok, p.err = p.tx.GetToken(ctx, p.id)
	if core.IsKind(p.err, core.KindNotFound) {
		p.tok, p.err = nil, nil
	}
	return p.tok, p.err
}
