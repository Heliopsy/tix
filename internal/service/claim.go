// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"strings"
	"time"

	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/lease"
	"github.com/heliopsy/tix/internal/store"
)

// claimNextAttempts is how many times claim next retries its compare-and-swap
// before reporting an empty queue. A lost race is not an empty queue.
const claimNextAttempts = 3

// workflowLease is the default_lease a workflow contributes to a claim.
//
// Zero for an untouched builtin workflow, even though the shipped one carries
// 30m. The precedence is most-specific-wins, so a workflow's figure outranks
// the tenant's: that is right when somebody authored the workflow, and wrong
// for the template every tenant is created with, which nobody chose. Counting
// the template would mask the tenant setting on every project of a normal
// install, leaving an administrator setting a tenant-wide default and watching
// it do nothing.
//
// So a workflow speaks for the project only once a person has spoken through
// it. Editing the builtin through `tix workflow put` clears its builtin flag,
// which is the moment its lease becomes a choice and starts to win again.
func workflowLease(wf *core.Workflow) core.Duration {
	if wf == nil || wf.Builtin {
		return 0
	}
	return wf.Definition.DefaultLease
}

// leasePolicy returns the bounds a claim on this tenant is granted under:
// the deployment's configured policy with the tenant's own settings laid over
// it. Read inside the transaction that is granting the lease, so a bound
// changed a moment ago governs the very next claim rather than the next
// restart.
func (l *Local) leasePolicy(ctx context.Context, tx store.Tx) (lease.Policy, error) {
	t, err := tx.GetTenant(ctx)
	if err != nil {
		return lease.Policy{}, err
	}
	pol := l.leaseDefaults
	if pol.Default <= 0 {
		pol.Default, pol.DefaultFrom = lease.DefaultTTL, core.LeaseFromBuiltin
	}
	if pol.Max <= 0 {
		pol.Max, pol.MaxFrom = lease.MaxTTL, core.LeaseFromBuiltin
	}
	return pol.Narrow(t.LeaseDefault, t.LeaseMax), nil
}

// leaseGrant decides the lease a claim on task is granted. Most specific
// first: the claim's own ttl, the task, the project, an authored workflow,
// then the tenant and deployment defaults in the policy. The project's
// maximum narrows the tenant's ceiling and cannot raise it.
func (l *Local) leaseGrant(ctx context.Context, tx store.Tx, task *core.Task, perClaim core.Duration) (core.LeaseGrant, error) {
	pol, err := l.leasePolicy(ctx, tx)
	if err != nil {
		return core.LeaseGrant{}, err
	}
	project, err := tx.GetProject(ctx, task.ProjectID)
	if err != nil {
		return core.LeaseGrant{}, err
	}
	wf, err := tx.GetWorkflowByID(ctx, project.WorkflowID)
	if err != nil {
		return core.LeaseGrant{}, err
	}
	return pol.Cap(project.LeaseMax, core.LeaseFromProject).Grant(lease.Offer{
		Claim:    perClaim,
		Task:     task.Lease,
		Project:  project.LeaseDefault,
		Workflow: workflowLease(wf),
	})
}

