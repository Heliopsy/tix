// SPDX-License-Identifier: AGPL-3.0-or-later

package integration

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"image"
	"image/png"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/core"
	"golang.org/x/crypto/ssh"
)

// svcScenario is one row of the transport-equivalence table: a sequence of
// core.Service calls run once against a direct *service.Local and once
// against a *client.Client fronting an httptest server wrapping the SAME
// Local, expecting identical outcomes and, especially, identical error
// kinds. Adding a scenario is adding one entry to serviceScenarios; nothing
// else in this file changes.
type svcScenario struct {
	name string
	// covers names the core.Service methods the row drives on both transports.
	// TestEveryOperationIsCoveredOrExempt reads it, so an operation with no
	// scenario and no exemption fails the build instead of quietly going
	// unverified. List what the row actually calls, helpers included.
	covers []string
	// exempt, when non-empty, explains why this row is not run rather than
	// silently dropping it from the table. An exempt row's covers are what the
	// exemption is attributed to.
	exempt string
	run    func(t *testing.T, tg target, h *matrixHarness) (sig, error)
}

// serviceScenarios covers task lifecycle, claiming, relations and the
// failure paths named in the task: unknown reference, illegal transition,
// claim conflict, expired lease token, permission denial and a precondition
// failure (a stale optimistic-concurrency version).
var serviceScenarios = []svcScenario{
	{
		name:   "create a task",
		covers: []string{"CreateProject", "CreateTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{
				ProjectRef: p.Key, Title: "widget", Priority: core.PriorityHigh,
			})
			if err != nil {
				return nil, err
			}
			return sig{"title": task.Title, "status": task.Status, "priority": task.Priority}, nil
		},
	},
	{
		name:   "read an unknown task",
		covers: []string{"GetTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.GetTask(tg.ctx, core.TaskRef{ID: "nosuchtask00000000"})
			return nil, err
		},
	},
	{
		name:   "update a task",
		covers: []string{"CreateProject", "CreateTask", "UpdateTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "before"})
			mustf(t, tg, err, "creating the task")
			renamed := "after"
			updated, err := tg.svc.UpdateTask(tg.ctx, core.TaskRef{ID: task.ID}, core.UpdateTaskInput{Title: &renamed})
			if err != nil {
				return nil, err
			}
			return sig{"title": updated.Title, "version": updated.Version}, nil
		},
	},
	{
		name:   "tick a checklist item",
		covers: []string{"CreateProject", "CreateTask", "CheckTaskItem"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "list",
				Body: "- [ ] one\n- [ ] two\n"})
			mustf(t, tg, err, "creating the task")
			ticked, err := tg.svc.CheckTaskItem(tg.ctx, core.TaskRef{ID: task.ID},
				core.CheckItemInput{Item: 2, Done: true, Version: task.Version})
			if err != nil {
				return nil, err
			}
			return sig{"body": ticked.Body, "done": ticked.Checklist.Done, "total": ticked.Checklist.Total}, nil
		},
	},
	{
		name:   "tick a checklist item the description does not have",
		covers: []string{"CreateProject", "CreateTask", "CheckTaskItem"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "plain"})
			mustf(t, tg, err, "creating the task")
			_, err = tg.svc.CheckTaskItem(tg.ctx, core.TaskRef{ID: task.ID}, core.CheckItemInput{Item: 1, Done: true})
			return nil, err
		},
	},
	{
		name:   "a legal transition",
		covers: []string{"CreateProject", "CreateTask", "TransitionTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			out, err := tg.svc.TransitionTask(tg.ctx, core.TaskRef{ID: task.ID}, core.TransitionInput{To: "doing"})
			if err != nil {
				return nil, err
			}
			return sig{"status": out.Status}, nil
		},
	},
	{
		name:   "a route through another state",
		covers: []string{"CreateProject", "CreateTask", "TransitionRoute"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			// The builtin workflow reaches done only through doing, so this is
			// two hops, and both transports must report both of them.
			out, err := tg.svc.TransitionRoute(tg.ctx, core.TaskRef{ID: task.ID}, core.RouteInput{To: "done"})
			if err != nil {
				return nil, err
			}
			return sig{"status": out.Status(), "applied": strings.Join(out.Applied, ">"),
				"hops": out.Hops(), "partial": out.Partial()}, nil
		},
	},
	{
		name:   "a route that stops part way",
		covers: []string{"CreateProject", "CreateTask", "TransitionRoute"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			// done is only left for todo, so the third hop is refused after the
			// first two have been written. Neither transport may call that an
			// error, and both must name where it stopped.
			out, err := tg.svc.TransitionRoute(tg.ctx, core.TaskRef{ID: task.ID},
				core.RouteInput{Route: []string{"doing", "done", "blocked"}})
			if err != nil {
				return nil, err
			}
			return sig{"status": out.Status(), "applied": strings.Join(out.Applied, ">"),
				"stopped": out.Stopped, "partial": out.Partial()}, nil
		},
	},
	{
		name:   "an illegal transition",
		covers: []string{"CreateProject", "CreateTask", "TransitionTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			// The builtin workflow has no todo -> done edge; only doing -> done.
			_, err = tg.svc.TransitionTask(tg.ctx, core.TaskRef{ID: task.ID}, core.TransitionInput{To: "done"})
			return nil, err
		},
	},
	{
		name:   "delete then read is not found",
		covers: []string{"CreateProject", "CreateTask", "DeleteTask", "GetTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			mustf(t, tg, tg.svc.DeleteTask(tg.ctx, core.TaskRef{ID: task.ID}, core.DeleteTaskInput{}), "deleting the task")
			_, err = tg.svc.GetTask(tg.ctx, core.TaskRef{ID: task.ID})
			return nil, err
		},
	},
	{
		name:   "claim next",
		covers: []string{"CreateProject", "CreateTask", "ClaimNext"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			_, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "queued"})
			mustf(t, tg, err, "creating the task")
			claim, err := tg.svc.ClaimNext(tg.ctx, core.ClaimNextInput{ProjectRefs: []string{p.Key}})
			if err != nil {
				return nil, err
			}
			return sig{"status": claim.Task.Status, "has_lease": claim.LeaseToken != ""}, nil
		},
	},
	{
		name:   "claim next with nothing eligible",
		covers: []string{"CreateProject", "ClaimNext"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			_, err := tg.svc.ClaimNext(tg.ctx, core.ClaimNextInput{ProjectRefs: []string{p.Key}})
			return nil, err
		},
	},
	{
		name:   "claim by ref",
		covers: []string{"CreateProject", "CreateTask", "ClaimTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			claim, err := tg.svc.ClaimTask(tg.ctx, core.TaskRef{ID: task.ID}, core.ClaimInput{})
			if err != nil {
				return nil, err
			}
			return sig{"status": claim.Task.Status, "has_lease": claim.LeaseToken != ""}, nil
		},
	},
	{
		name:   "lease length is set per project and per task and explained",
		covers: []string{"CreateProject", "CreateTask", "UpdateProject", "UpdateTask", "TaskLease", "ClaimTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			two, four := core.Duration(2*time.Hour), core.Duration(4*time.Hour)
			_, err = tg.svc.UpdateProject(tg.ctx, p.Key, core.UpdateProjectInput{LeaseDefault: &two})
			mustf(t, tg, err, "setting the project lease")
			fromProject, err := tg.svc.TaskLease(tg.ctx, core.TaskRef{ID: task.ID})
			if err != nil {
				return nil, err
			}
			_, err = tg.svc.UpdateTask(tg.ctx, core.TaskRef{ID: task.ID}, core.UpdateTaskInput{Lease: &four})
			mustf(t, tg, err, "setting the task lease")
			claim, err := tg.svc.ClaimTask(tg.ctx, core.TaskRef{ID: task.ID}, core.ClaimInput{})
			mustf(t, tg, err, "claiming")
			return sig{
				"project_ttl": fromProject.TTL.String(), "project_source": fromProject.Source,
				"claim_ttl": claim.Lease.TTL.String(), "claim_source": claim.Lease.Source,
			}, nil
		},
	},
	{
		name:   "a claim conflict",
		covers: []string{"CreateProject", "CreateTask", "ClaimTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			_, err = tg.svc.ClaimTask(tg.ctx, core.TaskRef{ID: task.ID}, core.ClaimInput{ActorID: h.adminActor.ID})
			mustf(t, tg, err, "the first claim")
			_, err = tg.svc.ClaimTask(tg.ctx, core.TaskRef{ID: task.ID}, core.ClaimInput{ActorID: "someone-else-1"})
			return nil, err
		},
	},
	{
		name:   "renew a held lease",
		covers: []string{"CreateProject", "CreateTask", "ClaimTask", "RenewLease"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			claim, err := tg.svc.ClaimTask(tg.ctx, core.TaskRef{ID: task.ID}, core.ClaimInput{})
			mustf(t, tg, err, "claiming the task")
			renewed, err := tg.svc.RenewLease(tg.ctx, core.TaskRef{ID: task.ID}, claim.LeaseToken, core.Duration(time.Hour))
			if err != nil {
				return nil, err
			}
			return sig{"renewed": renewed.LeaseExpiresAt.After(claim.LeaseExpiresAt)}, nil
		},
	},
	{
		name:   "renew with the wrong token",
		covers: []string{"CreateProject", "CreateTask", "ClaimTask", "RenewLease"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			_, err = tg.svc.ClaimTask(tg.ctx, core.TaskRef{ID: task.ID}, core.ClaimInput{})
			mustf(t, tg, err, "claiming the task")
			_, err = tg.svc.RenewLease(tg.ctx, core.TaskRef{ID: task.ID}, "not-the-real-token", core.Duration(time.Hour))
			return nil, err
		},
	},
	{
		name:   "release a held lease",
		covers: []string{"CreateProject", "CreateTask", "ClaimTask", "ReleaseLease", "GetTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			claim, err := tg.svc.ClaimTask(tg.ctx, core.TaskRef{ID: task.ID}, core.ClaimInput{})
			mustf(t, tg, err, "claiming the task")
			err = tg.svc.ReleaseLease(tg.ctx, core.TaskRef{ID: task.ID}, claim.LeaseToken, core.ReleaseInput{})
			if err != nil {
				return nil, err
			}
			after, err := tg.svc.GetTask(tg.ctx, core.TaskRef{ID: task.ID})
			mustf(t, tg, err, "reading the task back")
			return sig{"claimed_by": after.ClaimedByActorID}, nil
		},
	},
	{
		name:   "claim next and start in one call",
		covers: []string{"CreateProject", "CreateTask", "ClaimNext"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			_, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "queued"})
			mustf(t, tg, err, "creating the task")
			claim, err := tg.svc.ClaimNext(tg.ctx, core.ClaimNextInput{ProjectRefs: []string{p.Key}, Start: true})
			if err != nil {
				return nil, err
			}
			return sig{"status": claim.Task.Status, "started_from": claim.StartedFrom}, nil
		},
	},
	{
		name:   "claim by ref with an unknown start status",
		covers: []string{"CreateProject", "CreateTask", "ClaimTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			_, err = tg.svc.ClaimTask(tg.ctx, core.TaskRef{ID: task.ID}, core.ClaimInput{StartStatus: "bogus"})
			return nil, err
		},
	},
	{
		name:   "a transition dry run refuses an unknown state",
		covers: []string{"CreateProject", "CreateTask", "TransitionTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			_, err = tg.svc.TransitionTask(tg.ctx, core.TaskRef{ID: task.ID},
				core.TransitionInput{To: "review", DryRun: true})
			return nil, err
		},
	},
	{
		name:   "a route dry run writes nothing",
		covers: []string{"CreateProject", "CreateTask", "TransitionRoute", "GetTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			out, err := tg.svc.TransitionRoute(tg.ctx, core.TaskRef{ID: task.ID},
				core.RouteInput{To: "done", DryRun: true})
			if err != nil {
				return nil, err
			}
			after, err := tg.svc.GetTask(tg.ctx, core.TaskRef{ID: task.ID})
			mustf(t, tg, err, "reading the task back")
			return sig{"dry_run": out.DryRun, "would_be": out.Task.Status, "status": after.Status}, nil
		},
	},
	{
		name:   "finishing under the lease releases it",
		covers: []string{"CreateProject", "CreateTask", "ClaimTask", "TransitionTask", "ReleaseLease"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			claim, err := tg.svc.ClaimTask(tg.ctx, core.TaskRef{ID: task.ID}, core.ClaimInput{Start: true})
			mustf(t, tg, err, "claiming and starting the task")
			done, err := tg.svc.TransitionTask(tg.ctx, core.TaskRef{ID: task.ID},
				core.TransitionInput{To: "done", LeaseToken: claim.LeaseToken})
			if err != nil {
				return nil, err
			}
			err = tg.svc.ReleaseLease(tg.ctx, core.TaskRef{ID: task.ID}, claim.LeaseToken, core.ReleaseInput{})
			return sig{"status": done.Status, "claimed_by": done.ClaimedByActorID, "late_release": err == nil}, nil
		},
	},
	{
		name:   "a forced reclaim frees the lease and leaves the status alone",
		covers: []string{"CreateProject", "CreateTask", "ClaimTask", "ForceReclaim", "GetTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			claim, err := tg.svc.ClaimTask(tg.ctx, core.TaskRef{ID: task.ID}, core.ClaimInput{})
			mustf(t, tg, err, "claiming the task")
			if _, err := tg.svc.ForceReclaim(tg.ctx, core.TaskRef{ID: task.ID},
				core.ForceReclaimInput{Reason: "the holder went away"}); err != nil {
				return nil, err
			}
			after, err := tg.svc.GetTask(tg.ctx, core.TaskRef{ID: task.ID})
			mustf(t, tg, err, "reading the task back")
			_, err = tg.svc.RenewLease(tg.ctx, core.TaskRef{ID: task.ID}, claim.LeaseToken, core.Duration(time.Hour))
			return sig{"claimed_by": after.ClaimedByActorID, "status": after.Status,
				"stale_token": core.KindOf(err)}, nil
		},
	},
	{
		name:   "an expired lease token cannot renew",
		covers: []string{"CreateProject", "CreateTask", "ClaimTask", "RenewLease"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			claim, err := tg.svc.ClaimTask(tg.ctx, core.TaskRef{ID: task.ID}, core.ClaimInput{TTL: core.Duration(time.Minute)})
			mustf(t, tg, err, "claiming the task")
			h.clk.Advance(2 * time.Minute)
			_, err = tg.svc.RenewLease(tg.ctx, core.TaskRef{ID: task.ID}, claim.LeaseToken, core.Duration(time.Hour))
			return nil, err
		},
	},
	{
		name:   "comments round-trip",
		covers: []string{"CreateProject", "CreateTask", "AddComment", "ListComments"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			_, err = tg.svc.AddComment(tg.ctx, core.TaskRef{ID: task.ID}, "note")
			if err != nil {
				return nil, err
			}
			comments, err := tg.svc.ListComments(tg.ctx, core.TaskRef{ID: task.ID})
			mustf(t, tg, err, "listing comments")
			if len(comments) != 1 {
				t.Fatalf("[%s] comments = %d, want 1", tg.name, len(comments))
			}
			return sig{"count": len(comments), "body": comments[0].Body}, nil
		},
	},
	{
		name:   "tags round-trip",
		covers: []string{"CreateProject", "CreateTask", "AddTag", "GetTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			err = tg.svc.AddTag(tg.ctx, core.TaskRef{ID: task.ID}, "urgent")
			if err != nil {
				return nil, err
			}
			after, err := tg.svc.GetTask(tg.ctx, core.TaskRef{ID: task.ID})
			mustf(t, tg, err, "reading the task back")
			return sig{"tags": after.Tags}, nil
		},
	},
	{
		name:   "star round-trip",
		covers: []string{"CreateProject", "CreateTask", "StarTask", "UnstarTask", "ListTasks", "GetTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			_, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "first"})
			mustf(t, tg, err, "creating the first task")
			second, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "second"})
			mustf(t, tg, err, "creating the second task")
			if err := tg.svc.StarTask(tg.ctx, core.TaskRef{ID: second.ID}); err != nil {
				return nil, err
			}
			page, err := tg.svc.ListTasks(tg.ctx, core.TaskFilter{ProjectKeys: []string{p.Key},
				Page: core.Page{Sort: core.SortSeq}})
			mustf(t, tg, err, "listing")
			titles := make([]string, 0, len(page.Tasks))
			for _, task := range page.Tasks {
				titles = append(titles, task.Title)
			}
			if err := tg.svc.UnstarTask(tg.ctx, core.TaskRef{ID: second.ID}); err != nil {
				return nil, err
			}
			after, err := tg.svc.GetTask(tg.ctx, core.TaskRef{ID: second.ID})
			mustf(t, tg, err, "reading the task back")
			return sig{"order": titles, "starred_after_unstar": after.Starred}, nil
		},
	},
	{
		name:   "project star round-trip",
		covers: []string{"CreateProject", "StarProject", "UnstarProject", "ListStarredProjects", "GetProject"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			for range 2 {
				if err := tg.svc.StarProject(tg.ctx, p.Key); err != nil {
					return nil, err
				}
			}
			starred, err := tg.svc.ListStarredProjects(tg.ctx)
			if err != nil {
				return nil, err
			}
			listed := 0
			for _, s := range starred {
				if s.ID == p.ID && s.Starred {
					listed++
				}
			}
			read, err := tg.svc.GetProject(tg.ctx, p.Key)
			mustf(t, tg, err, "reading the starred project")
			if err := tg.svc.UnstarProject(tg.ctx, p.Key); err != nil {
				return nil, err
			}
			after, err := tg.svc.GetProject(tg.ctx, p.Key)
			mustf(t, tg, err, "reading the project back")
			missing := tg.svc.StarProject(tg.ctx, "no-such-project")
			return sig{"listed": listed, "starred": read.Starred, "starred_after_unstar": after.Starred,
				"missing": core.KindOf(missing)}, nil
		},
	},
	{
		name: "project access round-trip",
		covers: []string{"CreateProject", "GetProjectAccess", "PutProjectGrant", "RemoveProjectGrant",
			"SetProjectRestricted"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			restricted, err := tg.svc.SetProjectRestricted(tg.ctx, p.Key, core.ProjectRestrictionInput{Restricted: true})
			if err != nil {
				return nil, err
			}
			for _, role := range []core.ProjectRole{core.ProjectRoleMember, core.ProjectRoleMaintainer} {
				if _, err := tg.svc.PutProjectGrant(tg.ctx, p.Key,
					core.ProjectGrantInput{Subject: "group:Matrix", Role: role}); err != nil {
					return nil, err
				}
			}
			access, err := tg.svc.GetProjectAccess(tg.ctx, p.Key)
			if err != nil {
				return nil, err
			}
			grants := make([]string, 0, len(access.Grants))
			for _, g := range access.Grants {
				grants = append(grants, g.Subject+"="+string(g.Role))
			}
			_, badRole := tg.svc.PutProjectGrant(tg.ctx, p.Key, core.ProjectGrantInput{Subject: "group:x", Role: "owner"})
			if err := tg.svc.RemoveProjectGrant(tg.ctx, p.Key, "group:matrix"); err != nil {
				return nil, err
			}
			again := tg.svc.RemoveProjectGrant(tg.ctx, p.Key, "group:matrix")
			_, missing := tg.svc.GetProjectAccess(tg.ctx, "no-such-project")
			return sig{"restricted": restricted.Restricted, "access_restricted": access.Restricted, "grants": grants,
				"bad_role": core.KindOf(badRole), "removed_again": core.KindOf(again),
				"missing": core.KindOf(missing)}, nil
		},
	},
	{
		name:   "project icon round-trip",
		covers: []string{"CreateProject", "UpdateProject", "GetProjectIcon"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			_, missing := tg.svc.GetProjectIcon(tg.ctx, p.Key)
			name := "rocket"
			named, err := tg.svc.UpdateProject(tg.ctx, p.Key, core.UpdateProjectInput{IconName: &name})
			mustf(t, tg, err, "setting a built-in icon")
			png := []byte("\x89PNG\r\n\x1a\nmatrix")
			pictured, err := tg.svc.UpdateProject(tg.ctx, p.Key, core.UpdateProjectInput{
				IconFile: &core.ProjectIconFile{Data: png}})
			if err != nil {
				return nil, err
			}
			img, err := tg.svc.GetProjectIcon(tg.ctx, p.Key)
			if err != nil {
				return nil, err
			}
			return sig{
				"missing":      core.KindOf(missing),
				"named":        named.IconName,
				"kind":         string(pictured.IconKind()),
				"digest_match": pictured.IconImage == img.Digest,
				"type":         img.ContentType,
				"bytes":        string(img.Data),
			}, nil
		},
	},
	{
		name:   "actor avatar round-trip",
		covers: []string{"SetActorAvatar", "GetActorAvatar", "RemoveActorAvatar"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, missing := tg.svc.GetActorAvatar(tg.ctx, "")
			var upload bytes.Buffer
			if err := png.Encode(&upload, image.NewGray(image.Rect(0, 0, 48, 32))); err != nil {
				t.Fatal(err)
			}
			_, refused := tg.svc.SetActorAvatar(tg.ctx, "", core.AvatarFile{Name: "me.jpg", Data: upload.Bytes()})
			actor, err := tg.svc.SetActorAvatar(tg.ctx, "", core.AvatarFile{Name: "me.png", Data: upload.Bytes()})
			if err != nil {
				return nil, err
			}
			img, err := tg.svc.GetActorAvatar(tg.ctx, "")
			if err != nil {
				return nil, err
			}
			cfg, err := png.DecodeConfig(bytes.NewReader(img.Data))
			mustf(t, tg, err, "decoding the stored picture")
			mustf(t, tg, tg.svc.RemoveActorAvatar(tg.ctx, ""), "removing the picture")
			_, gone := tg.svc.GetActorAvatar(tg.ctx, "")
			return sig{
				"missing":      core.KindOf(missing),
				"refused":      core.KindOf(refused),
				"digest_match": actor.AvatarImage == img.Digest && img.Digest == core.AvatarDigest(img.Data),
				"type":         img.ContentType,
				"side":         cfg.Width,
				"square":       cfg.Width == cfg.Height,
				"gone":         core.KindOf(gone),
			}, nil
		},
	},
	{
		name:   "feature flag round-trip",
		covers: []string{"ListTenantFeatures", "SetTenantFeature", "UnsetTenantFeature"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			before, err := tg.svc.ListTenantFeatures(tg.ctx, "")
			if err != nil {
				return nil, err
			}
			set, err := tg.svc.SetTenantFeature(tg.ctx, "", "matrix-thing", core.SetTenantFeatureInput{Enabled: true})
			if err != nil {
				return nil, err
			}
			who, err := tg.svc.WhoAmI(tg.ctx)
			mustf(t, tg, err, "reading whoami with the flag on")
			_, unknown := tg.svc.SetTenantFeature(tg.ctx, "", "no-such-flag", core.SetTenantFeatureInput{Enabled: true})
			mustf(t, tg, tg.svc.UnsetTenantFeature(tg.ctx, "", "matrix-thing"), "clearing the flag")
			after, err := tg.svc.ListTenantFeatures(tg.ctx, "")
			if err != nil {
				return nil, err
			}
			return sig{
				"listed":      len(before),
				"before":      before[0].Enabled,
				"set":         set.Enabled,
				"set_source":  string(set.Source),
				"whoami":      fmt.Sprint(who.Features),
				"unknown":     core.KindOf(unknown),
				"after":       after[0].Enabled,
				"after_from":  string(after[0].Source),
				"after_unset": after[0].Override == nil,
			}, nil
		},
	},
	{
		name:   "tenant icon round-trip",
		covers: []string{"UpdateTenant", "GetTenantIcon"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, missing := tg.svc.GetTenantIcon(tg.ctx, "")
			name := "rocket"
			named, err := tg.svc.UpdateTenant(tg.ctx, "", core.UpdateTenantInput{IconName: &name})
			mustf(t, tg, err, "setting a built-in tenant icon")
			png := []byte("\x89PNG\r\n\x1a\ntenant matrix")
			pictured, err := tg.svc.UpdateTenant(tg.ctx, "", core.UpdateTenantInput{
				IconFile: &core.ProjectIconFile{Data: png}})
			if err != nil {
				return nil, err
			}
			img, err := tg.svc.GetTenantIcon(tg.ctx, "")
			if err != nil {
				return nil, err
			}
			empty := ""
			cleared, err := tg.svc.UpdateTenant(tg.ctx, "", core.UpdateTenantInput{Icon: &empty})
			mustf(t, tg, err, "clearing the tenant icon")
			return sig{
				"missing":      core.KindOf(missing),
				"named":        named.IconName,
				"kind":         string(pictured.IconKind()),
				"digest_match": pictured.IconImage == img.Digest,
				"type":         img.ContentType,
				"bytes":        string(img.Data),
				"cleared":      string(cleared.IconKind()),
			}, nil
		},
	},
	{
		name: "inbox round-trip",
		covers: []string{"ListInbox", "CountInbox", "ReadInboxItem", "UnreadInboxItem", "ReadAllInbox",
			"GetInboxPrefs", "PutInboxPrefs"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			peer, err := h.local.CreateUser(h.adminCtx, core.CreateUserInput{Email: "peer@example.com", Handle: "peer"})
			mustf(t, tg, err, "creating a peer")
			peerCtx := core.WithActor(context.Background(), &core.Actor{ID: peer.ID, TenantID: h.tenantID,
				Kind: core.ActorUser, Handle: "peer", Scopes: []core.Scope{core.ScopeAll}})
			for _, title := range []string{"first", "second"} {
				_, err := h.local.CreateTask(peerCtx, core.CreateTaskInput{ProjectRef: p.Key, Title: title,
					AssigneeActorID: h.adminActor.ID})
				mustf(t, tg, err, "assigning %s", title)
			}
			items, _, err := tg.svc.ListInbox(tg.ctx, core.InboxFilter{})
			if err != nil {
				return nil, err
			}
			read, err := tg.svc.ReadInboxItem(tg.ctx, items[0].ID)
			if err != nil {
				return nil, err
			}
			unread, err := tg.svc.UnreadInboxItem(tg.ctx, items[0].ID)
			if err != nil {
				return nil, err
			}
			all, err := tg.svc.ReadAllInbox(tg.ctx)
			if err != nil {
				return nil, err
			}
			count, err := tg.svc.CountInbox(tg.ctx)
			if err != nil {
				return nil, err
			}
			if _, err := tg.svc.PutInboxPrefs(tg.ctx, core.InboxPrefsInput{Muted: []string{"status"}}); err != nil {
				return nil, err
			}
			prefs, err := tg.svc.GetInboxPrefs(tg.ctx)
			if err != nil {
				return nil, err
			}
			listed := make([]string, 0, len(items))
			for _, it := range items {
				listed = append(listed, fmt.Sprintf("%s %s by %s", it.Kind, it.TaskTitle, it.ActorHandle))
			}
			return sig{"listed": listed, "read": read.Read(), "unread": unread.Read(), "marked": all.Marked,
				"count": count.Unread, "muted": prefs.Muted}, nil
		},
	},
	{
		name:   "date settings round-trip",
		covers: []string{"GetTimeSettings", "SetTimePrefs"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			dotted, zone := "dotted", "Asia/Tokyo"
			if _, err := tg.svc.UpdateTenant(tg.ctx, "", core.UpdateTenantInput{TimeFormat: &dotted}); err != nil {
				return nil, err
			}
			got, err := tg.svc.GetTimeSettings(tg.ctx)
			if err != nil {
				return nil, err
			}
			out := sig{"format": got.Effective.TimeFormat, "format_source": got.FormatSource, "personal": got.Personal}
			set, err := tg.svc.SetTimePrefs(tg.ctx, core.TimePrefsInput{Timezone: &zone})
			switch {
			case err != nil:
				out["set"] = string(core.KindOf(err))
			default:
				out["set"] = set.Effective.Timezone + " from " + set.TimezoneSource
			}
			return out, nil
		},
	},
	{
		name: "notification channel round-trip",
		covers: []string{"CreateInboxChannel", "ListInboxChannels", "UpdateInboxChannel", "TestInboxChannel",
			"ListChannelDeliveries", "RedeliverChannelDelivery", "DeleteInboxChannel"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			issued, err := tg.svc.CreateInboxChannel(tg.ctx, core.InboxChannelInput{Name: "phone",
				URL: "https://ntfy.invalid/topic", Format: "ntfy", Kinds: []string{"status", "mention"}})
			if err != nil {
				return nil, err
			}
			off := false
			updated, err := tg.svc.UpdateInboxChannel(tg.ctx, issued.ID, core.InboxChannelUpdate{Active: &off})
			if err != nil {
				return nil, err
			}
			on := true
			if _, err := tg.svc.UpdateInboxChannel(tg.ctx, issued.ID, core.InboxChannelUpdate{Active: &on}); err != nil {
				return nil, err
			}
			d, err := tg.svc.TestInboxChannel(tg.ctx, issued.ID)
			if err != nil {
				return nil, err
			}
			if err := tg.svc.RedeliverChannelDelivery(tg.ctx, d.ID); err != nil {
				return nil, err
			}
			deliveries, _, err := tg.svc.ListChannelDeliveries(tg.ctx, core.ChannelDeliveryFilter{ChannelID: issued.ID})
			if err != nil {
				return nil, err
			}
			listed, err := tg.svc.ListInboxChannels(tg.ctx)
			if err != nil {
				return nil, err
			}
			if err := tg.svc.DeleteInboxChannel(tg.ctx, issued.ID); err != nil {
				return nil, err
			}
			return sig{"secret": issued.SigningSecret != "", "kinds": issued.Kinds, "format": issued.Format,
				"off": updated.Active, "deliveries": len(deliveries), "test": deliveries[0].Test(),
				"listed": len(listed)}, nil
		},
	},
	{
		name:   "view arrangement round-trip",
		covers: []string{"CreateProject", "SetGroupPref", "OrderGroups", "ListGroupPrefs", "ResetGroupPrefs"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			view := core.ProjectView(p.Key)
			on := true
			set, err := tg.svc.SetGroupPref(tg.ctx, view, "done", core.GroupPrefInput{Hidden: &on})
			if err != nil {
				return nil, err
			}
			ordered, err := tg.svc.OrderGroups(tg.ctx, view, core.GroupOrderInput{Groups: []string{"doing", "todo"}})
			if err != nil {
				return nil, err
			}
			if err := tg.svc.ResetGroupPrefs(tg.ctx, view, "todo"); err != nil {
				return nil, err
			}
			listed, err := tg.svc.ListGroupPrefs(tg.ctx, view)
			mustf(t, tg, err, "listing the arrangement")
			shape := func(prefs []core.GroupPref) []string {
				out := make([]string, 0, len(prefs))
				for _, g := range prefs {
					out = append(out, fmt.Sprintf("%s h=%v c=%v s=%v p=%d", g.Group, g.Hidden, g.Collapsed, g.Starred, g.Position))
				}
				return out
			}
			return sig{"set": shape([]core.GroupPref{*set}), "ordered": shape(ordered), "listed": shape(listed)}, nil
		},
	},
	{
		name:   "saved filter round-trip",
		covers: []string{"CreateProject", "CreateSavedFilter", "UpdateSavedFilter", "OrderSavedFilters", "GetSavedFilter", "ListSavedFilters", "DeleteSavedFilter"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			a, err := tg.svc.CreateSavedFilter(tg.ctx, core.SavedFilterInput{Name: p.Key + " a", Query: "project:" + p.Key, View: "board"})
			if err != nil {
				return nil, err
			}
			if _, err := tg.svc.CreateSavedFilter(tg.ctx, core.SavedFilterInput{Name: p.Key + " b", Shared: true}); err != nil {
				return nil, err
			}
			on := true
			updated, err := tg.svc.UpdateSavedFilter(tg.ctx, a.ID, core.SavedFilterUpdate{Shared: &on})
			if err != nil {
				return nil, err
			}
			ordered, err := tg.svc.OrderSavedFilters(tg.ctx, core.SavedFilterOrderInput{Filters: []string{p.Key + " b"}})
			if err != nil {
				return nil, err
			}
			got, err := tg.svc.GetSavedFilter(tg.ctx, p.Key+" A")
			mustf(t, tg, err, "reading a filter by name")
			if err := tg.svc.DeleteSavedFilter(tg.ctx, p.Key+" b"); err != nil {
				return nil, err
			}
			listed, err := tg.svc.ListSavedFilters(tg.ctx)
			mustf(t, tg, err, "listing filters")
			shape := func(fs []core.SavedFilter) []string {
				out := []string{}
				for _, f := range fs {
					if strings.HasPrefix(f.Name, p.Key+" ") {
						out = append(out, fmt.Sprintf("%s q=%s v=%s shared=%v mine=%v", strings.TrimPrefix(f.Name, p.Key), strings.TrimPrefix(f.Query, "project:"+p.Key), f.View, f.Shared, f.Mine))
					}
				}
				return out
			}
			return sig{"updated": shape([]core.SavedFilter{*updated}), "ordered": shape(ordered), "got": shape([]core.SavedFilter{*got}), "listed": shape(listed)}, nil
		},
	},
	{
		name:   "calendar feed round-trip",
		covers: []string{"CreateCalendarFeed", "GetCalendarFeed", "SetCalendarFeedFilter", "RotateCalendarFeed", "RevokeCalendarFeed"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			created, err := tg.svc.CreateCalendarFeed(tg.ctx, core.CalendarFeedInput{Filter: "project:" + p.Key})
			if err != nil {
				return nil, err
			}
			_, again := tg.svc.CreateCalendarFeed(tg.ctx, core.CalendarFeedInput{})
			_, unknown := tg.svc.SetCalendarFeedFilter(tg.ctx, core.CalendarFeedInput{Filter: "project:nosuch"})
			filtered, err := tg.svc.SetCalendarFeedFilter(tg.ctx, core.CalendarFeedInput{Filter: "tag:ops"})
			mustf(t, tg, err, "changing the filter")
			rotated, err := tg.svc.RotateCalendarFeed(tg.ctx)
			mustf(t, tg, err, "rotating")
			shown, err := tg.svc.GetCalendarFeed(tg.ctx)
			mustf(t, tg, err, "reading the feed")
			mustf(t, tg, tg.svc.RevokeCalendarFeed(tg.ctx), "revoking")
			_, gone := tg.svc.GetCalendarFeed(tg.ctx)
			return sig{
				"created_filter": strings.HasPrefix(created.Filter, "project:"),
				"secret":         strings.HasPrefix(created.Token, "tix_cal_") && rotated.Token != created.Token,
				"again":          core.KindOf(again),
				"unknown":        core.KindOf(unknown),
				"filtered":       filtered.Filter,
				"rotated_filter": rotated.Filter,
				"shown_is_new":   shown.ID == rotated.ID,
				"gone":           core.KindOf(gone),
			}, nil
		},
	},
	{
		name:   "app password round-trip",
		covers: []string{"GetDAVInfo", "CreateDAVPassword", "ListDAVPasswords", "RevokeDAVPassword"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			info, err := tg.svc.GetDAVInfo(tg.ctx)
			if err != nil {
				return nil, err
			}
			created, err := tg.svc.CreateDAVPassword(tg.ctx, core.CreateDAVPasswordInput{Name: "matrix phone"})
			if err != nil {
				return nil, err
			}
			_, again := tg.svc.CreateDAVPassword(tg.ctx, core.CreateDAVPasswordInput{Name: "Matrix Phone"})
			mustf(t, tg, tg.svc.RevokeDAVPassword(tg.ctx, created.ID), "revoking")
			listed, err := tg.svc.ListDAVPasswords(tg.ctx)
			mustf(t, tg, err, "listing")
			revoked := false
			for _, p := range listed {
				if p.ID == created.ID {
					revoked = p.RevokedAt != nil
				}
			}
			return sig{
				"enabled":     info.Enabled,
				"write":       info.Write,
				"path":        info.Path,
				"secret":      strings.HasPrefix(created.Password, "tix_pat_"),
				"scopes":      created.Scopes,
				"collections": created.Collections,
				"again":       core.KindOf(again),
				"revoked":     revoked,
			}, nil
		},
	},
	{
		name:   "copy round-trip",
		covers: []string{"CreateProject", "CreateTask", "AddComment", "CopyTask", "TaskTree", "ListComments"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			from := h.newProject(t, tg)
			to := h.newProject(t, tg)
			root, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: from.Key, Title: "root", Tags: []string{"x"}})
			mustf(t, tg, err, "creating the root")
			_, err = tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: from.Key, Title: "child", ParentRef: root.Ref})
			mustf(t, tg, err, "creating the child")
			_, err = tg.svc.AddComment(tg.ctx, core.TaskRef{ID: root.ID}, "note")
			mustf(t, tg, err, "commenting")
			cp, err := tg.svc.CopyTask(tg.ctx, core.TaskRef{ID: root.ID}, core.CopyTaskInput{
				ProjectRef: to.Key, Title: "copy", WithSubtasks: true, WithComments: true, Link: true})
			if err != nil {
				return nil, err
			}
			tree, err := tg.svc.TaskTree(tg.ctx, core.TaskRef{ID: cp.ID}, 0)
			mustf(t, tg, err, "reading the copied tree")
			comments, err := tg.svc.ListComments(tg.ctx, core.TaskRef{ID: cp.ID})
			mustf(t, tg, err, "reading the copied comments")
			titles := make([]string, 0, len(tree))
			for _, task := range tree {
				titles = append(titles, task.Title)
			}
			return sig{
				"titles": titles, "tags": cp.Tags, "comments": len(comments),
				"linked": cp.CopiedFromID == root.ID, "moved": cp.ProjectID != root.ProjectID,
			}, nil
		},
	},
	{
		name:   "move round-trip",
		covers: []string{"CreateProject", "CreateTask", "AddComment", "MoveTask", "GetTask", "ListComments"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			from := h.newProject(t, tg)
			to := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: from.Key, Title: "moving", Tags: []string{"x"}})
			mustf(t, tg, err, "creating the task")
			_, err = tg.svc.AddComment(tg.ctx, core.TaskRef{ID: task.ID}, "note")
			mustf(t, tg, err, "commenting")
			moved, err := tg.svc.MoveTask(tg.ctx, core.TaskRef{ID: task.ID}, core.MoveTaskInput{ProjectRef: to.Key})
			if err != nil {
				return nil, err
			}
			old, err := core.ParseTaskRef(task.Ref)
			mustf(t, tg, err, "parsing the old reference")
			again, err := tg.svc.GetTask(tg.ctx, old)
			mustf(t, tg, err, "reading the task by its old reference")
			comments, err := tg.svc.ListComments(tg.ctx, core.TaskRef{ID: task.ID})
			mustf(t, tg, err, "reading the comments")
			return sig{
				"same_id": moved.Task.ID == task.ID, "old_ref_resolves": again.ID == task.ID,
				"new_ref": again.Ref == moved.Task.Ref, "from_ref": moved.FromRef == task.Ref,
				"in_target": moved.Project == to.Key, "status_kept": moved.StatusKept,
				"tags": moved.Task.Tags, "comments": len(comments),
			}, nil
		},
	},
	{
		name:   "bulk round-trip",
		covers: []string{"CreateProject", "CreateTask", "BulkTasks", "GetTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			a, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "a"})
			mustf(t, tg, err, "creating task a")
			b, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "b"})
			mustf(t, tg, err, "creating task b")
			result, err := tg.svc.BulkTasks(tg.ctx, core.BulkTaskInput{
				Action: core.BulkPriority, Priority: core.PriorityHighest,
				Refs: []string{a.Ref, b.Ref, p.Key + "-999"},
			})
			if err != nil {
				return nil, err
			}
			got, err := tg.svc.GetTask(tg.ctx, core.TaskRef{ID: b.ID})
			mustf(t, tg, err, "reading task b")
			codes := make([]string, 0, len(result.Outcomes))
			for _, o := range result.Outcomes {
				codes = append(codes, o.Code)
			}
			return sig{"applied": result.Applied, "refused": result.Refused, "codes": codes, "priority": int(got.Priority)}, nil
		},
	},
	{
		name: "template round-trip",
		covers: []string{"CreateProject", "CreateTask", "SaveTemplate", "GetTemplate", "ListTemplates",
			"UpdateTemplate", "UseTemplate", "DeleteTemplate", "TaskTree"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			from := h.newProject(t, tg)
			to := h.newProject(t, tg)
			root, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: from.Key, Title: "root {N}", Tags: []string{"x"}})
			mustf(t, tg, err, "creating the root")
			_, err = tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: from.Key, Title: "child", ParentRef: root.Ref})
			mustf(t, tg, err, "creating the child")
			name := "tpl-" + from.Key
			saved, err := tg.svc.SaveTemplate(tg.ctx, core.SaveTemplateInput{Name: name, TaskRef: root.Ref, WithSubtasks: true})
			if err != nil {
				return nil, err
			}
			listed, _, err := tg.svc.ListTemplates(tg.ctx, core.TemplateFilter{ProjectRef: from.Key})
			mustf(t, tg, err, "listing templates")
			wide := ""
			_, err = tg.svc.UpdateTemplate(tg.ctx, name, core.UpdateTemplateInput{ProjectRef: &wide})
			mustf(t, tg, err, "making the template tenant-wide")
			made, err := tg.svc.UseTemplate(tg.ctx, name, core.UseTemplateInput{ProjectRef: to.Key})
			mustf(t, tg, err, "using the template")
			tree, err := tg.svc.TaskTree(tg.ctx, core.TaskRef{ID: made.ID}, 0)
			mustf(t, tg, err, "reading the made tree")
			shown, err := tg.svc.GetTemplate(tg.ctx, name)
			mustf(t, tg, err, "showing the template")
			mustf(t, tg, tg.svc.DeleteTemplate(tg.ctx, name), "deleting the template")
			titles := make([]string, 0, len(tree))
			for _, task := range tree {
				titles = append(titles, task.Title)
			}
			return sig{
				"subtasks": len(saved.Task.Subtasks), "listed": len(listed), "titles": titles, "tags": made.Tags,
				"moved": made.ProjectID == to.ID, "uses": shown.Uses, "wide": shown.TenantWide(),
			}, nil
		},
	},
	{
		name:   "dependencies round-trip",
		covers: []string{"CreateProject", "CreateTask", "AddDependency", "ListDependencies"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			a, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "a"})
			mustf(t, tg, err, "creating task a")
			b, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "b"})
			mustf(t, tg, err, "creating task b")
			err = tg.svc.AddDependency(tg.ctx, core.TaskRef{ID: a.ID}, core.TaskRef{ID: b.ID})
			if err != nil {
				return nil, err
			}
			deps, err := tg.svc.ListDependencies(tg.ctx, core.TaskRef{ID: a.ID})
			mustf(t, tg, err, "listing dependencies")
			return sig{"dep_count": len(deps)}, nil
		},
	},
	{
		name:   "listing with a status filter",
		covers: []string{"CreateProject", "CreateTask", "TransitionTask", "ListTasks"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			todo, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "stays todo"})
			mustf(t, tg, err, "creating a todo task")
			doing, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "moves on"})
			mustf(t, tg, err, "creating a second task")
			_, err = tg.svc.TransitionTask(tg.ctx, core.TaskRef{ID: doing.ID}, core.TransitionInput{To: "doing"})
			mustf(t, tg, err, "transitioning the second task")

			page, err := tg.svc.ListTasks(tg.ctx, core.TaskFilter{ProjectKeys: []string{p.Key}, Statuses: []string{"todo"}})
			if err != nil {
				return nil, err
			}
			titles := make([]string, len(page.Tasks))
			for i, tsk := range page.Tasks {
				titles[i] = tsk.Title
			}
			_ = todo
			return sig{"titles": titles}, nil
		},
	},
	{
		name:   "keyset pagination visits every task exactly once",
		covers: []string{"CreateProject", "CreateTask", "ListTasks"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			const n = 5
			want := map[string]bool{}
			for i := 0; i < n; i++ {
				title := "task-" + string(rune('a'+i))
				_, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: title})
				mustf(t, tg, err, "creating task %d", i)
				want[title] = true
			}
			seen := map[string]bool{}
			cursor := ""
			for i := 0; i < n+1; i++ { // one extra round trip would prove a broken cursor loops forever
				page, err := tg.svc.ListTasks(tg.ctx, core.TaskFilter{
					ProjectKeys: []string{p.Key}, Page: core.Page{Limit: 2, Cursor: cursor},
				})
				if err != nil {
					return nil, err
				}
				for _, tsk := range page.Tasks {
					if seen[tsk.Title] {
						t.Fatalf("[%s] keyset pagination revisited %q", tg.name, tsk.Title)
					}
					seen[tsk.Title] = true
				}
				if page.NextCursor == "" {
					break
				}
				cursor = page.NextCursor
			}
			return sig{"seen": len(seen), "matches_created": reflect.DeepEqual(seen, want)}, nil
		},
	},
	{
		name:   "a stale version update is a conflict",
		covers: []string{"CreateProject", "CreateTask", "UpdateTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			title := "first edit"
			_, err = tg.svc.UpdateTask(tg.ctx, core.TaskRef{ID: task.ID}, core.UpdateTaskInput{Title: &title})
			mustf(t, tg, err, "the first edit")
			stale := "second edit, stale version"
			_, err = tg.svc.UpdateTask(tg.ctx, core.TaskRef{ID: task.ID},
				core.UpdateTaskInput{Title: &stale, Version: task.Version})
			return nil, err
		},
	},
	{
		name:   "a scope-restricted actor is forbidden from writing",
		covers: []string{"CreateProject", "CreateTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			svc, ctx := h.scoped(tg, core.ScopeTaskRead)
			_, err := svc.CreateTask(ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "should be refused"})
			return nil, err
		},
	},
	{
		name:   "event subscription over the wire",
		covers: []string{"Subscribe"},
		exempt: "already exercised end to end, with precise timing assertions, by " +
			"TestDirectDatabaseWriteReachesAConnectedWebSocketClient and its neighbours in " +
			"outbox_test.go; duplicating that here would only add a second flaky-timing surface " +
			"for the same coverage",
	},
	{
		name:   "poll the events after a cursor",
		covers: []string{"CreateProject", "CreateTask", "PollEvents"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			start, err := tg.svc.PollEvents(tg.ctx, core.EventPollInput{})
			if err != nil {
				return nil, err
			}
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "polled"})
			mustf(t, tg, err, "creating the task")
			page, err := tg.svc.PollEvents(tg.ctx, core.EventPollInput{
				SinceSeq: start.NextSeq, Types: []core.EventType{"task.*"}, ProjectIDs: []string{p.ID},
			})
			if err != nil {
				return nil, err
			}
			again, err := tg.svc.PollEvents(tg.ctx, core.EventPollInput{SinceSeq: page.NextSeq})
			if err != nil {
				return nil, err
			}
			out := sig{"events": len(page.Events), "caught_up": len(again.Events), "stays": again.NextSeq == page.NextSeq}
			if len(page.Events) > 0 {
				e := page.Events[0]
				out["type"] = string(e.Type)
				out["subject"] = e.SubjectID == task.ID
				out["after_cursor"] = e.Seq > start.NextSeq
				out["next_is_last"] = page.NextSeq == page.Events[len(page.Events)-1].Seq
			}
			return out, nil
		},
	},
	{
		name:   "a poll naming an unknown event type is invalid",
		covers: []string{"PollEvents"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.PollEvents(tg.ctx, core.EventPollInput{Types: []core.EventType{"task.invented"}})
			return nil, err
		},
	},
	{
		name:   "a poll waiting longer than the cap is invalid",
		covers: []string{"PollEvents"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.PollEvents(tg.ctx, core.EventPollInput{Wait: core.Duration(26 * time.Second)})
			return nil, err
		},
	},
	{
		name:   "polling events without event:subscribe is forbidden",
		covers: []string{"PollEvents"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			svc, ctx := h.scoped(tg, core.ScopeTaskRead)
			_, err := svc.PollEvents(ctx, core.EventPollInput{})
			return nil, err
		},
	},
	{
		name:   "read a project back by key",
		covers: []string{"CreateProject", "GetProject"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			got, err := tg.svc.GetProject(tg.ctx, p.Key)
			if err != nil {
				return nil, err
			}
			return sig{"key": got.Key == p.Key, "name": got.Name == p.Name}, nil
		},
	},
	{
		name:   "read an unknown project",
		covers: []string{"GetProject"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.GetProject(tg.ctx, "nosuchproject")
			return nil, err
		},
	},
	{
		name:   "a duplicate project key is a conflict",
		covers: []string{"CreateProject"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			_, err := tg.svc.CreateProject(tg.ctx, core.CreateProjectInput{Key: p.Key, Name: "second"})
			return nil, err
		},
	},
	{
		name:   "a malformed project key is rejected",
		covers: []string{"CreateProject"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.CreateProject(tg.ctx, core.CreateProjectInput{Key: "Not A Key!", Name: "x"})
			return nil, err
		},
	},
	{
		name:   "update a project",
		covers: []string{"CreateProject", "UpdateProject", "GetProject"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			name := "renamed"
			updated, err := tg.svc.UpdateProject(tg.ctx, p.Key, core.UpdateProjectInput{Name: &name})
			if err != nil {
				return nil, err
			}
			got, err := tg.svc.GetProject(tg.ctx, p.Key)
			mustf(t, tg, err, "reading the project back")
			return sig{"name": updated.Name, "persisted": got.Name}, nil
		},
	},
	{
		name:   "a new project key renames references and the old key still resolves",
		covers: []string{"CreateProject", "CreateTask", "UpdateProject", "GetProject", "GetTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "kept"})
			mustf(t, tg, err, "creating a task")
			key := p.Key + "x"
			updated, err := tg.svc.UpdateProject(tg.ctx, p.Key, core.UpdateProjectInput{Key: &key})
			if err != nil {
				return nil, err
			}
			byOld, err := tg.svc.GetProject(tg.ctx, p.Key)
			mustf(t, tg, err, "reading the project by its old key")
			old, err := tg.svc.GetTask(tg.ctx, core.MustParseTaskRef(task.Ref))
			mustf(t, tg, err, "reading the task by its old reference")
			return sig{"key": updated.Key == key, "old_key_resolves": byOld.Key == key,
				"old_ref_resolves": old.ID == task.ID, "ref_renamed": old.Ref == key+"-1"}, nil
		},
	},
	{
		name:   "a project key held by another project is a conflict",
		covers: []string{"CreateProject", "UpdateProject"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			a, b := h.newProject(t, tg), h.newProject(t, tg)
			_, err := tg.svc.UpdateProject(tg.ctx, b.Key, core.UpdateProjectInput{Key: &a.Key})
			return nil, err
		},
	},
	{
		name:   "archiving hides a project from the default listing",
		covers: []string{"CreateProject", "ArchiveProject", "ListProjects"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			if err := tg.svc.ArchiveProject(tg.ctx, p.Key); err != nil {
				return nil, err
			}
			live, _, err := tg.svc.ListProjects(tg.ctx, core.ProjectFilter{Keys: []string{p.Key}})
			mustf(t, tg, err, "listing live projects")
			all, _, err := tg.svc.ListProjects(tg.ctx, core.ProjectFilter{Keys: []string{p.Key}, IncludeArchived: true})
			mustf(t, tg, err, "listing archived projects too")
			return sig{"live": len(live), "including_archived": len(all)}, nil
		},
	},
	{
		name:   "delete then read a project is not found",
		covers: []string{"CreateProject", "DeleteProject", "GetProject"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			_, err := tg.svc.DeleteProject(tg.ctx, p.Key, core.DeleteProjectInput{})
			mustf(t, tg, err, "deleting the project")
			_, err = tg.svc.GetProject(tg.ctx, p.Key)
			return nil, err
		},
	},
	{
		name:   "a project holding tasks is deleted only with a choice, and moving keeps the task",
		covers: []string{"PlanProjectDeletion", "DeleteProject"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			from, to := h.newProject(t, tg), h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: from.Key, Title: "travels"})
			mustf(t, tg, err, "creating the task")
			_, refused := tg.svc.DeleteProject(tg.ctx, from.Key, core.DeleteProjectInput{})
			plan, err := tg.svc.PlanProjectDeletion(tg.ctx, from.Key, core.DeleteProjectInput{MoveTasksTo: to.Key})
			mustf(t, tg, err, "planning the move")
			done, err := tg.svc.DeleteProject(tg.ctx, from.Key, core.DeleteProjectInput{MoveTasksTo: to.Key})
			mustf(t, tg, err, "deleting with a move")
			moved, err := tg.svc.GetTask(tg.ctx, core.TaskRef{ID: task.ID})
			mustf(t, tg, err, "reading the moved task")
			return sig{"refused": string(core.KindOf(refused)), "planned": plan.Tasks,
				"moved": done.Tasks, "home": moved.ProjectID == to.ID}, nil
		},
	},
	{
		name:   "field definitions round-trip",
		covers: []string{"CreateProject", "PutFieldDef", "ListFieldDefs"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			def, err := tg.svc.PutFieldDef(tg.ctx, p.Key, core.FieldDefInput{
				Key: "severity", Label: "Severity", Type: core.FieldEnum, EnumOptions: []string{"low", "high"},
			})
			if err != nil {
				return nil, err
			}
			defs, err := tg.svc.ListFieldDefs(tg.ctx, p.Key)
			mustf(t, tg, err, "listing field definitions")
			return sig{"key": def.Key, "count": len(defs), "options": defs[0].EnumOptions}, nil
		},
	},
	{
		name:   "delete a field definition",
		covers: []string{"CreateProject", "PutFieldDef", "DeleteFieldDef", "ListFieldDefs"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			_, err := tg.svc.PutFieldDef(tg.ctx, p.Key, core.FieldDefInput{Key: "owner", Label: "Owner", Type: core.FieldString})
			mustf(t, tg, err, "defining the field")
			if err := tg.svc.DeleteFieldDef(tg.ctx, p.Key, "owner"); err != nil {
				return nil, err
			}
			defs, err := tg.svc.ListFieldDefs(tg.ctx, p.Key)
			mustf(t, tg, err, "listing field definitions")
			return sig{"count": len(defs)}, nil
		},
	},
	{
		name:   "an enum field with no options is rejected",
		covers: []string{"CreateProject", "PutFieldDef"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			_, err := tg.svc.PutFieldDef(tg.ctx, p.Key, core.FieldDefInput{Key: "sev", Label: "Sev", Type: core.FieldEnum})
			return nil, err
		},
	},
	{
		name:   "workflows round-trip",
		covers: []string{"PutWorkflow", "GetWorkflow", "ListWorkflows"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			key := "w" + randSuffix()
			put, err := tg.svc.PutWorkflow(tg.ctx, matrixWorkflow(key))
			if err != nil {
				return nil, err
			}
			got, err := tg.svc.GetWorkflow(tg.ctx, key)
			mustf(t, tg, err, "reading the workflow back")
			all, err := tg.svc.ListWorkflows(tg.ctx)
			mustf(t, tg, err, "listing workflows")
			return sig{
				"named":   put.Name == "Matrix "+key,
				"initial": got.Definition.Initial,
				"states":  len(got.Definition.States),
				"listed":  len(all),
			}, nil
		},
	},
	{
		name:   "delete a workflow",
		covers: []string{"PutWorkflow", "DeleteWorkflow", "GetWorkflow"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			key := "w" + randSuffix()
			_, err := tg.svc.PutWorkflow(tg.ctx, matrixWorkflow(key))
			mustf(t, tg, err, "defining the workflow")
			if err := tg.svc.DeleteWorkflow(tg.ctx, key); err != nil {
				return nil, err
			}
			_, err = tg.svc.GetWorkflow(tg.ctx, key)
			return nil, err
		},
	},
	{
		name:   "read the artifact limits in force",
		covers: []string{"ArtifactLimits"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			lim, err := tg.svc.ArtifactLimits(tg.ctx)
			if err != nil {
				return nil, err
			}
			return sig{
				"max":    lim.MaxBytes,
				"server": lim.ServerMaxBytes,
				"types":  lim.AllowedTypes,
			}, nil
		},
	},
	{
		name:   "read the session policy a tenant tightened",
		covers: []string{"UpdateTenant", "SessionPolicy"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			ttl, idle, keep := core.Duration(8*time.Hour), core.Duration(30*time.Minute), "7d"
			_, err := tg.svc.UpdateTenant(tg.ctx, "", core.UpdateTenantInput{
				SessionTTL: &ttl, SessionIdleTimeout: &idle, SessionRememberTTL: &keep,
			})
			mustf(t, tg, err, "tightening the session settings")
			p, err := tg.svc.SessionPolicy(tg.ctx)
			if err != nil {
				return nil, err
			}
			return sig{
				"ttl": p.TTL.String(), "idle": p.IdleTimeout.String(), "remember": p.RememberTTL.String(),
				"server_ttl": p.ServerTTL.String(), "offered": p.RememberOffered(),
			}, nil
		},
	},
	{
		name:   "refuse a tenant session lifetime past the server's",
		covers: []string{"UpdateTenant"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			long := core.Duration(48 * time.Hour)
			_, err := tg.svc.UpdateTenant(tg.ctx, "", core.UpdateTenantInput{SessionTTL: &long})
			return nil, err
		},
	},
	{
		name:   "list the built-in workflow templates",
		covers: []string{"ListWorkflowTemplates"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			all, err := tg.svc.ListWorkflowTemplates(tg.ctx)
			if err != nil {
				return nil, err
			}
			first := all[0]
			return sig{
				"count":   len(all),
				"key":     first.Key,
				"purpose": first.Purpose,
				"states":  first.States,
				"fields":  len(all[1].Fields),
			}, nil
		},
	},
	{
		name:   "apply a workflow template under a key of its own",
		covers: []string{"ApplyWorkflowTemplate", "GetWorkflow"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			key := "w" + randSuffix()
			wf, err := tg.svc.ApplyWorkflowTemplate(tg.ctx, "tix-dev-review", core.ApplyWorkflowTemplateInput{As: key})
			if err != nil {
				return nil, err
			}
			got, err := tg.svc.GetWorkflow(tg.ctx, key)
			mustf(t, tg, err, "reading the applied workflow back")
			return sig{
				"same":    wf.Key == key && got.ID == wf.ID,
				"name":    got.Name,
				"initial": got.Definition.Initial,
				"states":  len(got.Definition.States),
				"edges":   len(got.Definition.Transitions),
			}, nil
		},
	},
	{
		name:   "applying a workflow template onto a taken key is a conflict",
		covers: []string{"ApplyWorkflowTemplate"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			key := "w" + randSuffix()
			_, err := tg.svc.ApplyWorkflowTemplate(tg.ctx, "tix-kanban", core.ApplyWorkflowTemplateInput{As: key})
			mustf(t, tg, err, "applying the template the first time")
			_, err = tg.svc.ApplyWorkflowTemplate(tg.ctx, "tix-kanban", core.ApplyWorkflowTemplateInput{As: key})
			return nil, err
		},
	},
	{
		name:   "a project created from a workflow template gets its fields",
		covers: []string{"CreateProject", "ListFieldDefs"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			key := "p" + randSuffix()
			p, err := tg.svc.CreateProject(tg.ctx, core.CreateProjectInput{Key: key, Name: "From a template",
				WorkflowTemplate: "tix-sales"})
			if err != nil {
				return nil, err
			}
			fields, err := tg.svc.ListFieldDefs(tg.ctx, p.Key)
			mustf(t, tg, err, "listing the template's fields")
			keys := make([]string, 0, len(fields))
			for _, f := range fields {
				keys = append(keys, f.Key)
			}
			return sig{"fields": strings.Join(keys, ",")}, nil
		},
	},
	{
		name:   "a workflow whose initial state is undefined is rejected",
		covers: []string{"PutWorkflow"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			in := matrixWorkflow("w" + randSuffix())
			in.Definition.Initial = "nowhere"
			_, err := tg.svc.PutWorkflow(tg.ctx, in)
			return nil, err
		},
	},
	{
		name:   "restore a soft-deleted task",
		covers: []string{"CreateProject", "CreateTask", "DeleteTask", "RestoreTask", "GetTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			mustf(t, tg, tg.svc.DeleteTask(tg.ctx, core.TaskRef{ID: task.ID}, core.DeleteTaskInput{}), "deleting the task")
			restored, err := tg.svc.RestoreTask(tg.ctx, core.TaskRef{ID: task.ID})
			if err != nil {
				return nil, err
			}
			after, err := tg.svc.GetTask(tg.ctx, core.TaskRef{ID: task.ID})
			mustf(t, tg, err, "reading the restored task")
			return sig{"title": restored.Title, "readable_again": after.Title}, nil
		},
	},
	{
		name:   "purge a task from the trash",
		covers: []string{"CreateProject", "CreateTask", "DeleteTask", "PurgeTask", "RestoreTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			mustf(t, tg, tg.svc.DeleteTask(tg.ctx, core.TaskRef{ID: task.ID}, core.DeleteTaskInput{}), "deleting the task")
			if err := tg.svc.PurgeTask(tg.ctx, core.TaskRef{ID: task.ID}); err != nil {
				return nil, err
			}
			_, err = tg.svc.RestoreTask(tg.ctx, core.TaskRef{ID: task.ID})
			return sig{"restorable": err == nil, "kind": string(core.KindOf(err))}, nil
		},
	},
	{
		name:   "purging a task that is not in the trash",
		covers: []string{"CreateProject", "CreateTask", "PurgeTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			return nil, tg.svc.PurgeTask(tg.ctx, core.TaskRef{ID: task.ID})
		},
	},
	{
		name:   "the trash is on until a tenant admin turns it off",
		covers: []string{"TrashStatus"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			status, err := tg.svc.TrashStatus(tg.ctx)
			if err != nil {
				return nil, err
			}
			return sig{"enabled": status.Enabled}, nil
		},
	},
	{
		name:   "restoring a task that was never deleted",
		covers: []string{"CreateProject", "CreateTask", "RestoreTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			_, err = tg.svc.RestoreTask(tg.ctx, core.TaskRef{ID: task.ID})
			return nil, err
		},
	},
	{
		name:   "a task tree reaches its children",
		covers: []string{"CreateProject", "CreateTask", "TaskTree"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			parent, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "parent"})
			mustf(t, tg, err, "creating the parent")
			_, err = tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{
				ProjectRef: p.Key, Title: "child", ParentRef: parent.ID,
			})
			mustf(t, tg, err, "creating the child")
			tree, err := tg.svc.TaskTree(tg.ctx, core.TaskRef{ID: parent.ID}, 3)
			if err != nil {
				return nil, err
			}
			titles := make([]string, len(tree))
			for i, tsk := range tree {
				titles[i] = tsk.Title
			}
			return sig{"titles": titles}, nil
		},
	},
	{
		name:   "remove a dependency",
		covers: []string{"CreateProject", "CreateTask", "AddDependency", "RemoveDependency", "ListDependencies"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			a, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "a"})
			mustf(t, tg, err, "creating task a")
			b, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "b"})
			mustf(t, tg, err, "creating task b")
			mustf(t, tg, tg.svc.AddDependency(tg.ctx, core.TaskRef{ID: a.ID}, core.TaskRef{ID: b.ID}), "adding the dependency")
			if err := tg.svc.RemoveDependency(tg.ctx, core.TaskRef{ID: a.ID}, core.TaskRef{ID: b.ID}); err != nil {
				return nil, err
			}
			deps, err := tg.svc.ListDependencies(tg.ctx, core.TaskRef{ID: a.ID})
			mustf(t, tg, err, "listing dependencies")
			return sig{"dep_count": len(deps)}, nil
		},
	},
	{
		name:   "the dependency graph around a task",
		covers: []string{"CreateProject", "CreateTask", "AddDependency", "DependencyGraph"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			up, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "up"})
			mustf(t, tg, err, "creating task up")
			mid, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "mid"})
			mustf(t, tg, err, "creating task mid")
			down, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "down"})
			mustf(t, tg, err, "creating task down")
			mustf(t, tg, tg.svc.AddDependency(tg.ctx, core.TaskRef{ID: mid.ID}, core.TaskRef{ID: up.ID}), "mid waits on up")
			mustf(t, tg, tg.svc.AddDependency(tg.ctx, core.TaskRef{ID: down.ID}, core.TaskRef{ID: mid.ID}), "down waits on mid")
			g, err := tg.svc.DependencyGraph(tg.ctx, core.TaskRef{ID: mid.ID})
			if err != nil {
				return nil, err
			}
			layers := map[string]int{}
			for _, n := range g.Nodes {
				layers[n.Title] = n.Layer
			}
			return sig{"nodes": len(g.Nodes), "edges": len(g.Edges), "up": layers["up"], "down": layers["down"],
				"truncated": g.Truncated}, nil
		},
	},
	{
		name:   "a dependency on an unknown task",
		covers: []string{"CreateProject", "CreateTask", "AddDependency"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			a, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "a"})
			mustf(t, tg, err, "creating task a")
			err = tg.svc.AddDependency(tg.ctx, core.TaskRef{ID: a.ID}, core.TaskRef{ID: "nosuchtask00000000"})
			return nil, err
		},
	},
	{
		name:   "remove a tag",
		covers: []string{"CreateProject", "CreateTask", "AddTag", "RemoveTag", "GetTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			mustf(t, tg, tg.svc.AddTag(tg.ctx, core.TaskRef{ID: task.ID}, "urgent"), "adding the tag")
			if err := tg.svc.RemoveTag(tg.ctx, core.TaskRef{ID: task.ID}, "urgent"); err != nil {
				return nil, err
			}
			after, err := tg.svc.GetTask(tg.ctx, core.TaskRef{ID: task.ID})
			mustf(t, tg, err, "reading the task back")
			return sig{"tags": after.Tags}, nil
		},
	},
	{
		name:   "tags are listed for the tenant",
		covers: []string{"CreateProject", "CreateTask", "AddTag", "ListTags"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			mustf(t, tg, tg.svc.AddTag(tg.ctx, core.TaskRef{ID: task.ID}, "release"), "adding the tag")
			tags, err := tg.svc.ListTags(tg.ctx)
			if err != nil {
				return nil, err
			}
			names := make([]string, 0, len(tags))
			for _, tag := range tags {
				names = append(names, tag.Name)
			}
			sort.Strings(names)
			return sig{"names": names}, nil
		},
	},
	{
		name:   "edit a comment",
		covers: []string{"CreateProject", "CreateTask", "AddComment", "EditComment", "ListComments"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			comment, err := tg.svc.AddComment(tg.ctx, core.TaskRef{ID: task.ID}, "first")
			mustf(t, tg, err, "adding the comment")
			edited, err := tg.svc.EditComment(tg.ctx, comment.ID, "second")
			if err != nil {
				return nil, err
			}
			listed, err := tg.svc.ListComments(tg.ctx, core.TaskRef{ID: task.ID})
			mustf(t, tg, err, "listing comments")
			return sig{"body": edited.Body, "persisted": listed[0].Body}, nil
		},
	},
	{
		name:   "delete a comment",
		covers: []string{"CreateProject", "CreateTask", "AddComment", "DeleteComment", "ListComments"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			comment, err := tg.svc.AddComment(tg.ctx, core.TaskRef{ID: task.ID}, "regrettable")
			mustf(t, tg, err, "adding the comment")
			if err := tg.svc.DeleteComment(tg.ctx, comment.ID); err != nil {
				return nil, err
			}
			listed, err := tg.svc.ListComments(tg.ctx, core.TaskRef{ID: task.ID})
			mustf(t, tg, err, "listing comments")
			return sig{"count": len(listed)}, nil
		},
	},
	{
		name:   "react to a comment and take it back",
		covers: []string{"CreateProject", "CreateTask", "AddComment", "AddReaction", "RemoveReaction", "ListComments"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			comment, err := tg.svc.AddComment(tg.ctx, core.TaskRef{ID: task.ID}, "ship it")
			mustf(t, tg, err, "adding the comment")
			_, err = tg.svc.AddReaction(tg.ctx, comment.ID, "👍")
			mustf(t, tg, err, "reacting")
			_, err = tg.svc.AddReaction(tg.ctx, comment.ID, "👍")
			mustf(t, tg, err, "reacting again")
			both, err := tg.svc.AddReaction(tg.ctx, comment.ID, "🎉")
			if err != nil {
				return nil, err
			}
			left, err := tg.svc.RemoveReaction(tg.ctx, comment.ID, "👍")
			if err != nil {
				return nil, err
			}
			listed, err := tg.svc.ListComments(tg.ctx, core.TaskRef{ID: task.ID})
			mustf(t, tg, err, "listing comments")
			emoji := func(rs []core.Reaction) []string {
				out := []string{}
				for _, r := range rs {
					out = append(out, fmt.Sprintf("%s%d", r.Emoji, r.Count))
				}
				return out
			}
			return sig{"both": emoji(both.Reactions), "left": emoji(left.Reactions), "listed": emoji(listed[0].Reactions)}, nil
		},
	},
	{
		name:   "reacting with something that is not an emoji",
		covers: []string{"CreateProject", "CreateTask", "AddComment", "AddReaction"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			comment, err := tg.svc.AddComment(tg.ctx, core.TaskRef{ID: task.ID}, "hi")
			mustf(t, tg, err, "adding the comment")
			_, err = tg.svc.AddReaction(tg.ctx, comment.ID, "ok")
			return nil, err
		},
	},
	{
		name:   "taking back a reaction on an unknown comment",
		covers: []string{"RemoveReaction"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.RemoveReaction(tg.ctx, "nosuchcomment00000", "👍")
			return nil, err
		},
	},
	{
		name:   "editing an unknown comment",
		covers: []string{"EditComment"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.EditComment(tg.ctx, "nosuchcomment00000", "text")
			return nil, err
		},
	},
	{
		name:   "artifacts round-trip",
		covers: []string{"CreateProject", "CreateTask", "PutArtifact", "ListArtifacts"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			art, err := tg.svc.PutArtifact(tg.ctx, core.TaskRef{ID: task.ID}, core.ArtifactInput{
				Kind: core.ArtifactResult, Name: "summary", Payload: map[string]any{"exit": float64(0)},
			})
			if err != nil {
				return nil, err
			}
			listed, err := tg.svc.ListArtifacts(tg.ctx, core.TaskRef{ID: task.ID})
			mustf(t, tg, err, "listing artifacts")
			return sig{"kind": art.Kind, "count": len(listed), "payload": listed[0].Payload}, nil
		},
	},
	{
		name:   "an artifact with no kind is rejected",
		covers: []string{"CreateProject", "CreateTask", "PutArtifact"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			_, err = tg.svc.PutArtifact(tg.ctx, core.TaskRef{ID: task.ID}, core.ArtifactInput{Name: "nameless"})
			return nil, err
		},
	},
	{
		name:   "sweeping reclaims an expired lease",
		covers: []string{"CreateProject", "CreateTask", "ClaimTask", "SweepLeases", "GetTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			_, err = tg.svc.ClaimTask(tg.ctx, core.TaskRef{ID: task.ID}, core.ClaimInput{TTL: core.Duration(time.Minute)})
			mustf(t, tg, err, "claiming the task")
			h.clk.Advance(2 * time.Minute)
			swept, err := tg.svc.SweepLeases(tg.ctx, 10)
			if err != nil {
				return nil, err
			}
			after, err := tg.svc.GetTask(tg.ctx, core.TaskRef{ID: task.ID})
			mustf(t, tg, err, "reading the task back")
			return sig{"swept": swept, "claimed_by": after.ClaimedByActorID}, nil
		},
	},
	{
		name: "access levels and ceilings round-trip",
		covers: []string{"SetTenantFeature", "SetTaskLevel", "SetMemberCeiling", "CreateTask", "ListTasks",
			"UpdateProject", "PutProjectGrant", "UpdateTenant", "CreateToken", "PutWebhook", "WhoAmI"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			first, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "before"})
			mustf(t, tg, err, "creating a task before levels")
			_, offErr := tg.svc.SetTaskLevel(tg.ctx, core.TaskRef{ID: first.ID}, core.TaskLevelInput{Level: core.LevelPublic})
			_, err = tg.svc.SetTenantFeature(tg.ctx, "", core.FeatureTaskAccessLevels, core.SetTenantFeatureInput{Enabled: true})
			mustf(t, tg, err, "turning levels on")
			a, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "a", Level: core.LevelConfidential})
			mustf(t, tg, err, "creating a")
			b, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "b"})
			mustf(t, tg, err, "creating b")
			raised, err := tg.svc.SetTaskLevel(tg.ctx, core.TaskRef{ID: b.ID}, core.TaskLevelInput{Level: core.LevelRestricted})
			mustf(t, tg, err, "raising b")
			_, badLevel := tg.svc.SetTaskLevel(tg.ctx, core.TaskRef{ID: b.ID}, core.TaskLevelInput{Level: "secret"})
			page, err := tg.svc.ListTasks(tg.ctx, core.TaskFilter{ProjectKeys: []string{p.Key},
				Levels: []core.AccessLevel{core.LevelRestricted}})
			mustf(t, tg, err, "listing restricted")
			public := core.LevelPublic
			proj, err := tg.svc.UpdateProject(tg.ctx, p.Key, core.UpdateProjectInput{DefaultLevel: &public})
			mustf(t, tg, err, "setting the default level")
			who, err := tg.svc.WhoAmI(tg.ctx)
			mustf(t, tg, err, "whoami")
			member, err := tg.svc.SetMemberCeiling(tg.ctx, who.ID, core.MemberCeilingInput{Ceiling: core.LevelRestricted})
			mustf(t, tg, err, "setting a member ceiling")
			grant, err := tg.svc.PutProjectGrant(tg.ctx, p.Key, core.ProjectGrantInput{Subject: "group:eng",
				Role: core.ProjectRoleViewer, Ceiling: &public})
			mustf(t, tg, err, "granting with a ceiling")
			tenant, err := tg.svc.UpdateTenant(tg.ctx, "", core.UpdateTenantInput{
				RoleCeilings: map[core.Role]core.AccessLevel{core.RoleViewer: core.LevelPublic}})
			mustf(t, tg, err, "setting a role ceiling")
			tok, err := tg.svc.CreateToken(tg.ctx, core.CreateTokenInput{Name: "capped",
				Scopes: []core.Scope{core.ScopeTaskRead}, Ceiling: core.LevelInternal})
			mustf(t, tg, err, "minting a capped token")
			hook, err := tg.svc.PutWebhook(tg.ctx, core.WebhookInput{URL: "https://hooks.example.com/levels", Active: true})
			mustf(t, tg, err, "registering a webhook")
			return sig{
				"off":        core.KindOf(offErr),
				"a":          string(a.Level),
				"raised":     string(raised.Level),
				"bad":        core.KindOf(badLevel),
				"listed":     len(page.Tasks),
				"default":    string(proj.DefaultLevel),
				"whoami":     string(who.Ceilings.Default),
				"member":     string(member.Ceiling),
				"grant":      string(grant.Ceiling),
				"roles":      fmt.Sprint(tenant.RoleCeilings),
				"token":      string(tok.Ceiling),
				"hook_owner": hook.CreatedBy == who.ID,
			}, nil
		},
	},
	{
		name:   "explain an access decision",
		covers: []string{"CreateProject", "CreateTask", "ExplainAccess"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "explained"})
			mustf(t, tg, err, "creating the task")
			read, err := tg.svc.ExplainAccess(tg.ctx, core.AccessExplainInput{Target: task.Ref})
			mustf(t, tg, err, "explaining a read")
			project, err := tg.svc.ExplainAccess(tg.ctx, core.AccessExplainInput{Target: p.Key, Action: "grant"})
			mustf(t, tg, err, "explaining a project")
			_, bad := tg.svc.ExplainAccess(tg.ctx, core.AccessExplainInput{Target: task.Ref, Action: "fly"})
			_, missing := tg.svc.ExplainAccess(tg.ctx, core.AccessExplainInput{Target: p.Key + "-999"})
			return sig{
				"read": string(read.Verdict), "action": read.Action, "kind": read.Target.Kind,
				"factors": len(read.Factors) > 0, "project": project.Action, "project_kind": project.Target.Kind,
				"bad": core.KindOf(bad), "missing": core.KindOf(missing),
			}, nil
		},
	},
	{
		name: "agent and token visibility modes round-trip",
		covers: []string{"SetTenantFeature", "CreateAgent", "SetAgentVisibility", "GetActor", "CreateToken",
			"ListTokens", "RotateToken", "WhoAmI"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, offErr := tg.svc.CreateAgent(tg.ctx, core.CreateAgentInput{Handle: "vis-off", Visibility: core.VisibilityAssigned})
			_, err := tg.svc.SetTenantFeature(tg.ctx, "", core.FeatureAgentVisibility, core.SetTenantFeatureInput{Enabled: true})
			mustf(t, tg, err, "turning visibility on")
			agent, err := tg.svc.CreateAgent(tg.ctx, core.CreateAgentInput{Handle: "vis-bot", Visibility: core.VisibilityClaimable})
			mustf(t, tg, err, "creating a claimable agent")
			changed, err := tg.svc.SetAgentVisibility(tg.ctx, agent.Handle, core.SetAgentVisibilityInput{Visibility: core.VisibilityAssigned})
			mustf(t, tg, err, "making it assigned")
			read, err := tg.svc.GetActor(tg.ctx, agent.ID)
			mustf(t, tg, err, "reading the agent")
			_, bad := tg.svc.SetAgentVisibility(tg.ctx, agent.ID, core.SetAgentVisibilityInput{Visibility: "mine"})
			_, person := tg.svc.SetAgentVisibility(tg.ctx, h.adminActor.ID, core.SetAgentVisibilityInput{Visibility: core.VisibilityAssigned})
			tok, err := tg.svc.CreateToken(tg.ctx, core.CreateTokenInput{Name: "vis-run", ActorID: agent.Handle,
				Scopes: []core.Scope{core.ScopeTaskRead}, Visibility: core.VisibilityClaimable})
			mustf(t, tg, err, "minting a claimable token")
			rotated, err := tg.svc.RotateToken(tg.ctx, tok.ID, core.RotateTokenInput{})
			mustf(t, tg, err, "rotating it")
			tokens, err := tg.svc.ListTokens(tg.ctx, agent.ID)
			mustf(t, tg, err, "listing the agent's tokens")
			modes := []string{}
			for _, k := range tokens {
				modes = append(modes, string(k.Visibility))
			}
			who, err := tg.svc.WhoAmI(tg.ctx)
			mustf(t, tg, err, "whoami")
			return sig{
				"off": core.KindOf(offErr), "created": string(agent.Visibility), "changed": string(changed.Visibility),
				"read": string(read.Visibility), "bad": core.KindOf(bad), "person": core.KindOf(person),
				"token": string(tok.Visibility), "rotated": string(rotated.Visibility), "listed": fmt.Sprint(modes),
				"whoami": who.EffectiveVisibility,
			}, nil
		},
	},
	{
		name:   "snooze hides a task until it wakes",
		covers: []string{"CreateProject", "CreateTask", "SnoozeTask", "UnsnoozeTask", "WakeSnoozed", "ListTasks", "ClaimTask"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			a, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "a"})
			mustf(t, tg, err, "creating a")
			b, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "b"})
			mustf(t, tg, err, "creating b")
			titles := func(f core.TaskFilter) []string {
				f.ProjectKeys = []string{p.Key}
				f.Page.Sort = core.SortSeq
				page, err := tg.svc.ListTasks(tg.ctx, f)
				mustf(t, tg, err, "listing")
				out := []string{}
				for _, task := range page.Tasks {
					out = append(out, task.Title)
				}
				return out
			}
			if _, err := tg.svc.SnoozeTask(tg.ctx, core.TaskRef{ID: a.ID},
				core.SnoozeInput{Until: h.clk.Now().Add(time.Hour)}); err != nil {
				return nil, err
			}
			if _, err := tg.svc.SnoozeTask(tg.ctx, core.TaskRef{ID: b.ID},
				core.SnoozeInput{Until: h.clk.Now().Add(3 * time.Hour)}); err != nil {
				return nil, err
			}
			_, claimErr := tg.svc.ClaimTask(tg.ctx, core.TaskRef{ID: a.ID}, core.ClaimInput{})
			hidden := titles(core.TaskFilter{})
			only := titles(core.TaskFilter{Snoozed: core.Yes})
			both := titles(core.TaskFilter{IncludeSnoozed: true})
			if _, err := tg.svc.UnsnoozeTask(tg.ctx, core.TaskRef{ID: b.ID}); err != nil {
				return nil, err
			}
			h.clk.Advance(2 * time.Hour)
			woken, err := tg.svc.WakeSnoozed(tg.ctx, 10)
			if err != nil {
				return nil, err
			}
			return sig{"hidden": hidden, "only": only, "both": both, "claim": core.KindOf(claimErr),
				"woken": woken, "after": titles(core.TaskFilter{})}, nil
		},
	},
	{
		name:   "the audit log records a task creation",
		covers: []string{"CreateProject", "CreateTask", "ListAudit"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating the task")
			entries, _, err := tg.svc.ListAudit(tg.ctx, core.AuditFilter{SubjectType: "task", SubjectID: task.ID})
			if err != nil {
				return nil, err
			}
			actions := make([]string, len(entries))
			for i, e := range entries {
				actions[i] = e.Action
			}
			return sig{"actions": actions}, nil
		},
	},
	{
		name:   "the audit filter, its facets and its readable rows agree",
		covers: []string{"AuditFacets"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "read me"})
			mustf(t, tg, err, "creating the task")
			_, err = tg.svc.AddComment(tg.ctx, core.TaskRef{ID: task.ID}, "a note")
			mustf(t, tg, err, "commenting")
			entries, _, err := tg.svc.ListAudit(tg.ctx, core.AuditFilter{TaskIDs: []string{task.Ref},
				Expr: "project:" + p.Key + " -kind:comment action:task.*", Display: true})
			if err != nil {
				return nil, err
			}
			if len(entries) == 0 {
				t.Errorf("%s: the filter selected none of the task's own entries", tg.name)
			}
			rows := make([]string, len(entries))
			for i, e := range entries {
				title := ""
				if e.Display != nil && e.Display.Task != nil {
					title = e.Display.Task.Title
				}
				rows[i] = e.Action + " " + title
			}
			_, _, badErr := tg.svc.ListAudit(tg.ctx, core.AuditFilter{Expr: "kind:spaceship"})
			facets, err := tg.svc.AuditFacets(tg.ctx)
			if err != nil {
				return nil, err
			}
			return sig{"rows": rows, "bad": core.KindOf(badErr), "kinds": len(facets.Kinds),
				"actions": len(facets.Actions), "vias": len(facets.Vias)}, nil
		},
	},
	{
		name:   "the retention policy round-trips",
		covers: []string{"GetRetention", "PutRetention"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			before, err := tg.svc.GetRetention(tg.ctx)
			if err != nil {
				return nil, err
			}
			next := *before
			next.Events = core.Duration(72 * time.Hour)
			put, err := tg.svc.PutRetention(tg.ctx, next)
			if err != nil {
				return nil, err
			}
			after, err := tg.svc.GetRetention(tg.ctx)
			mustf(t, tg, err, "reading the policy back")
			return sig{
				"default_events": before.Events,
				"put_events":     put.Events,
				"read_back":      after.Events,
				"audit":          after.AuditEntries,
			}, nil
		},
	},
	{
		name: "scim is enabled, its token rotated, a group mapped and it is turned off",
		covers: []string{"GetSCIM", "EnableSCIM", "RotateSCIMToken", "MapSCIMGroup", "UnmapSCIMGroup",
			"DisableSCIM"},
		run: func(t *testing.T, tg target, _ *matrixHarness) (sig, error) {
			before, err := tg.svc.GetSCIM(tg.ctx)
			if err != nil {
				return nil, err
			}
			on, err := tg.svc.EnableSCIM(tg.ctx)
			mustf(t, tg, err, "enabling scim")
			again, err := tg.svc.EnableSCIM(tg.ctx)
			mustf(t, tg, err, "enabling scim again")
			rotated, err := tg.svc.RotateSCIMToken(tg.ctx)
			mustf(t, tg, err, "rotating the scim token")
			mapped, err := tg.svc.MapSCIMGroup(tg.ctx, core.SCIMGroupRoleInput{Group: "Engineering", Role: core.RoleMember})
			mustf(t, tg, err, "mapping a group")
			_, badRole := tg.svc.MapSCIMGroup(tg.ctx, core.SCIMGroupRoleInput{Group: "x", Role: "owner"})
			listed, err := tg.svc.GetSCIM(tg.ctx)
			mustf(t, tg, err, "reading scim")
			mustf(t, tg, tg.svc.UnmapSCIMGroup(tg.ctx, "engineering"), "unmapping a group")
			missing := tg.svc.UnmapSCIMGroup(tg.ctx, "engineering")
			off, err := tg.svc.DisableSCIM(tg.ctx)
			mustf(t, tg, err, "disabling scim")
			return sig{
				"before_enabled": before.Enabled,
				"path":           before.Path,
				"minted":         on.Token != "",
				"reminted":       again.Token != "",
				"rotated":        rotated.Token != "" && rotated.Token != on.Token,
				"live_tokens":    len(rotated.Tokens),
				"mapped":         mapped.Group + "=" + string(mapped.Role),
				"bad_role":       core.KindOf(badRole),
				"mappings":       len(listed.GroupRoles),
				"unmap_missing":  core.KindOf(missing),
				"off":            off.Enabled,
				"kept_tokens":    len(off.Tokens),
			}, nil
		},
	},
	{
		name:   "housekeeping is set per tenant and per project and previewed",
		covers: []string{"GetHousekeeping", "PutHousekeeping", "RunHousekeeping"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			if _, err := tg.svc.PutHousekeeping(tg.ctx, core.HousekeepingInput{Done: "30", Trash: "90"}); err != nil {
				return nil, err
			}
			put, err := tg.svc.PutHousekeeping(tg.ctx, core.HousekeepingInput{Project: p.Key, Done: "off"})
			if err != nil {
				return nil, err
			}
			got, err := tg.svc.GetHousekeeping(tg.ctx, p.Key)
			mustf(t, tg, err, "reading the project's housekeeping")
			res, err := tg.svc.RunHousekeeping(tg.ctx, core.HousekeepingRunInput{DryRun: true, Project: p.Key})
			mustf(t, tg, err, "previewing housekeeping")
			_, inherit := tg.svc.PutHousekeeping(tg.ctx, core.HousekeepingInput{Done: "inherit"})
			return sig{
				"put_done":       put.Effective.Days(core.RuleDone),
				"effective_done": got.Effective.Days(core.RuleDone),
				"tenant_done":    got.Tenant.Days(core.RuleDone),
				"trash":          got.Effective.Days(core.RuleTrash),
				"inherits_trash": got.Override.Trash == nil,
				"dry_run":        res.DryRun,
				"pending":        res.Total(),
				"tenant_inherit": core.KindOf(inherit),
			}, nil
		},
	},
	{
		name:   "pruning in dry run removes nothing",
		covers: []string{"Prune"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			res, err := tg.svc.Prune(tg.ctx, core.PruneInput{DryRun: true, Limit: 10})
			if err != nil {
				return nil, err
			}
			return sig{"dry_run": res.DryRun, "events": res.Events, "audit": res.AuditEntries}, nil
		},
	},
	{
		name:   "who the credential speaks for",
		covers: []string{"WhoAmI"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			actor, err := tg.svc.WhoAmI(tg.ctx)
			if err != nil {
				return nil, err
			}
			// Identity itself is not comparable here and a divergence in it
			// would be no finding: the direct target carries a user actor in
			// its context, while the remote target presents the admin's bearer
			// token, so the server answers with the agent that token names.
			// What must agree is the tenant the credential lands in and the
			// authority it carries.
			return sig{
				"tenant": actor.TenantID == h.tenantID,
				"named":  actor.Handle != "",
				"scopes": actor.Scopes,
			}, nil
		},
	},
	{
		name:   "resolve an actor by identifier",
		covers: []string{"GetActor"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			actor, err := tg.svc.GetActor(tg.ctx, h.adminActor.ID)
			if err != nil {
				return nil, err
			}
			return sig{"handle": actor.Handle, "kind": actor.Kind}, nil
		},
	},
	{
		name:   "resolve an unknown actor",
		covers: []string{"GetActor"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.GetActor(tg.ctx, "nosuchactor0000000")
			return nil, err
		},
	},
	{
		name:   "list the actor directory",
		covers: []string{"ListActors"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			actors, _, err := tg.svc.ListActors(tg.ctx, core.Page{Limit: 50})
			if err != nil {
				return nil, err
			}
			// The two targets do not hold the same actors: the remote one
			// authenticates as the agent its bearer token names, so a count
			// would diverge for a reason that is no finding. What must agree
			// is that the directory is this tenant's, ordered by handle, and
			// that it names the administrator.
			handles := make([]string, 0, len(actors))
			own := true
			for _, a := range actors {
				handles = append(handles, a.Handle)
				own = own && a.TenantID == h.tenantID
			}
			return sig{
				"own_tenant": own,
				"sorted":     slices.IsSorted(handles),
				"has_admin":  slices.Contains(handles, h.adminActor.Handle),
			}, nil
		},
	},
	{
		name:   "users round-trip",
		covers: []string{"CreateUser", "GetUser", "ListUsers"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			created, err := tg.svc.CreateUser(tg.ctx, core.CreateUserInput{
				Email: "one@example.test", Handle: "one", DisplayName: "One", Role: core.RoleMember,
			})
			if err != nil {
				return nil, err
			}
			got, err := tg.svc.GetUser(tg.ctx, created.ID)
			mustf(t, tg, err, "reading the user back")
			users, _, err := tg.svc.ListUsers(tg.ctx, core.UserFilter{Page: core.Page{Limit: 50}})
			mustf(t, tg, err, "listing users")
			return sig{"email": got.Email, "display_name": got.DisplayName, "count": len(users)}, nil
		},
	},
	{
		name:   "update then delete a user",
		covers: []string{"CreateUser", "UpdateUser", "DeleteUser", "GetUser"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			created, err := tg.svc.CreateUser(tg.ctx, core.CreateUserInput{
				Email: "two@example.test", Handle: "two", Role: core.RoleMember,
			})
			mustf(t, tg, err, "creating the user")
			name := "Renamed"
			updated, err := tg.svc.UpdateUser(tg.ctx, created.ID, core.UpdateUserInput{DisplayName: &name})
			if err != nil {
				return nil, err
			}
			if err := tg.svc.DeleteUser(tg.ctx, created.ID); err != nil {
				return nil, err
			}
			_, err = tg.svc.GetUser(tg.ctx, created.ID)
			return sig{"display_name": updated.DisplayName, "after_delete": core.KindOf(err)}, nil
		},
	},
	{
		name:   "a duplicate email is a conflict",
		covers: []string{"CreateUser"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.CreateUser(tg.ctx, core.CreateUserInput{Email: "dup@example.test", Handle: "dupa"})
			mustf(t, tg, err, "creating the first user")
			_, err = tg.svc.CreateUser(tg.ctx, core.CreateUserInput{Email: "dup@example.test", Handle: "dupb"})
			return nil, err
		},
	},
	{
		name:   "a short password is rejected",
		covers: []string{"CreateUser"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.CreateUser(tg.ctx, core.CreateUserInput{
				Email: "short@example.test", Handle: "short", Password: "short",
			})
			return nil, err
		},
	},
	{
		name:   "login with the right password",
		covers: []string{"CreateUser", "Login"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			user, err := tg.svc.CreateUser(tg.ctx, core.CreateUserInput{
				Email: "login@example.test", Handle: "login", Password: "correct horse battery",
			})
			mustf(t, tg, err, "creating the user")
			result, err := tg.svc.Login(tg.ctx, core.LoginInput{
				Email: "login@example.test", Password: "correct horse battery", Surface: core.SurfaceCLI,
			})
			if err != nil {
				return nil, err
			}
			// No tenant here requires a second factor, so a session arrives
			// in one step exactly as it did before the factor existed.
			if result.Session == nil {
				return sig{"challenged": true}, nil
			}
			return sig{
				"actor_matches": result.Session.ActorID == user.ID,
				"has_token":     result.Session.Token != "",
			}, nil
		},
	},
	{
		name:   "login asking to be kept signed in",
		covers: []string{"CreateUser", "Login"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.CreateUser(tg.ctx, core.CreateUserInput{
				Email: "kept@example.test", Handle: "kept", Password: "correct horse battery",
			})
			mustf(t, tg, err, "creating the user")
			result, err := tg.svc.Login(tg.ctx, core.LoginInput{
				Email: "kept@example.test", Password: "correct horse battery", Surface: core.SurfaceCLI,
				Remember: true,
			})
			if err != nil {
				return nil, err
			}
			if result.Session == nil {
				return sig{"challenged": true}, nil
			}
			return sig{"remembered": result.Session.Remembered}, nil
		},
	},
	{
		name:   "login with the wrong password",
		covers: []string{"CreateUser", "Login"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.CreateUser(tg.ctx, core.CreateUserInput{
				Email: "wrong@example.test", Handle: "wrong", Password: "correct horse battery",
			})
			mustf(t, tg, err, "creating the user")
			_, err = tg.svc.Login(tg.ctx, core.LoginInput{
				Email: "wrong@example.test", Password: "not the password", Surface: core.SurfaceCLI,
			})
			return nil, err
		},
	},
	{
		name:   "login with an enrolled ssh key",
		covers: []string{"CreateUser", "EnrolSSHKey", "SSHLoginChallenge", "SSHLogin"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			user, err := tg.svc.CreateUser(tg.ctx, core.CreateUserInput{
				Email: "keyed@example.test", Handle: "keyed", Password: "correct horse battery",
			})
			mustf(t, tg, err, "creating the user")
			signer := matrixSigner(t)
			_, err = tg.svc.EnrolSSHKey(tg.ctx, core.EnrolSSHKeyInput{
				ActorID: user.ID, PublicKey: string(ssh.MarshalAuthorizedKey(signer.PublicKey())),
			})
			mustf(t, tg, err, "enrolling the key")
			result, err := tg.svc.SSHLogin(tg.ctx, matrixSSHAnswer(t, tg, signer))
			if err != nil {
				return nil, err
			}
			return sig{
				"actor_matches": result.Session != nil && result.Session.ActorID == user.ID,
				"has_token":     result.Session != nil && result.Session.Token != "",
			}, nil
		},
	},
	{
		name:   "login with an ssh key nobody enrolled",
		covers: []string{"SSHLoginChallenge", "SSHLogin"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.SSHLogin(tg.ctx, matrixSSHAnswer(t, tg, matrixSigner(t)))
			return nil, err
		},
	},
	{
		name:   "login for an address nobody holds",
		covers: []string{"Login"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.Login(tg.ctx, core.LoginInput{
				Email: "absent@example.test", Password: "correct horse battery", Surface: core.SurfaceCLI,
			})
			return nil, err
		},
	},
	{
		name:   "enrolling a second factor",
		covers: []string{"BeginTOTPEnrolment", "TOTPStatus"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			enrolment, err := tg.svc.BeginTOTPEnrolment(tg.ctx)
			if err != nil {
				return nil, err
			}
			status, err := tg.svc.TOTPStatus(tg.ctx)
			if err != nil {
				return nil, err
			}
			return sig{
				"has_secret":   enrolment.Secret != "",
				"has_uri":      strings.HasPrefix(enrolment.URI, "otpauth://totp/"),
				"account":      enrolment.Account,
				"enrolled":     status.Enrolled,
				"pending":      status.Pending,
				"codes_left":   status.RecoveryCodesLeft,
				"required_web": status.RequiredWeb,
			}, nil
		},
	},
	{
		name:   "confirming an enrolment and replacing its codes",
		covers: []string{"ConfirmTOTPEnrolment", "RegenerateRecoveryCodes"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			enrolment, err := tg.svc.BeginTOTPEnrolment(tg.ctx)
			if err != nil {
				return nil, err
			}
			code, err := auth.TOTPCode(enrolment.Secret, auth.TOTPStep(h.clk.Now()))
			if err != nil {
				return nil, err
			}
			first, err := tg.svc.ConfirmTOTPEnrolment(tg.ctx, code)
			if err != nil {
				return nil, err
			}
			second, err := tg.svc.RegenerateRecoveryCodes(tg.ctx)
			if err != nil {
				return nil, err
			}
			status, err := tg.svc.TOTPStatus(tg.ctx)
			if err != nil {
				return nil, err
			}
			return sig{
				"issued":       len(first.Codes),
				"replaced":     len(second.Codes),
				"codes_differ": first.Codes[0] != second.Codes[0],
				"enrolled":     status.Enrolled,
				"codes_left":   status.RecoveryCodesLeft,
			}, nil
		},
	},
	{
		name:   "proving a second factor with no sign-in behind it",
		covers: []string{"VerifySecondFactor"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			enrolment, err := tg.svc.BeginTOTPEnrolment(tg.ctx)
			if err != nil {
				return nil, err
			}
			// The enrolment is confirmed with the previous step's code, which
			// the window accepts and which leaves the current step above the
			// replay mark. Confirming with the current one would make the
			// verification below a replay of it.
			previous, err := auth.TOTPCode(enrolment.Secret, auth.TOTPStep(h.clk.Now())-1)
			if err != nil {
				return nil, err
			}
			codes, err := tg.svc.ConfirmTOTPEnrolment(tg.ctx, previous)
			if err != nil {
				return nil, err
			}
			current, err := auth.TOTPCode(enrolment.Secret, auth.TOTPStep(h.clk.Now()))
			if err != nil {
				return nil, err
			}
			if err := tg.svc.VerifySecondFactor(tg.ctx, current); err != nil {
				return nil, err
			}
			return sig{
				"replay_refused":    tg.svc.VerifySecondFactor(tg.ctx, current) != nil,
				"wrong_refused":     tg.svc.VerifySecondFactor(tg.ctx, "000000") != nil,
				"recovery_accepted": tg.svc.VerifySecondFactor(tg.ctx, codes.Codes[0]) == nil,
				"recovery_spent":    tg.svc.VerifySecondFactor(tg.ctx, codes.Codes[0]) != nil,
			}, nil
		},
	},
	{
		name:   "removing one's own second factor",
		covers: []string{"RemoveTOTP"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			if _, err := tg.svc.BeginTOTPEnrolment(tg.ctx); err != nil {
				return nil, err
			}
			if err := tg.svc.RemoveTOTP(tg.ctx, ""); err != nil {
				return nil, err
			}
			status, err := tg.svc.TOTPStatus(tg.ctx)
			if err != nil {
				return nil, err
			}
			again := tg.svc.RemoveTOTP(tg.ctx, "")
			return sig{
				"enrolled":               status.Enrolled,
				"pending":                status.Pending,
				"second_removal_refused": core.IsKind(again, core.KindNotFound),
			}, nil
		},
	},
	{
		name:   "clearing a second factor administratively",
		covers: []string{"ClearUserTOTP"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			if _, err := tg.svc.BeginTOTPEnrolment(tg.ctx); err != nil {
				return nil, err
			}
			if err := tg.svc.ClearUserTOTP(tg.ctx, h.adminActor.ID); err != nil {
				return nil, err
			}
			status, err := tg.svc.TOTPStatus(tg.ctx)
			if err != nil {
				return nil, err
			}
			unknown := tg.svc.ClearUserTOTP(tg.ctx, "nobody")
			return sig{
				"enrolled":        status.Enrolled,
				"pending":         status.Pending,
				"unknown_refused": core.IsKind(unknown, core.KindNotFound),
			}, nil
		},
	},
	{
		name:   "logging out without a session",
		covers: []string{"Logout"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			return nil, tg.svc.Logout(tg.ctx)
		},
	},
	{
		name:   "tokens round-trip",
		covers: []string{"CreateToken", "ListTokens"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			issued, err := tg.svc.CreateToken(tg.ctx, core.CreateTokenInput{
				Name: "worker", ActorID: h.adminActor.ID, Scopes: []core.Scope{core.ScopeTaskRead},
			})
			if err != nil {
				return nil, err
			}
			tokens, err := tg.svc.ListTokens(tg.ctx, h.adminActor.ID)
			mustf(t, tg, err, "listing tokens")
			names := make([]string, 0, len(tokens))
			for _, tok := range tokens {
				names = append(names, tok.Name)
			}
			sort.Strings(names)
			return sig{"has_secret": issued.Token != "", "scopes": issued.Scopes, "names": names}, nil
		},
	},
	{
		name:   "an agent is created, given a token and handed over",
		covers: []string{"CreateAgent", "SetAgentOwner", "CreateToken"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			agent, err := tg.svc.CreateAgent(tg.ctx, core.CreateAgentInput{Handle: "matrix-bot", DisplayName: "Matrix bot"})
			if err != nil {
				return nil, err
			}
			_, taken := tg.svc.CreateAgent(tg.ctx, core.CreateAgentInput{Handle: "matrix-bot"})
			_, badHandle := tg.svc.CreateAgent(tg.ctx, core.CreateAgentInput{Handle: "Matrix Bot"})
			issued, err := tg.svc.CreateToken(tg.ctx, core.CreateTokenInput{
				Name: "matrix-bot-run", ActorID: agent.Handle, Scopes: []core.Scope{core.ScopeTaskRead},
			})
			mustf(t, tg, err, "minting the agent's token")
			given, err := tg.svc.SetAgentOwner(tg.ctx, agent.Handle, core.SetAgentOwnerInput{Owner: h.adminActor.ID})
			mustf(t, tg, err, "handing the agent to the admin")
			released, err := tg.svc.SetAgentOwner(tg.ctx, agent.ID, core.SetAgentOwnerInput{})
			mustf(t, tg, err, "leaving the agent to the admins")
			_, notAgent := tg.svc.SetAgentOwner(tg.ctx, h.adminActor.ID, core.SetAgentOwnerInput{})
			_, unknown := tg.svc.SetAgentOwner(tg.ctx, "no-such-agent", core.SetAgentOwnerInput{})
			return sig{
				"kind": agent.Kind, "handle": agent.Handle, "display_name": agent.DisplayName,
				"token_actor_is_agent": issued.ActorID == agent.ID,
				"given_to_admin":       given.OwnerID == h.adminActor.ID, "released": released.OwnerID == "",
				"taken": core.KindOf(taken), "bad_handle": core.KindOf(badHandle),
				"not_agent": core.KindOf(notAgent), "unknown": core.KindOf(unknown),
			}, nil
		},
	},
	{
		name:   "an agent is renamed and keeps its identifier",
		covers: []string{"RenameActor"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			agent, err := tg.svc.CreateAgent(tg.ctx, core.CreateAgentInput{Handle: "rename-bot"})
			mustf(t, tg, err, "creating the agent")
			renamed, err := tg.svc.RenameActor(tg.ctx, agent.Handle, core.RenameActorInput{Handle: "Renamed-Bot"})
			if err != nil {
				return nil, err
			}
			_, taken := tg.svc.RenameActor(tg.ctx, renamed.ID, core.RenameActorInput{Handle: h.adminActor.Handle})
			_, reserved := tg.svc.RenameActor(tg.ctx, renamed.ID, core.RenameActorInput{Handle: "ext-bot"})
			_, badHandle := tg.svc.RenameActor(tg.ctx, renamed.ID, core.RenameActorInput{Handle: "rename bot"})
			_, unknown := tg.svc.RenameActor(tg.ctx, "no-such-actor", core.RenameActorInput{Handle: "whoever"})
			return sig{
				"same_id": renamed.ID == agent.ID, "handle": renamed.Handle,
				"taken": core.KindOf(taken), "reserved": core.KindOf(reserved),
				"bad_handle": core.KindOf(badHandle), "unknown": core.KindOf(unknown),
			}, nil
		},
	},
	{
		name:   "revoking a token stops it authenticating",
		covers: []string{"CreateToken", "RevokeToken", "ListTokens"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			issued, err := tg.svc.CreateToken(tg.ctx, core.CreateTokenInput{
				Name: "doomed", ActorID: h.adminActor.ID, Scopes: []core.Scope{core.ScopeTaskRead},
			})
			mustf(t, tg, err, "minting the token")
			if err := tg.svc.RevokeToken(tg.ctx, issued.ID); err != nil {
				return nil, err
			}
			tokens, err := tg.svc.ListTokens(tg.ctx, h.adminActor.ID)
			mustf(t, tg, err, "listing tokens")
			revoked := 0
			for _, tok := range tokens {
				if tok.RevokedAt != nil {
					revoked++
				}
			}
			return sig{"revoked": revoked}, nil
		},
	},
	{
		name:   "rotating a token replaces it under the same name",
		covers: []string{"CreateToken", "RotateToken", "ListTokens"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			issued, err := tg.svc.CreateToken(tg.ctx, core.CreateTokenInput{
				Name: "rotor", ActorID: h.adminActor.ID, Scopes: []core.Scope{core.ScopeTaskRead, core.ScopeTaskClaim},
			})
			mustf(t, tg, err, "minting the token")
			rotated, err := tg.svc.RotateToken(tg.ctx, "rotor", core.RotateTokenInput{})
			if err != nil {
				return nil, err
			}
			_, again := tg.svc.RotateToken(tg.ctx, issued.ID, core.RotateTokenInput{})
			_, unknown := tg.svc.RotateToken(tg.ctx, "nosuchtoken0000000", core.RotateTokenInput{})
			_, tooLong := tg.svc.RotateToken(tg.ctx, "rotor", core.RotateTokenInput{Grace: core.Duration(25 * time.Hour)})
			_, wrongActor := tg.svc.RotateToken(tg.ctx, "rotor", core.RotateTokenInput{ActorID: "nosuchactor"})
			tokens, err := tg.svc.ListTokens(tg.ctx, h.adminActor.ID)
			mustf(t, tg, err, "listing tokens")
			var live, revoked int
			for _, tok := range tokens {
				if tok.Name != "rotor" {
					continue
				}
				if tok.RevokedAt != nil {
					revoked++
				} else {
					live++
				}
			}
			return sig{
				"new_secret":  rotated.Token != "" && rotated.Token != issued.Token && rotated.ID != issued.ID,
				"name":        rotated.Name,
				"scopes":      rotated.Scopes,
				"expires":     rotated.ExpiresAt != nil,
				"live":        live,
				"revoked":     revoked,
				"again":       core.KindOf(again),
				"unknown":     core.KindOf(unknown),
				"too_long":    core.KindOf(tooLong),
				"wrong_actor": core.KindOf(wrongActor),
			}, nil
		},
	},
	{
		name:   "a token with no scopes is rejected",
		covers: []string{"CreateToken"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.CreateToken(tg.ctx, core.CreateTokenInput{Name: "scopeless", ActorID: h.adminActor.ID})
			return nil, err
		},
	},
	{
		name:   "revoking an unknown token",
		covers: []string{"RevokeToken"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			return nil, tg.svc.RevokeToken(tg.ctx, "nosuchtoken0000000")
		},
	},
	{
		name:   "enrol and list an ssh key",
		covers: []string{"EnrolSSHKey", "ListSSHKeys"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			key, err := tg.svc.EnrolSSHKey(tg.ctx, core.EnrolSSHKeyInput{
				ActorID: h.adminActor.ID, PublicKey: matrixPublicKey, Label: "laptop",
			})
			if err != nil {
				return nil, err
			}
			keys, err := tg.svc.ListSSHKeys(tg.ctx, h.adminActor.ID)
			mustf(t, tg, err, "listing ssh keys")
			return sig{
				"fingerprint": key.Fingerprint,
				"label":       key.Label,
				"stored":      keys[0].PublicKey,
				"active":      keys[0].Active(),
				"count":       len(keys),
			}, nil
		},
	},
	{
		name:   "revoke an ssh key",
		covers: []string{"EnrolSSHKey", "RevokeSSHKey", "ListSSHKeys"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			key, err := tg.svc.EnrolSSHKey(tg.ctx, core.EnrolSSHKeyInput{
				ActorID: h.adminActor.ID, PublicKey: matrixPublicKey,
			})
			mustf(t, tg, err, "enrolling the key")
			if err := tg.svc.RevokeSSHKey(tg.ctx, key.ID); err != nil {
				return nil, err
			}
			keys, err := tg.svc.ListSSHKeys(tg.ctx, h.adminActor.ID)
			mustf(t, tg, err, "listing ssh keys")
			// A revoked key stays listed: an operator asking why a key stopped
			// working needs to see it, not find it missing.
			return sig{"count": len(keys), "active": keys[0].Active()}, nil
		},
	},
	{
		name:   "enrolling the same key twice is a conflict",
		covers: []string{"EnrolSSHKey"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.EnrolSSHKey(tg.ctx, core.EnrolSSHKeyInput{
				ActorID: h.adminActor.ID, PublicKey: matrixPublicKey,
			})
			mustf(t, tg, err, "the first enrolment")
			_, err = tg.svc.EnrolSSHKey(tg.ctx, core.EnrolSSHKeyInput{
				ActorID: h.adminActor.ID, PublicKey: matrixPublicKey, Label: "same key again",
			})
			return nil, err
		},
	},
	{
		name:   "enrolling something that is not a public key",
		covers: []string{"EnrolSSHKey"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.EnrolSSHKey(tg.ctx, core.EnrolSSHKeyInput{
				ActorID: h.adminActor.ID, PublicKey: "-----BEGIN OPENSSH PRIVATE KEY-----",
			})
			return nil, err
		},
	},
	{
		name:   "revoking an unknown ssh key",
		covers: []string{"RevokeSSHKey"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			return nil, tg.svc.RevokeSSHKey(tg.ctx, "nosuchsshkey000000")
		},
	},
	{
		name:   "listing the live connections this server holds",
		covers: []string{"ListConnections"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			list, err := tg.svc.ListConnections(tg.ctx)
			if err != nil {
				return nil, err
			}
			// ServerID names the process that answered and is necessarily
			// different between two harnesses, so only the shape is compared.
			return sig{
				"named_server": list.ServerID != "",
				"connections":  len(list.Connections),
				"events":       list.Counts.Events,
				"ssh":          list.Counts.SSH,
				"tenant":       list.Counts.Tenant,
			}, nil
		},
	},
	{
		name:   "report what the installation holds and what is running",
		covers: []string{"Status"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			report, err := tg.svc.Status(tg.ctx)
			if err != nil {
				return nil, err
			}
			// The schema version, the engine and the server list are
			// properties of the store both transports share, so they compare
			// directly. The version string and the observed instant are not:
			// one is a build variable and the other is read at the moment of
			// the call.
			return sig{
				"schema":    report.Installation.SchemaVersion,
				"engine":    report.Installation.Engine,
				"servers":   len(report.Servers),
				"attached":  report.AttachedCount(),
				"tenants":   report.Work.Tenants,
				"projects":  report.Work.Projects,
				"tasks":     report.Work.Tasks,
				"claimed":   report.Work.Claimed,
				"unswept":   report.Work.LeasesExpiredUnswept,
				"wh_queued": report.Work.WebhooksPending,
				"wh_failed": report.Work.WebhooksFailed,
			}, nil
		},
	},
	{
		name:   "a viewer is forbidden from reading the installation",
		covers: []string{"Status"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			svc, ctx := h.scoped(tg, core.ScopeTaskRead)
			_, err := svc.Status(ctx)
			return nil, err
		},
	},
	{
		name:   "ending an unknown connection",
		covers: []string{"EndConnection"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			return nil, tg.svc.EndConnection(tg.ctx, "nosuchconnection00")
		},
	},
	{
		name:   "ending a connection with no identifier",
		covers: []string{"EndConnection"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			return nil, tg.svc.EndConnection(tg.ctx, "  ")
		},
	},
	{
		name:   "webhooks round-trip",
		covers: []string{"PutWebhook", "ListWebhooks", "DeleteWebhook"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			endpoint, err := tg.svc.PutWebhook(tg.ctx, core.WebhookInput{
				URL: closedEndpoint, Secret: "shhh", EventTypes: []string{"task.*"}, Active: true,
			})
			if err != nil {
				return nil, err
			}
			listed, err := tg.svc.ListWebhooks(tg.ctx)
			mustf(t, tg, err, "listing webhooks")
			if err := tg.svc.DeleteWebhook(tg.ctx, endpoint.ID); err != nil {
				return nil, err
			}
			after, err := tg.svc.ListWebhooks(tg.ctx)
			mustf(t, tg, err, "listing webhooks after the delete")
			// The secret is never returned on either transport.
			return sig{
				"url":         endpoint.URL == closedEndpoint,
				"event_types": listed[0].EventTypes,
				"active":      listed[0].Active,
				"secret":      listed[0].Secret,
				"before":      len(listed),
				"after":       len(after),
			}, nil
		},
	},
	{
		name:   "a generated webhook secret is returned once",
		covers: []string{"PutWebhook", "ListWebhooks"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			issued, err := tg.svc.PutWebhook(tg.ctx, core.WebhookInput{
				URL: closedEndpoint, EventTypes: []string{"task.*"}, Active: true,
			})
			if err != nil {
				return nil, err
			}
			listed, err := tg.svc.ListWebhooks(tg.ctx)
			mustf(t, tg, err, "listing webhooks")
			return sig{
				"returned": len(issued.SigningSecret) > 0,
				"stored":   issued.Secret,
				"listed":   listed[0].Secret,
			}, nil
		},
	},
	{
		name:   "pinging a webhook queues one delivery to it",
		covers: []string{"PutWebhook", "PingWebhook", "ListDeliveries"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			endpoint, err := tg.svc.PutWebhook(tg.ctx, core.WebhookInput{
				URL: closedEndpoint, EventTypes: []string{"task.*"}, Active: true,
			})
			mustf(t, tg, err, "registering the endpoint")
			d, err := tg.svc.PingWebhook(tg.ctx, endpoint.ID)
			if err != nil {
				return nil, err
			}
			listed, _, err := tg.svc.ListDeliveries(tg.ctx, core.DeliveryFilter{EndpointID: endpoint.ID})
			mustf(t, tg, err, "listing the endpoint's deliveries")
			return sig{
				"to_endpoint": d.EndpointID == endpoint.ID,
				"status":      string(d.Status),
				"attempts":    d.Attempts,
				"listed":      len(listed),
			}, nil
		},
	},
	{
		name:   "pinging an unknown webhook",
		covers: []string{"PingWebhook"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.PingWebhook(tg.ctx, "nosuchendpoint00")
			return nil, err
		},
	},
	{
		name:   "a webhook without a url is rejected",
		covers: []string{"PutWebhook"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.PutWebhook(tg.ctx, core.WebhookInput{Active: true})
			return nil, err
		},
	},
	{
		name:   "listing webhook deliveries",
		covers: []string{"CreateProject", "CreateTask", "PutWebhook", "ListDeliveries"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			endpoint, err := tg.svc.PutWebhook(tg.ctx, core.WebhookInput{
				URL: closedEndpoint, EventTypes: []string{"*"}, Active: true,
			})
			mustf(t, tg, err, "registering the endpoint")
			p := h.newProject(t, tg)
			_, err = tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "t"})
			mustf(t, tg, err, "creating a task to deliver")
			deliveries, _, err := tg.svc.ListDeliveries(tg.ctx, core.DeliveryFilter{EndpointID: endpoint.ID})
			if err != nil {
				return nil, err
			}
			statuses := make([]string, 0, len(deliveries))
			for _, d := range deliveries {
				statuses = append(statuses, string(d.Status))
			}
			sort.Strings(statuses)
			return sig{"count": len(deliveries), "statuses": statuses}, nil
		},
	},
	{
		name:   "redelivering an unknown delivery",
		covers: []string{"RedeliverWebhook"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			return nil, tg.svc.RedeliverWebhook(tg.ctx, "nosuchdelivery0000")
		},
	},
	{
		name:   "an export carries the same record kinds",
		covers: []string{"CreateProject", "CreateTask", "AddComment", "ExportTo"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "exported"})
			mustf(t, tg, err, "creating the task")
			_, err = tg.svc.AddComment(tg.ctx, core.TaskRef{ID: task.ID}, "worth keeping")
			mustf(t, tg, err, "commenting on the task")

			var buf bytes.Buffer
			if err := tg.svc.ExportTo(tg.ctx, core.ExportInput{
				ProjectRefs: []string{p.Key}, IncludeComments: true,
			}, &buf); err != nil {
				return nil, err
			}
			return sig{"kinds": snapshotKinds(t, tg, buf.Bytes())}, nil
		},
	},
	{
		name:   "a project's tasks export as the same rows",
		covers: []string{"CreateProject", "CreateTask", "ExportTasks"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			for _, title := range []string{"first exported", "second exported"} {
				_, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: title})
				mustf(t, tg, err, "creating a task")
			}
			var buf bytes.Buffer
			if err := tg.svc.ExportTasks(tg.ctx, core.TaskExportInput{
				ProjectRef: p.Key, Format: core.TaskFormatNDJSON, Columns: []string{"title", "status", "priority"},
			}, &buf); err != nil {
				return nil, err
			}
			return sig{"rows": strings.TrimSpace(buf.String())}, nil
		},
	},
	{
		name:   "a file of tasks imports into a project, all or nothing",
		covers: []string{"CreateProject", "ImportTasks", "ListTasks"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			file := "Summary,Status,Priority,Labels\nfirst imported,In Progress,High,ops\nsecond imported,Done,Low,\n"
			dry, err := tg.svc.ImportTasks(tg.ctx, strings.NewReader(file),
				core.TaskImportInput{ProjectRef: p.Key, Filename: "tasks.csv", DryRun: true})
			if err != nil {
				return nil, err
			}
			res, err := tg.svc.ImportTasks(tg.ctx, strings.NewReader(file),
				core.TaskImportInput{ProjectRef: p.Key, Filename: "tasks.csv"})
			if err != nil {
				return nil, err
			}
			page, err := tg.svc.ListTasks(tg.ctx, core.TaskFilter{ProjectKeys: []string{p.Key},
				Page: core.Page{Sort: core.SortSeq, Direction: core.Ascending}})
			mustf(t, tg, err, "listing the imported tasks")
			var rows []string
			for _, task := range page.Tasks {
				rows = append(rows, fmt.Sprintf("%s/%s/%d/%v", task.Title, task.Status, task.Priority, task.Tags))
			}
			return sig{
				"dry":     fmt.Sprintf("%v %v %d", dry.DryRun, dry.Committed, dry.Created),
				"done":    fmt.Sprintf("%v %d %d %d", res.Committed, res.Created, res.Updated, res.Failed),
				"tasks":   strings.Join(rows, "; "),
				"mapping": fmt.Sprint(len(res.Columns), res.Confident),
			}, nil
		},
	},
	{
		name:   "a snapshot imports back into the same tenant",
		covers: []string{"CreateProject", "CreateTask", "ExportTo", "ImportFrom", "ListTasks"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			_, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{ProjectRef: p.Key, Title: "exported"})
			mustf(t, tg, err, "creating the task")

			var buf bytes.Buffer
			mustf(t, tg, tg.svc.ExportTo(tg.ctx, core.ExportInput{ProjectRefs: []string{p.Key}}, &buf), "exporting")

			res, err := tg.svc.ImportFrom(tg.ctx, bytes.NewReader(buf.Bytes()), core.ImportInput{Mode: core.ImportMerge})
			if err != nil {
				return nil, err
			}
			page, err := tg.svc.ListTasks(tg.ctx, core.TaskFilter{ProjectKeys: []string{p.Key}})
			mustf(t, tg, err, "listing the imported tasks")
			return sig{
				"created": res.Created,
				"updated": res.Updated,
				"tasks":   len(page.Tasks),
			}, nil
		},
	},
	{
		name:   "an import with no mode is rejected",
		covers: []string{"ImportFrom"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.ImportFrom(tg.ctx, bytes.NewReader(nil), core.ImportInput{})
			return nil, err
		},
	},
	{
		name:   "a bundle exports and previews an import",
		covers: []string{"PutWorkflow", "ExportBundle", "ImportBundle"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			key := "w" + randSuffix()
			_, err := tg.svc.PutWorkflow(tg.ctx, matrixWorkflow(key))
			mustf(t, tg, err, "defining the workflow")

			var buf bytes.Buffer
			if err := tg.svc.ExportBundle(tg.ctx, core.BundleExportInput{
				Name: "matrix", Kinds: []core.ComponentKind{core.ComponentWorkflow}, WorkflowKeys: []string{key},
			}, &buf); err != nil {
				return nil, err
			}
			res, err := tg.svc.ImportBundle(tg.ctx, bytes.NewReader(buf.Bytes()), core.BundleImportInput{
				OnCollision: core.CollisionSkip, Preview: true,
			})
			if err != nil {
				return nil, err
			}
			actions := make([]string, 0, len(res.Outcomes))
			for _, o := range res.Outcomes {
				actions = append(actions, string(o.Action))
			}
			sort.Strings(actions)
			return sig{
				"bundle":  res.BundleName,
				"version": res.BundleVersion,
				"preview": res.Preview,
				"actions": actions,
			}, nil
		},
	},
	{
		name:   "a bundle import with no collision policy is rejected",
		covers: []string{"ImportBundle"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.ImportBundle(tg.ctx, bytes.NewReader(nil), core.BundleImportInput{})
			return nil, err
		},
	},
	{
		name:   "sync sources round-trip",
		covers: []string{"PutSyncSource", "ListSyncSources", "DeleteSyncSource"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			source, err := tg.svc.PutSyncSource(tg.ctx, core.SyncSourceInput{
				System: core.SystemGeneric, Name: "nightly",
			})
			if err != nil {
				return nil, err
			}
			listed, err := tg.svc.ListSyncSources(tg.ctx)
			mustf(t, tg, err, "listing sync sources")
			if err := tg.svc.DeleteSyncSource(tg.ctx, source.ID); err != nil {
				return nil, err
			}
			after, err := tg.svc.ListSyncSources(tg.ctx)
			mustf(t, tg, err, "listing sync sources after the delete")
			return sig{
				"system": source.System,
				"name":   listed[0].Name,
				"before": len(listed),
				"after":  len(after),
			}, nil
		},
	},
	{
		name:   "an unrecognised external system is rejected",
		covers: []string{"PutSyncSource"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.PutSyncSource(tg.ctx, core.SyncSourceInput{System: "trello", Name: "nope"})
			return nil, err
		},
	},
	{
		name:   "running an unknown sync source",
		covers: []string{"RunSync"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.RunSync(tg.ctx, core.RunSyncInput{SourceID: "nosuchsource000000"})
			return nil, err
		},
	},
	{
		name:   "the caller's own tenant round-trips",
		covers: []string{"GetTenant", "UpdateTenant", "ListTenants"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			own, err := tg.svc.GetTenant(tg.ctx, h.tenantID)
			if err != nil {
				return nil, err
			}
			name := "Renamed Tenant"
			updated, err := tg.svc.UpdateTenant(tg.ctx, own.Key, core.UpdateTenantInput{Name: &name})
			if err != nil {
				return nil, err
			}
			tenants, _, err := tg.svc.ListTenants(tg.ctx, core.Page{Limit: 50})
			mustf(t, tg, err, "listing tenants")
			return sig{
				"own":     own.ID == h.tenantID,
				"key":     own.Key,
				"updated": updated.Name,
				"listed":  len(tenants),
			}, nil
		},
	},
	{
		// core.Service lets an empty reference mean the caller's own tenant.
		// service.Local has always honoured it; client.Client used to
		// interpolate it into /api/v1/tenants/{ref}, where an empty segment
		// addresses no route, so the convention worked on one transport only.
		// Three web handlers rely on it, and they worked purely because the
		// web UI is handed a *service.Local today.
		name:   "an empty reference means the caller's own tenant on both transports",
		covers: []string{"GetTenant"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			own, err := tg.svc.GetTenant(tg.ctx, "")
			if err != nil {
				return nil, err
			}
			named, err := tg.svc.GetTenant(tg.ctx, h.tenantID)
			if err != nil {
				return nil, err
			}
			if own.ID != named.ID {
				t.Fatalf("empty reference gave tenant %q, naming it gave %q", own.ID, named.ID)
			}
			// Identifiers are minted per target, so the comparable fact is
			// that both spellings reached the same tenant, which the check
			// above establishes on each transport independently.
			return sig{"key": own.Key, "same": own.ID == named.ID}, nil
		},
	},
	{
		name:   "a global admin creates a tenant with its first admins and reads it back",
		covers: []string{"CreateTenant", "GetTenant", "ListTenantUsers"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			key := "t" + randSuffix()
			created, err := tg.svc.CreateTenant(tg.ctx, core.CreateTenantInput{Key: key, Name: "Matrix Tenant",
				Admins: []core.TenantAdminInput{{Email: key + "@first.test"}}})
			if err != nil {
				return nil, err
			}
			got, err := tg.svc.GetTenant(tg.ctx, key)
			if err != nil {
				return nil, err
			}
			users, _, err := tg.svc.ListTenantUsers(tg.ctx, key, core.UserFilter{})
			if err != nil {
				return nil, err
			}
			roles := []string{}
			for _, u := range users {
				roles = append(roles, string(u.Role))
			}
			return sig{
				"name":        created.Name,
				"key":         created.Key == key && got.ID == created.ID,
				"admins":      len(created.Admins),
				"credentials": len(created.InitialCredentials),
				"roles":       roles,
			}, nil
		},
	},
	{
		name:   "a global admin manages the users of another tenant",
		covers: []string{"CreateTenantUser", "UpdateTenantUser", "DeleteTenantUser", "ListTenantUsers"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			key := "u" + randSuffix()
			if _, err := tg.svc.CreateTenant(tg.ctx, core.CreateTenantInput{Key: key, Name: "Other"}); err != nil {
				return nil, err
			}
			u, err := tg.svc.CreateTenantUser(tg.ctx, key, core.CreateUserInput{
				Email: key + "@other.test", Password: "correct-horse-battery", Role: core.RoleViewer})
			if err != nil {
				return nil, err
			}
			role := core.RoleMember
			if _, err := tg.svc.UpdateTenantUser(tg.ctx, key, u.ID, core.UpdateUserInput{Role: &role}); err != nil {
				return nil, err
			}
			before, _, err := tg.svc.ListTenantUsers(tg.ctx, key, core.UserFilter{})
			if err != nil {
				return nil, err
			}
			if err := tg.svc.DeleteTenantUser(tg.ctx, key, u.ID); err != nil {
				return nil, err
			}
			after, _, err := tg.svc.ListTenantUsers(tg.ctx, key, core.UserFilter{})
			if err != nil {
				return nil, err
			}
			return sig{"role": string(before[0].Role), "before": len(before), "after": len(after)}, nil
		},
	},
	{
		name:   "a global admin adds an existing account to another tenant",
		covers: []string{"AddTenantMember"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			key := "m" + randSuffix()
			email := key + "@home.test"
			if _, err := tg.svc.CreateUser(tg.ctx, core.CreateUserInput{Email: email, Role: core.RoleViewer}); err != nil {
				return nil, err
			}
			if _, err := tg.svc.CreateTenant(tg.ctx, core.CreateTenantInput{Key: key, Name: "Other"}); err != nil {
				return nil, err
			}
			added, err := tg.svc.AddTenantMember(tg.ctx, key, core.AddTenantMemberInput{
				Email: email, Role: core.RoleAdmin, Handle: "guest"})
			if err != nil {
				return nil, err
			}
			listed, _, err := tg.svc.ListTenantUsers(tg.ctx, key, core.UserFilter{})
			if err != nil {
				return nil, err
			}
			_, again := tg.svc.AddTenantMember(tg.ctx, key, core.AddTenantMemberInput{Email: email})
			return sig{"email": added.Email == email, "listed": len(listed), "role": string(listed[0].Role),
				"again": string(core.KindOf(again))}, nil
		},
	},
	{
		name:   "reading account logs",
		covers: []string{"GetAccountLog", "GetAccountLogFor"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			email := "l" + randSuffix() + "@log.test"
			u, err := tg.svc.CreateUser(tg.ctx, core.CreateUserInput{Email: email, Role: core.RoleViewer})
			if err != nil {
				return nil, err
			}
			role := core.RoleMember
			if _, err := tg.svc.UpdateUser(tg.ctx, u.ID, core.UpdateUserInput{Role: &role}); err != nil {
				return nil, err
			}
			theirs, _, err := tg.svc.GetAccountLogFor(tg.ctx, email, core.Page{})
			if err != nil {
				return nil, err
			}
			own, _, err := tg.svc.GetAccountLog(tg.ctx, core.Page{})
			if err != nil {
				return nil, err
			}
			actions := []string{}
			for _, e := range theirs {
				actions = append(actions, string(e.Action))
			}
			return sig{"actions": actions, "by_matrix": theirs[0].ByEmail == "matrix@example.test",
				"own_is_list": own != nil}, nil
		},
	},
	{
		name:   "listing own sessions and revoking one that is not ours",
		covers: []string{"ListSessions", "RevokeSession"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			own, _, err := tg.svc.ListSessions(tg.ctx, core.Page{})
			if err != nil {
				return nil, err
			}
			current := 0
			for _, s := range own {
				if s.Current {
					current++
				}
			}
			unknown := tg.svc.RevokeSession(tg.ctx, "nosuchsession00000")
			return sig{"is_list": own != nil, "current": current,
				"unknown": string(core.KindOf(unknown))}, nil
		},
	},
	{
		name:   "granting and revoking global admin",
		covers: []string{"GrantGlobalAdmin", "ListGlobalAdmins", "RevokeGlobalAdmin"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			email := "g" + randSuffix() + "@grant.test"
			if _, err := tg.svc.CreateUser(tg.ctx, core.CreateUserInput{Email: email, Role: core.RoleViewer}); err != nil {
				return nil, err
			}
			granted, err := tg.svc.GrantGlobalAdmin(tg.ctx, core.GlobalAdminInput{Email: email})
			if err != nil {
				return nil, err
			}
			listed, err := tg.svc.ListGlobalAdmins(tg.ctx)
			if err != nil {
				return nil, err
			}
			if err := tg.svc.RevokeGlobalAdmin(tg.ctx, email); err != nil {
				return nil, err
			}
			after, err := tg.svc.ListGlobalAdmins(tg.ctx)
			if err != nil {
				return nil, err
			}
			return sig{"granted": granted.GlobalAdmin, "listed": len(listed), "after": len(after)}, nil
		},
	},
	{
		name:   "listing every tenant's people by handle",
		covers: []string{"ListAccounts"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			handle := "acct" + randSuffix()
			email := handle + "@accounts.test"
			if _, err := tg.svc.CreateUser(tg.ctx, core.CreateUserInput{Email: email, Handle: handle,
				Role: core.RoleMember}); err != nil {
				return nil, err
			}
			found, next, err := tg.svc.ListAccounts(tg.ctx, core.AccountFilter{Handle: strings.ToUpper(handle)})
			if err != nil {
				return nil, err
			}
			same := len(found) == 1 && found[0].Email == email && found[0].Handle == handle
			_, _, sorted := tg.svc.ListAccounts(tg.ctx, core.AccountFilter{Page: core.Page{Sort: "email"}})
			return sig{"found": len(found), "same": same, "next": next, "sorted_by_email": core.KindOf(sorted)}, nil
		},
	},
	{
		name:   "deleting the caller's own tenant",
		covers: []string{"DeleteTenant", "GetTenant"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			if err := tg.svc.DeleteTenant(tg.ctx, h.tenantID); err != nil {
				return nil, err
			}
			_, err := tg.svc.GetTenant(tg.ctx, h.tenantID)
			return sig{"after_delete": core.KindOf(err)}, nil
		},
	},
	{
		name:   "reading an unknown tenant",
		covers: []string{"GetTenant"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.GetTenant(tg.ctx, "nosuchtenant")
			return nil, err
		},
	},
	{
		name:   "domains round-trip",
		covers: []string{"AddDomain", "ListDomains", "ResolveDomain", "RemoveDomain"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			host := "h" + randSuffix() + ".example.test"
			added, err := tg.svc.AddDomain(tg.ctx, core.AddDomainInput{Hostname: host})
			if err != nil {
				return nil, err
			}
			listed, err := tg.svc.ListDomains(tg.ctx)
			mustf(t, tg, err, "listing domains")
			resolved, err := tg.svc.ResolveDomain(tg.ctx, host)
			if err != nil {
				return nil, err
			}
			if err := tg.svc.RemoveDomain(tg.ctx, host); err != nil {
				return nil, err
			}
			after, err := tg.svc.ListDomains(tg.ctx)
			mustf(t, tg, err, "listing domains after the removal")
			return sig{
				"hostname":     added.Hostname == host,
				"listed":       len(listed),
				"resolves_own": resolved.ID == h.tenantID,
				"after":        len(after),
			}, nil
		},
	},
	{
		name:   "a global admin shares a domain and reads it back from the tenant",
		covers: []string{"UpdateDomain", "ListTenantDomains"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			host := "s" + randSuffix() + ".example.test"
			if _, err := tg.svc.AddDomain(tg.ctx, core.AddDomainInput{Hostname: host}); err != nil {
				return nil, err
			}
			on, off := true, false
			shared, err := tg.svc.UpdateDomain(tg.ctx, host, core.UpdateDomainInput{Shared: &on})
			if err != nil {
				return nil, err
			}
			own, err := tg.svc.GetTenant(tg.ctx, "")
			mustf(t, tg, err, "reading the own tenant")
			listed, err := tg.svc.ListTenantDomains(tg.ctx, own.Key)
			if err != nil {
				return nil, err
			}
			listedShared := false
			for _, d := range listed {
				listedShared = listedShared || (d.Hostname == host && d.Shared)
			}
			unshared, err := tg.svc.UpdateDomain(tg.ctx, host, core.UpdateDomainInput{Shared: &off})
			if err != nil {
				return nil, err
			}
			_, missing := tg.svc.UpdateDomain(tg.ctx, "nosuch"+host, core.UpdateDomainInput{Shared: &on})
			mustf(t, tg, tg.svc.RemoveDomain(tg.ctx, host), "removing the domain")
			return sig{
				"shared":        shared.Shared,
				"listed_shared": listedShared,
				"unshared":      !unshared.Shared,
				"missing":       string(core.KindOf(missing)),
			}, nil
		},
	},
	{
		name:   "resolving a hostname nobody claimed",
		covers: []string{"ResolveDomain"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.ResolveDomain(tg.ctx, "unclaimed.example.test")
			return nil, err
		},
	},
	{
		name:   "members round-trip",
		covers: []string{"CreateUser", "AddMember", "ListMembers", "RemoveMember"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			user, err := tg.svc.CreateUser(tg.ctx, core.CreateUserInput{
				Email: "member@example.test", Handle: "member", Role: core.RoleViewer,
			})
			mustf(t, tg, err, "creating the user")
			before, err := tg.svc.ListMembers(tg.ctx)
			mustf(t, tg, err, "listing members")
			// Creating a user of this tenant already enrols them, so adding
			// them again is the conflict, and that is the interesting outcome.
			_, addErr := tg.svc.AddMember(tg.ctx, user.ID, core.RoleMember)
			if err := tg.svc.RemoveMember(tg.ctx, user.ID); err != nil {
				return nil, err
			}
			after, err := tg.svc.ListMembers(tg.ctx)
			mustf(t, tg, err, "listing members after the removal")
			return sig{"before": len(before), "re_add": core.KindOf(addErr), "after": len(after)}, nil
		},
	},
	{
		name:   "adding an actor nobody created",
		covers: []string{"AddMember"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			_, err := tg.svc.AddMember(tg.ctx, "nosuchactor0000000", core.RoleMember)
			return nil, err
		},
	},
	{
		name:   "a viewer is forbidden from administering tenants",
		covers: []string{"ListConnections"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			svc, ctx := h.scoped(tg, core.ScopeTaskRead)
			_, err := svc.ListConnections(ctx)
			return nil, err
		},
	},
	{
		name:   "read statistics over a window",
		covers: []string{"Stats"},
		run: func(t *testing.T, tg target, h *matrixHarness) (sig, error) {
			p := h.newProject(t, tg)
			task, err := tg.svc.CreateTask(tg.ctx, core.CreateTaskInput{
				ProjectRef: p.Key, Title: "counted",
			})
			if err != nil {
				return nil, err
			}
			for _, to := range []string{"doing", "done"} {
				if _, err := tg.svc.TransitionTask(tg.ctx, core.TaskRef{ID: task.ID},
					core.TransitionInput{To: to}); err != nil {
					return nil, err
				}
			}
			stats, err := tg.svc.Stats(tg.ctx, core.StatsInput{ProjectRef: p.Key})
			if err != nil {
				return nil, err
			}
			return sig{
				"completed": stats.Completed,
				"created":   stats.Created,
				"actors":    len(stats.TopActors),
				"moved":     stats.TopActors[0].Moved,
				"measure":   stats.LeaderboardMeasure,
				"open":      len(stats.Oldest),
			}, nil
		},
	},
}

func TestTransportEquivalence(t *testing.T) {
	for _, sc := range serviceScenarios {
		sc := sc
		t.Run(sc.name, func(t *testing.T) {
			t.Parallel()
			if sc.exempt != "" {
				t.Skipf("exempt: %s", sc.exempt)
			}

			localH := newMatrixHarness(t)
			localSig, localErr := sc.run(t, localH.localTarget(), localH)

			remoteH := newMatrixHarness(t)
			remoteSig, remoteErr := sc.run(t, remoteH.remoteTarget(), remoteH)

			localKind, remoteKind := core.KindOf(localErr), core.KindOf(remoteErr)
			if localKind != remoteKind {
				t.Fatalf("error kind diverges between transports:\n"+
					"  direct service.Local: kind=%q err=%v\n"+
					"  client.Client:        kind=%q err=%v",
					localKind, localErr, remoteKind, remoteErr)
			}
			if localErr != nil {
				return
			}
			if !reflect.DeepEqual(localSig, remoteSig) {
				t.Fatalf("result diverges between transports:\n  direct service.Local: %#v\n  client.Client:        %#v",
					localSig, remoteSig)
			}
		})
	}
}

// matrixSigner is a throwaway ed25519 key.
func matrixSigner(t *testing.T) ssh.Signer {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generating a key: %v", err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatalf("wrapping the key: %v", err)
	}
	return signer
}

// matrixSSHAnswer signs the target's challenge under the namespace it named,
// which differs by transport: a host over HTTP, local in process.
func matrixSSHAnswer(t *testing.T, tg target, signer ssh.Signer) core.SSHLoginInput {
	t.Helper()
	challenge, err := tg.svc.SSHLoginChallenge(tg.ctx)
	mustf(t, tg, err, "asking for a challenge")
	signature, err := auth.SignSSH(signer, challenge.Namespace, []byte(challenge.Nonce))
	mustf(t, tg, err, "signing the challenge")
	return core.SSHLoginInput{
		PublicKey: string(ssh.MarshalAuthorizedKey(signer.PublicKey())),
		Signature: signature,
		Nonce:     challenge.Nonce,
	}
}