// TaskLease reports the lease a claim on the task naming no ttl would get.
func (l *Local) TaskLease(ctx context.Context, ref core.TaskRef) (*core.LeaseGrant, error) {
	actor, err := l.authorize(ctx, authz.ActionTaskRead, authz.Resource{})
	if err != nil {
		return nil, err
	}
	var out core.LeaseGrant
	err = l.read(ctx, actor, func(tx store.Tx) error {
		task, err := tx.GetTask(ctx, ref)
		if err != nil {
			return err
		}
		if task.Deleted() {
			return core.NotFound("task %q", ref.String())
		}
		if err := l.authorizeTask(ctx, authz.ActionTaskRead, task); err != nil {
			return err
		}
		out, err = l.leaseGrant(ctx, tx, task, 0)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// claimTask takes a lease on one task.
func (l *Local) claimTask(ctx context.Context, ref core.TaskRef, in core.ClaimInput) (*core.Claim, error) {
	actor, err := l.authorizeClaim(ctx, in.Starts())
	if err != nil {
		return nil, err
	}

	var out *core.Claim
	err = l.write(ctx, actor, func(m *mutation) error {
		task, err := l.claimTarget(ctx, m.tx, ref)
		if err != nil {
			return err
		}
		wf, err := claimWorkflow(ctx, m.tx, task.ProjectID)
		if err != nil {
			return err
		}
		if wf.Definition.IsTerminal(task.Status) {
			return finishedTask(task)
		}
		if task.SnoozedAt(m.now) {
			return snoozedTask(task)
		}
		grant, err := l.leaseGrant(ctx, m.tx, task, in.TTL)
		if err != nil {
			return err
		}
		holder, err := claimHolder(ctx, m.tx, actor, in.ActorID)
		if err != nil {
			return err
		}
		token, err := lease.NewToken()
		if err != nil {
			return err
		}

		until := lease.Until(m.now, grant.TTL.D())
		ok, err := m.tx.ClaimTask(ctx, store.ClaimRow{
			TaskID:     task.ID,
			ActorID:    holder,
			Now:        m.now,
			Until:      until,
			LeaseToken: token,
		})
		if err != nil {
			return err
		}
		if !ok {
			return claimRefused(task, holder, m.now)
		}

		out, err = l.recordClaim(ctx, m, task, token, until)
		if err != nil {
			return err
		}
		out.Lease = &grant
		if in.Starts() {
			return l.startClaim(ctx, m, out, in.StartStatus)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// authorizeClaim checks the caller may claim and, for a claim that starts the
// task, may move it too.
func (l *Local) authorizeClaim(ctx context.Context, starts bool) (*core.Actor, error) {
	actor, err := l.authorize(ctx, authz.ActionTaskClaim, authz.Resource{})
	if err != nil || !starts {
		return actor, err
	}
	if _, err := l.authorize(ctx, authz.ActionTaskTransition, authz.Resource{}); err != nil {
		return nil, err
	}
	return actor, nil
}

// claimNext claims the highest-priority unblocked task matching the filter.
func (l *Local) claimNext(ctx context.Context, in core.ClaimNextInput) (*core.Claim, error) {
	actor, err := l.authorizeClaim(ctx, in.Starts())
	if err != nil {
		return nil, err
	}
	// The deployment bound only: no transaction is open here, so the tenant's
	// own bound is not in hand yet. This rejects a plainly impossible ttl
	// before the retry loop spends attempts on it; the resolve inside the
	// transaction is the one that governs, and it sees both.
	if _, err := l.leaseDefaults.Resolve(in.TTL, 0); err != nil {
		return nil, err
	}

	var out *core.Claim
	for attempt := 0; attempt < claimNextAttempts && out == nil; attempt++ {
		if err := l.write(ctx, actor, func(m *mutation) error {
			claimed, err := l.claimNextOnce(ctx, m, actor, in)
			out = claimed
			return err
		}); err != nil {
			return nil, err
		}
	}
	if out == nil {
		return nil, core.NoTaskAvailable("no eligible task is available to claim")
	}
	return out, nil
}

// claimNextOnce performs one compare-and-swap over the queue. It returns a nil
// claim, and no error, when another worker won the row.
func (l *Local) claimNextOnce(ctx context.Context, m *mutation, actor *core.Actor, in core.ClaimNextInput) (*core.Claim, error) {
	projectIDs, err := l.claimScope(ctx, m.tx, actor, in.ProjectRefs)
	if err != nil {
		return nil, err
	}
	excluded := actor.Projects.Lacking(core.ScopeTaskClaim)
	if len(in.ProjectRefs) == 0 && !actor.ScopedToProject() && !actor.HasScope(core.ScopeTaskClaim) {
		if projectIDs = actor.Projects.Granting(core.ScopeTaskClaim); len(projectIDs) == 0 {
			return nil, core.NoTaskAvailable("no eligible task is available to claim")
		}
	}
	statuses, err := resolveStatusList(ctx, m.tx, in.Statuses)
	if err != nil {
		return nil, err
	}
	terminal, err := claimTerminal(ctx, m.tx)
	if err != nil {
		return nil, err
	}
	holder, err := claimHolder(ctx, m.tx, actor, in.ActorID)
	if err != nil {
		return nil, err
	}
	token, err := lease.NewToken()
	if err != nil {
		return nil, err
	}
	pol, err := l.leasePolicy(ctx, m.tx)
	if err != nil {
		return nil, err
	}
	ttl, err := pol.Resolve(in.TTL, 0)
	if err != nil {
		return nil, err
	}

	ceilings, err := l.claimCeilings(ctx, m.tx, actor, holder)
	if err != nil {
		return nil, err
	}
	until := lease.Until(m.now, ttl)
	taskID, ok, err := m.tx.ClaimNextTask(ctx, store.ClaimNextRow{
		ProjectIDs:       projectIDs,
		HiddenProjectIDs: excluded,
		Ceilings:         ceilings,
		Sight:            actor.Sight,
		Tags:             in.Tags,
		Statuses:         statuses,
		Terminal:         terminal,
		ActorID:          holder,
		Now:              m.now,
		Until:            until,
		LeaseToken:       token,
	})
	if err != nil || !ok {
		return nil, err
	}

	task, err := m.tx.GetTask(ctx, core.TaskRef{ID: taskID})
	if err != nil {
		return nil, err
	}
	grant, until, err := l.applyTaskLease(ctx, m, task, in.TTL, token, until)
	if err != nil {
		return nil, err
	}
	out, err := l.recordClaim(ctx, m, task, token, until)
	if err != nil {
		return nil, err
	}
	out.Lease = &grant
	if in.Starts() {
		if err := l.startClaim(ctx, m, out, in.StartStatus); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// applyTaskLease settles a queue claim's lease once the compare-and-swap has
// picked a task, since the task, its project and its workflow can each name
// their own length and none was known before the pick.
func (l *Local) applyTaskLease(ctx context.Context, m *mutation, task *core.Task, perClaim core.Duration, token string, until time.Time) (core.LeaseGrant, time.Time, error) {
	grant, err := l.leaseGrant(ctx, m.tx, task, perClaim)
	if err != nil {
		return grant, until, err
	}
	revised := lease.Until(m.now, grant.TTL.D())
	if revised.Equal(until) {
		return grant, until, nil
	}
	if _, err := m.tx.RenewLease(ctx, task.ID, token, revised); err != nil {
		return grant, until, err
	}
	return grant, revised, nil
}

// renewLease extends a live lease held under the caller's token.
func (l *Local) renewLease(ctx context.Context, ref core.TaskRef, token string, ttl core.Duration) (*core.Claim, error) {
	actor, err := l.authorize(ctx, authz.ActionTaskClaim, authz.Resource{})
	if err != nil {
		return nil, err
	}

	var out *core.Claim
	err = l.write(ctx, actor, func(m *mutation) error {
		task, err := l.claimTarget(ctx, m.tx, ref)
		if err != nil {
			return err
		}
		if token == "" {
			return core.Invalid("renewing the lease on task %q requires its lease token", task.Ref)
		}
		grant, err := l.leaseGrant(ctx, m.tx, task, ttl)
		if err != nil {
			return err
		}

		until := lease.Until(m.now, grant.TTL.D())
		ok, err := m.tx.RenewLease(ctx, task.ID, token, until)
		if err != nil {
			return err
		}
		if !ok {
			return staleLease(task)
		}

		renewed, err := m.tx.GetTask(ctx, core.TaskRef{ID: task.ID})
		if err != nil {
			return err
		}
		if err := m.Record("task.lease_renew", core.EventTaskUpdated, "task", task.ID, task.ProjectID,
			task, renewed, map[string]any{"lease_expires_at": until}); err != nil {
			return err
		}
		out = &core.Claim{Task: renewed, LeaseToken: token, LeaseExpiresAt: until, Lease: &grant}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ReleaseLease gives up a lease, optionally with a final status and a result.
func (l *Local) ReleaseLease(ctx context.Context, ref core.TaskRef, token string, in core.ReleaseInput) error {
	actor, err := l.authorize(ctx, authz.ActionTaskClaim, authz.Resource{})
	if err != nil {
		return err
	}
	if in.Status != "" {
		if _, err := l.authorize(ctx, authz.ActionTaskTransition, authz.Resource{}); err != nil {
			return err
		}
	}
	if len(in.Result) > 0 {
		if _, err := l.authorize(ctx, authz.ActionArtifactWrite, authz.Resource{}); err != nil {
			return err
		}
	}

	return l.write(ctx, actor, func(m *mutation) error {
		task, err := l.claimTarget(ctx, m.tx, ref)
		if err != nil {
			return err
		}
		if token == "" {
			return core.Invalid("releasing task %q requires its lease token", task.Ref)
		}
		wf, err := claimWorkflow(ctx, m.tx, task.ProjectID)
		if err != nil {
			return err
		}
		if err := l.releasableStatus(ctx, m.tx, wf, task, actor, in); err != nil {
			return err
		}

		ok, err := m.tx.ReleaseLease(ctx, task.ID, token)
		if err != nil {
			return err
		}
		if !ok && alreadyReleased(task, wf, in, m.now) {
			return nil
		}
		if !ok {
			return staleLease(task)
		}
		if err := l.applyRelease(ctx, m, task, wf, in); err != nil {
			return err
		}

		released, err := m.tx.GetTask(ctx, core.TaskRef{ID: task.ID})
		if err != nil {
			return err
		}
		payload := map[string]any{"status": released.Status}
		if in.Status != "" {
			payload["final_status"] = in.Status
		}
		return m.Record("task.release", core.EventTaskReleased, "task", task.ID, task.ProjectID,
			task, released, payload)
	})
}

// alreadyReleased reports a release with nothing to write, of a finished task
// nobody holds: what a worker sends after its move into a terminal state gave
// the lease up. Accepting it keeps a move-then-release script working, and
// writes nothing a stale token could not be trusted with.
func alreadyReleased(task *core.Task, wf *core.Workflow, in core.ReleaseInput, now time.Time) bool {
	return !task.ClaimedAtTime(now) && wf.Definition.IsTerminal(task.Status) &&
		in.Status == "" && len(in.Result) == 0 && in.Comment == ""
}

// applyRelease writes the final status, the result artifact and the closing
// comment a release carries.
func (l *Local) applyRelease(ctx context.Context, m *mutation, task *core.Task, wf *core.Workflow, in core.ReleaseInput) error {
	if in.Comment != "" {
		c := &core.Comment{TaskID: task.ID, AuthorActorID: m.actor.ID, Body: in.Comment}
		if err := m.tx.CreateComment(ctx, c); err != nil {
			return err
		}
		if err := m.notifyComment(ctx, task, c); err != nil {
			return err
		}
	}
	if len(in.Result) > 0 {
		if err := m.tx.PutArtifact(ctx, &core.Artifact{
			TaskID:  task.ID,
			ActorID: m.actor.ID,
			Kind:    core.ArtifactResult,
			Name:    "result",
			Payload: in.Result,
		}); err != nil {
			return err
		}
	}
	if in.Status == "" {
		return nil
	}

	updated := *task
	updated.Status = in.Status
	if wf.Definition.IsTerminal(in.Status) {
		completed := m.now
		updated.CompletedAt = &completed
	}
	next, err := spawnOccurrence(ctx, m, wf.Definition, &updated, in.Status)
	if err != nil {
		return err
	}
	if err := m.tx.UpdateTask(ctx, &updated); err != nil {
		return err
	}
	m.notifyStatus(&updated, task.Status, in.Status)
	if err := m.Record("task.transition", core.EventTaskTransitioned, "task", task.ID, task.ProjectID,
		task, updated, withNext(map[string]any{"from": task.Status, "to": in.Status}, next)); err != nil {
		return err
	}
	return recordOccurrence(m, &updated, next)
}

// SweepLeases materializes expired leases, reporting how many it cleared. A
// caller pinned to a project clears only that project's.
func (l *Local) SweepLeases(ctx context.Context, limit int) (int, error) {
	actor, err := l.authorize(ctx, authz.ActionTaskUpdate, authz.Resource{})
	if err != nil {
		return 0, err
	}

	swept := 0
	err = l.write(ctx, actor, func(m *mutation) error {
		expired, err := m.tx.ExpiredLeases(ctx, m.now, limit)
		if err != nil {
			return err
		}
		expired = withinPin(actor, expired)
		workflows := make(map[string]*core.Workflow, 2)
		for i := range expired {
			cleared, err := l.sweepOne(ctx, m, expired[i], workflows)
			if err != nil {
				return err
			}
			if cleared {
				swept++
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return swept, nil
}

// sweepOne clears one expired claim, leaves the evidence that it expired, and
// reverts the status when the workflow's state asks for it. It reports false,
// having written nothing, for a row whose lease is no longer the lapsed one the
// listing read: another worker holds that task now.
//
// The evidence is what survives the clearing. Once the lease columns are null
// the row is indistinguishable from one nobody ever claimed, and the fact worth
// keeping is precisely the opposite: somebody took this task and stopped
// answering. That is how a repeatedly dying holder is spotted.
func (l *Local) sweepOne(ctx context.Context, m *mutation, before core.Task, workflows map[string]*core.Workflow) (bool, error) {
	cleared, err := m.tx.ClearClaim(ctx, store.ExpireClaimRow{
		TaskID:   before.ID,
		HolderID: before.ClaimedByActorID,
		At:       m.now,
	})
	if err != nil {
		return false, err
	}
	if !cleared {
		return false, nil
	}

	// The conditional clear leaves this transaction holding the row's write
	// lock, so what is read back here is current and stays current until the
	// commit. Reverting from the listing's snapshot instead would write back
	// every field as it stood before any edit committed since.
	current, err := m.tx.GetTask(ctx, core.TaskRef{ID: before.ID})
	if err != nil {
		return false, err
	}

	wf, ok := workflows[current.ProjectID]
	if !ok {
		loaded, err := claimWorkflow(ctx, m.tx, current.ProjectID)
		if err != nil {
			return false, err
		}
		workflows[current.ProjectID] = loaded
		wf = loaded
	}

	payload := map[string]any{"previous_holder": before.ClaimedByActorID}
	if holder, err := lookupActor(ctx, m.tx, before.ClaimedByActorID); err == nil {
		payload["previous_holder_handle"] = holder.Handle
	}
	revertedFrom := ""
	if state, found := wf.Definition.State(current.Status); found && state.RevertOnLeaseExpiry {
		to := state.RevertTo
		if to == "" {
			to = wf.Definition.Initial
		}
		if to != current.Status && wf.Definition.HasState(to) {
			reverted := *current
			reverted.Status = to
			reverted.StartedAt = nil
			if err := m.tx.UpdateTask(ctx, &reverted); err != nil {
				return false, err
			}
			payload["reverted_to"] = to
			revertedFrom = current.Status
		}
	}

	after, err := m.tx.GetTask(ctx, core.TaskRef{ID: before.ID})
	if err != nil {
		return false, err
	}
	if err := m.Record("task.lease_expire", core.EventTaskLeaseExpired, "task", before.ID, before.ProjectID,
		before, after, payload); err != nil {
		return false, err
	}
	if revertedFrom == "" {
		return true, nil
	}
	// A consumer rebuilding task state from the stream reads status changes from
	// task.transitioned and nothing else, so a revert that only said
	// reverted_to inside another event's payload was invisible to it: the task
	// went on being "doing" in every mirror of this installation.
	//
	// The event goes out without an audit entry of its own, which is why this
	// does not go through Record. The expiry entry already carries both
	// snapshots of this one change, and a second entry would read as a second
	// operator action -- the history view groups consecutive task.transition
	// entries into one route -- for something no operator did.
	m.Event(core.EventTaskTransitioned, "task", before.ID, before.ProjectID,
		withRef(map[string]any{"from": revertedFrom, "to": after.Status, "reason": "lease_expiry"}, before, after))
	return true, nil
}

// requireLeaseToken rejects an operation on a claimed task whose token is not
// the current one, and an operation offering a token for a lease that is no
// longer live. A task whose lease has expired reads as unclaimed and needs no
// token, which is what makes lazy expiry authoritative.
//
// The offered-token case is the one worth stating. A worker whose lease ran
// out believes it still holds the task; accepting its token silently would let
// it go on writing to work that is free again and may already be somebody
// else's. Every outcome here is the same fact -- this caller does not hold
// this lease -- so every one of them is a lease expiry, which a worker answers
// by claiming again rather than by retrying.
//
// A missing token is refused even when the caller's own actor holds the lease.
// The token proves the process holding the claim, not the account: workers
// share agent accounts, and a worker whose lease lapsed and was re-claimed by
// the same account is exactly the zombie this guard exists for.
func requireLeaseToken(ctx context.Context, tx store.Tx, task *core.Task, token string, now time.Time, actorID string) error {
	if !task.ClaimedAtTime(now) {
		if token != "" {
			return staleLease(task)
		}
		return nil
	}
	if token == "" {
		if task.ClaimedByActorID == actorID {
			return core.LeaseExpired("task %q is claimed by you; pass the lease_token your claim printed "+
				"(--lease-token TOKEN on the command line, lease_token over the API)", task.Ref)
		}
		return core.LeaseExpired("task %q is claimed; supply the lease token", task.Ref)
	}
	ok, err := tx.RenewLease(ctx, task.ID, token, *task.LeaseExpiresAt)
	if err != nil {
		return err
	}
	if !ok {
		return core.LeaseExpired("the lease on task %q is not held by this token", task.Ref)
	}
	return nil
}

// claimTarget loads the task a lease operation addresses.
func (l *Local) claimTarget(ctx context.Context, tx store.Tx, ref core.TaskRef) (*core.Task, error) {
	task, err := tx.GetTask(ctx, ref)
	if err != nil {
		return nil, err
	}
	if task.Deleted() {
		return nil, core.NotFound("task %q", ref.String())
	}
	actor, err := l.caller(ctx)
	if err != nil {
		return nil, err
	}
	if err := l.policy.Can(actor, authz.ActionTaskClaim, authz.Resource{
		TenantID:  actor.TenantID,
		ProjectID: task.ProjectID,
		OwnerID:   task.CreatorActorID,
		Level:     task.Level,
		Facts:     l.factsOf(task),
	}); err != nil {
		noteDenied(ctx, actor, err)
		return nil, l.unseenTask(ctx, task, err)
	}
	return task, nil
}

// claimScope resolves the projects a queue claim may draw from.
func (l *Local) claimScope(ctx context.Context, tx store.Tx, actor *core.Actor, refs []string) ([]string, error) {
	if len(refs) == 0 {
		if actor.ScopedToProject() {
			// A scope naming a project that is not there is a not-found, not
			// an empty queue: the queue is empty for a reason the caller can
			// do nothing about, and saying so is how a bad binding is found.
			if _, err := tx.GetProject(ctx, actor.ProjectID); err != nil {
				return nil, err
			}
			return []string{actor.ProjectID}, nil
		}
		return nil, nil
	}

	ids := make([]string, 0, len(refs))
	for _, ref := range refs {
		project, err := lookupProject(ctx, tx, ref)
		if err != nil {
			return nil, err
		}
		if err := l.policy.Can(actor, authz.ActionTaskClaim, authz.Resource{
			TenantID:  actor.TenantID,
			ProjectID: project.ID,
		}); err != nil {
			noteDenied(ctx, actor, err)
			return nil, err
		}
		ids = append(ids, project.ID)
	}
	return ids, nil
}

// claimTerminal names, per workflow, the states that finish work under it.
//
// Every workflow in the tenant is listed rather than only those the filter
// reaches, because terminal is a property of a workflow and not of a state
// name: the queue judges a task by its own project's workflow, and a
// dependency by the workflow of whatever project the dependency lives in,
// which the filter does not constrain.
func claimTerminal(ctx context.Context, tx store.Tx) ([]store.WorkflowTerminal, error) {
	workflows, err := tx.ListWorkflows(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]store.WorkflowTerminal, 0, len(workflows))
	for _, wf := range workflows {
		states := wf.Definition.TerminalStates()
		if len(states) == 0 {
			continue
		}
		out = append(out, store.WorkflowTerminal{WorkflowID: wf.ID, States: states})
	}
	return out, nil
}

// claimWorkflow returns the workflow governing a project.
func claimWorkflow(ctx context.Context, tx store.Tx, projectID string) (*core.Workflow, error) {
	project, err := tx.GetProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	return tx.GetWorkflowByID(ctx, project.WorkflowID)
}

// claimHolder resolves who the lease is taken for. A claim on another actor's
// behalf is only accepted for an actor of this tenant.
func claimHolder(ctx context.Context, tx store.Tx, actor *core.Actor, onBehalfOf string) (string, error) {
	onBehalfOf = strings.TrimSpace(onBehalfOf)
	if onBehalfOf == "" || onBehalfOf == actor.ID {
		return actor.ID, nil
	}
	a, err := lookupActor(ctx, tx, onBehalfOf)
	if err != nil {
		return "", err
	}
	return a.ID, nil
}

// recordClaim reloads the claimed task and records the claim.
func (l *Local) recordClaim(ctx context.Context, m *mutation, before *core.Task, token string, until time.Time) (*core.Claim, error) {
	claimed, err := m.tx.GetTask(ctx, core.TaskRef{ID: before.ID})
	if err != nil {
		return nil, err
	}
	payload := map[string]any{
		"claimed_by":       claimed.ClaimedByActorID,
		"lease_expires_at": until,
	}
	// A claim taken on another actor's behalf has a holder the acting actor's
	// handle does not name, and a stream showing only the ULID cannot answer
	// "who holds this lease".
	if claimed.ClaimedByActorID != m.actor.ID {
		holder, err := lookupActor(ctx, m.tx, claimed.ClaimedByActorID)
		if err != nil {
			return nil, err
		}
		payload["claimed_by_handle"] = holder.Handle
	}
	if err := m.Record("task.claim", core.EventTaskClaimed, "task", claimed.ID, claimed.ProjectID,
		before, claimed, payload); err != nil {
		return nil, err
	}
	return &core.Claim{Task: claimed, LeaseToken: token, LeaseExpiresAt: until}, nil
}

// claimRefused explains why a compare-and-swap did not take the lease.
func claimRefused(task *core.Task, holder string, now time.Time) error {
	if !task.ClaimedAtTime(now) {
		return core.Conflict("task %q was claimed by another worker first", task.Ref)
	}
	if task.ClaimedByActorID == holder {
		return core.Conflict("task %q is already held by this worker; renew the lease instead", task.Ref).
			WithDetail("claimed_by", task.ClaimedByActorID)
	}
	return core.Conflict("task %q is held by %q until %s", task.Ref, task.ClaimedByActorID,
		task.LeaseExpiresAt.Format(time.RFC3339)).
		WithDetail("claimed_by", task.ClaimedByActorID).
		WithDetail("lease_expires_at", task.LeaseExpiresAt)
}

// finishedTask refuses a lease on work the workflow already considers done.
func finishedTask(task *core.Task) error {
	return core.Conflict("task %q is already finished in status %q", task.Ref, task.Status).
		WithDetail("status", task.Status)
}

// snoozedTask refuses a lease on a task somebody asked to leave alone until
// later. Unsnoozing it is the way to take it now.
func snoozedTask(task *core.Task) error {
	return core.Precondition("task %q is snoozed until %s; unsnooze it to claim it now",
		task.Ref, task.SnoozedUntil.Format(time.RFC3339)).
		WithDetail("snoozed_until", task.SnoozedUntil)
}

// staleLease reports a token that is no longer current, which a worker answers
// by claiming again rather than by retrying.
func staleLease(task *core.Task) error {
	return core.LeaseExpired("the lease on task %q is no longer held under that token; claim it again", task.Ref)
}

// releasableStatus validates the final status a release carries.
func (l *Local) releasableStatus(ctx context.Context, tx store.Tx, wf *core.Workflow, task *core.Task, actor *core.Actor,
	in core.ReleaseInput,
) error {
	if in.Status == "" {
		return nil
	}
	if !wf.Definition.HasState(in.Status) {
		return wf.Definition.UnknownState(in.Status)
	}
	if in.Status == task.Status {
		return core.Invalid("task %q is already in status %q", task.Ref, in.Status)
	}
	transition, ok := wf.Definition.CanTransition(task.Status, in.Status)
	if !ok {
		return core.Invalid("workflow %q has no transition from %q to %q", wf.Key, task.Status, in.Status)
	}
	if transition.RequiresComment && in.Comment == "" {
		return core.Invalid("moving to %q requires a comment", in.Status)
	}
	if !l.mayCross(actor, transition, task.ProjectID) {
		return core.Forbidden("moving to %q requires scope %q", in.Status, transition.RequiresScope)
	}
	return l.requireDependenciesDone(ctx, tx, transition, task)
}

// claimCeilings are the levels a claim may draw from: the caller's, and the
// holder's too when the caller claims for somebody else, so nobody is handed
// a task they could not read.
func (l *Local) claimCeilings(ctx context.Context, tx store.Tx, actor *core.Actor, holder string) (*core.LevelCeilings, error) {
	if holder == "" || holder == actor.ID || !actor.LevelsOn {
		return actor.Levels, nil
	}
	other, err := tx.GetActor(ctx, holder)
	if err != nil {
		return nil, err
	}
	theirs, _, err := l.levelsIn(ctx, tx, other)
	if err != nil {
		return nil, err
	}
	return actor.Levels.Narrow(theirs), nil
}
