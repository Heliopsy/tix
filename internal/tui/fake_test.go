// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"context"
	"io"
	"slices"
	"sync"

	"github.com/heliopsy/tix/internal/core"
)

// fakeService is a core.Service whose task methods are scripted by the test.
type fakeService struct {
	mu sync.Mutex

	ssoProviders []core.SSOProvider

	projects  []core.Project
	deletions []core.DeleteProjectInput
	plans     []core.DeleteProjectInput
	workflows []core.Workflow
	tasks     []core.Task
	events    chan core.Event

	claimErr      error
	lease         *core.LeaseGrant
	releaseErr    error
	reclaimErr    error
	transitionErr error
	listErr       error
	// listed is every filter ListTasks was asked with.
	listed []core.TaskFilter

	claimed     []core.TaskRef
	released    []core.TaskRef
	reclaimed   []core.TaskRef
	transitions []core.TransitionInput

	created  []core.CreateTaskInput
	updated  []core.UpdateTaskInput
	comments []string
	tagged   []string
	untagged []string
	deps     []core.TaskRef
	starred  []core.TaskRef
	// projectStars names every project StarProject or UnstarProject reached.
	projectStars []string
	snoozes      []core.SnoozeInput
	levels       []core.TaskLevelInput
	unsnooze     []core.TaskRef
	unstars      []core.TaskRef
	checks       []core.CheckItemInput
	copies       []copyCall
	moves        []moveCall

	groupPrefs map[string][]core.GroupPref
	// savedFilters are the reader's saved filters, and savedInputs what
	// CreateSavedFilter was asked to keep.
	savedFilters []core.SavedFilter
	savedInputs  []core.SavedFilterInput
	savedErr     error
	inbox        []core.InboxItem
	inboxErr     error
	inboxReads   int
	tpl          fakeTemplates

	// what the destructive and corrective calls recorded, and what the reads
	// the forms offer from are scripted to answer with.
	deleted        []core.DeleteTaskInput
	deletedRefs    []core.TaskRef
	depsRemoved    []core.TaskRef
	routes         []core.RouteInput
	routeFrom      string
	commentsEdited [][2]string
	commentsGone   []string
	reactions      []string
	thread         []core.Comment
	dependencies   []core.Dependency
	tags           []core.Tag
	deleteErr      error
	tagsErr        error

	createErr error
	updateErr error

	claimedNext  bool
	renewed      int
	projectsMade []core.CreateProjectInput
	templates    []core.WorkflowTemplate

	actors        map[string]*core.Actor
	actorsQueried []string
	// directory is what the assignee picker reads, and directoryErr refuses it.
	directory    []core.Actor
	directoryErr error

	// audit is the durable log the history view reads, with the cursor a page
	// that runs on reports and the refusal a reader without audit:read gets.
	audit       []core.AuditEntry
	auditFilter []core.AuditFilter
	auditCursor string
	auditErr    error
	// facets is what AuditFacets answers, empty when unset.
	facets *core.AuditFacets

	// what the corrective and recording calls took.
	restored    []core.TaskRef
	artifacts   []core.ArtifactInput
	artifactErr error

	whoAmI    *core.Actor
	whoAmIErr error

	// what the project screen reads, and what its actions recorded. The
	// workflow is looked up by whatever reference it was asked for, so a test
	// can prove the screen asked by identifier rather than by key.
	project        *core.Project
	projectErr     error
	fieldDefs      []core.FieldDef
	workflowAsked  []string
	workflowErr    error
	projectsEdited []core.UpdateProjectInput
	projectsGone   []string
	archived       []string
	fieldsPut      []core.FieldDefInput
	fieldsGone     [][2]string
	fieldErr       error

	// what the project screen's access section reads, and what its actions
	// recorded. access is keyed by project key; accessErr refuses the read and
	// grantErr every write.
	access       map[string]*core.ProjectAccess
	accessAsked  []string
	accessErr    error
	grantErr     error
	grantsPut    []core.ProjectGrantInput
	grantsGone   []string
	restrictions []bool

	// what the tenant screen reads, what each of its reads can be refused
	// with, and what its actions recorded. adminErr refuses every write, so a
	// failure path is scripted once rather than per call.
	tenant        *core.Tenant
	tenants       []core.Tenant
	domains       []core.Domain
	members       []core.Membership
	tenantAsked   []string
	tenantErr     error
	tenantsErr    error
	domainErr     error
	memberErr     error
	adminErr      error
	tenantsEdited []core.UpdateTenantInput
	domainsAdded  []core.AddDomainInput
	domainsGone   []string
	membersAdded  [][2]string
	membersGone   []string
}

func newFakeService() *fakeService {
	return &fakeService{events: make(chan core.Event, 8)}
}

func (f *fakeService) ListProjects(context.Context, core.ProjectFilter) ([]core.Project, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.projects, "", nil
}

func (f *fakeService) ListWorkflows(context.Context) ([]core.Workflow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.workflows, nil
}

func (f *fakeService) ListWorkflowTemplates(context.Context) ([]core.WorkflowTemplate, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.templates, nil
}

func (f *fakeService) ApplyWorkflowTemplate(context.Context, string, core.ApplyWorkflowTemplateInput) (*core.Workflow, error) {
	return nil, core.Invalid("the terminal applies templates through project creation")
}

// ListTasks answers the page a filter's limit and page number name, the
// whole listing when it names no limit, and counts every task it holds.
func (f *fakeService) ListTasks(_ context.Context, filter core.TaskFilter) (core.TaskPage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.listed = append(f.listed, filter)
	if f.listErr != nil {
		return core.TaskPage{}, f.listErr
	}
	tasks := f.tasks
	if len(filter.Statuses) > 0 || len(filter.Exclude.Statuses) > 0 {
		tasks = nil
		for _, t := range f.tasks {
			if (len(filter.Statuses) == 0 || slices.Contains(filter.Statuses, t.Status)) &&
				!slices.Contains(filter.Exclude.Statuses, t.Status) {
				tasks = append(tasks, t)
			}
		}
	}
	page := core.TaskPage{Tasks: tasks, Total: len(tasks), Number: max(filter.PageNumber, 1)}
	if size := filter.Page.Limit; size > 0 && len(tasks) > size {
		page.Number = min(max(filter.PageNumber, 1), core.PagesOf(len(tasks), size))
		start := (page.Number - 1) * size
		page.Tasks = tasks[start:min(start+size, len(tasks))]
	} else if page.Number > 1 {
		page.Number = 1
	}
	return page, nil
}

func (f *fakeService) TaskLease(context.Context, core.TaskRef) (*core.LeaseGrant, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lease, nil
}

func (f *fakeService) ClaimTask(_ context.Context, ref core.TaskRef, _ core.ClaimInput) (*core.Claim, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.claimed = append(f.claimed, ref)
	if f.claimErr != nil {
		return nil, f.claimErr
	}
	return &core.Claim{LeaseToken: "token-" + ref.ID}, nil
}

func (f *fakeService) ReleaseLease(_ context.Context, ref core.TaskRef, _ string, _ core.ReleaseInput) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.released = append(f.released, ref)
	return f.releaseErr
}

func (f *fakeService) ForceReclaim(_ context.Context, ref core.TaskRef, _ core.ForceReclaimInput) (*core.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reclaimed = append(f.reclaimed, ref)
	if f.reclaimErr != nil {
		return nil, f.reclaimErr
	}
	return &core.Task{ID: ref.ID}, nil
}

func (f *fakeService) TransitionTask(_ context.Context, _ core.TaskRef, in core.TransitionInput) (*core.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.transitions = append(f.transitions, in)
	if f.transitionErr != nil {
		return nil, f.transitionErr
	}
	return &core.Task{}, nil
}

// TransitionRoute records the route and reports one hop per step, so a test
// can see what the picker submitted. The per-hop audit guarantee is proved
// against the real service, not here.
func (f *fakeService) TransitionRoute(_ context.Context, _ core.TaskRef, in core.RouteInput) (*core.RouteResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.routes = append(f.routes, in)
	if f.transitionErr != nil {
		return nil, f.transitionErr
	}
	for _, step := range in.Route {
		f.transitions = append(f.transitions, core.TransitionInput{To: step, LeaseToken: in.LeaseToken})
	}
	return &core.RouteResult{From: f.routeFrom, Route: in.Route, Applied: in.Route, Task: &core.Task{}}, nil
}

func (f *fakeService) Subscribe(context.Context, core.EventFilter) (<-chan core.Event, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.events, nil
}

func (f *fakeService) PollEvents(context.Context, core.EventPollInput) (*core.EventPage, error) {
	return &core.EventPage{Events: []core.Event{}}, nil
}

func (f *fakeService) WhoAmI(context.Context) (*core.Actor, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.whoAmIErr != nil {
		return nil, f.whoAmIErr
	}
	if f.whoAmI != nil {
		return f.whoAmI, nil
	}
	return &core.Actor{}, nil
}
func (f *fakeService) Close() error { return nil }

func (f *fakeService) CreateTenant(context.Context, core.CreateTenantInput) (*core.CreatedTenant, error) {
	return nil, nil
}
func (f *fakeService) GetTenant(_ context.Context, ref string) (*core.Tenant, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.tenantAsked = append(f.tenantAsked, ref)
	if f.tenantErr != nil {
		return nil, f.tenantErr
	}
	return f.tenant, nil
}
func (f *fakeService) ListTenants(context.Context, core.Page) ([]core.Tenant, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.tenantsErr != nil {
		return nil, "", f.tenantsErr
	}
	return f.tenants, "", nil
}
func (f *fakeService) Stats(context.Context, core.StatsInput) (*core.Stats, error) {
	return &core.Stats{}, nil
}
func (f *fakeService) UpdateTenant(_ context.Context, _ string, in core.UpdateTenantInput) (*core.Tenant, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.tenantsEdited = append(f.tenantsEdited, in)
	return f.tenant, f.adminErr
}
func (f *fakeService) DeleteTenant(context.Context, string) error { return nil }
func (f *fakeService) AddDomain(_ context.Context, in core.AddDomainInput) (*core.Domain, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.domainsAdded = append(f.domainsAdded, in)
	if f.adminErr != nil {
		return nil, f.adminErr
	}
	return &core.Domain{Hostname: in.Hostname, CertMode: in.CertMode}, nil
}
func (f *fakeService) ListDomains(context.Context) ([]core.Domain, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.domainErr != nil {
		return nil, f.domainErr
	}
	return f.domains, nil
}
func (f *fakeService) RemoveDomain(_ context.Context, hostname string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.domainsGone = append(f.domainsGone, hostname)
	return f.adminErr
}
func (f *fakeService) ResolveDomain(context.Context, string) (*core.Tenant, error) { return nil, nil }
func (f *fakeService) AddMember(_ context.Context, actorID string, role core.Role) (*core.Membership, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.membersAdded = append(f.membersAdded, [2]string{actorID, string(role)})
	if f.adminErr != nil {
		return nil, f.adminErr
	}
	return &core.Membership{ActorID: actorID, Role: role}, nil
}
func (f *fakeService) ListMembers(context.Context) ([]core.Membership, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.memberErr != nil {
		return nil, f.memberErr
	}
	return f.members, nil
}
func (f *fakeService) RemoveMember(_ context.Context, actorID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.membersGone = append(f.membersGone, actorID)
	return f.adminErr
}

func (f *fakeService) CreateProject(_ context.Context, in core.CreateProjectInput) (*core.Project, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.projectsMade = append(f.projectsMade, in)
	return &core.Project{Key: in.Key, Name: in.Name}, nil
}

// GetProjectIcon refuses: the terminal never reads an icon image.
func (f *fakeService) GetProjectIcon(context.Context, string) (*core.ProjectIconImage, error) {
	return nil, core.Internal("the terminal interface read an icon image")
}

// GetTenantIcon refuses: the terminal never reads an icon image.
func (f *fakeService) GetTenantIcon(context.Context, string) (*core.TenantIconImage, error) {
	return nil, core.Internal("the terminal interface read an icon image")
}

// ListTenantFeatures, SetTenantFeature and UnsetTenantFeature refuse: the
// terminal leaves feature flags to tix tenant feature.
func (f *fakeService) ListTenantFeatures(context.Context, string) ([]core.TenantFeature, error) {
	return nil, core.Internal("the terminal interface listed feature flags")
}

func (f *fakeService) SetTenantFeature(context.Context, string, core.Feature, core.SetTenantFeatureInput) (*core.TenantFeature, error) {
	return nil, core.Internal("the terminal interface set a feature flag")
}

func (f *fakeService) UnsetTenantFeature(context.Context, string, core.Feature) error {
	return core.Internal("the terminal interface cleared a feature flag")
}

func (f *fakeService) SetActorAvatar(context.Context, string, core.AvatarFile) (*core.Actor, error) {
	return nil, core.Internal("the terminal interface set a picture")
}

func (f *fakeService) RemoveActorAvatar(context.Context, string) error {
	return core.Internal("the terminal interface removed a picture")
}

func (f *fakeService) GetActorAvatar(context.Context, string) (*core.AvatarImage, error) {
	return nil, core.Internal("the terminal interface read a picture")
}

func (f *fakeService) GetProject(_ context.Context, ref string) (*core.Project, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.projectErr != nil {
		return nil, f.projectErr
	}
	if f.project != nil {
		return f.project, nil
	}
	for _, p := range f.projects {
		if p.Key == ref || p.ID == ref {
			found := p
			return &found, nil
		}
	}
	return nil, core.NotFound("project %q", ref)
}
func (f *fakeService) UpdateProject(_ context.Context, _ string, in core.UpdateProjectInput) (*core.Project, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.projectsEdited = append(f.projectsEdited, in)
	return &core.Project{}, nil
}
func (f *fakeService) ArchiveProject(_ context.Context, ref string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.archived = append(f.archived, ref)
	return nil
}
func (f *fakeService) DeleteProject(_ context.Context, ref string, in core.DeleteProjectInput) (*core.ProjectDeletion, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.projectsGone = append(f.projectsGone, ref)
	f.deletions = append(f.deletions, in)
	return &core.ProjectDeletion{Project: ref, MoveTo: in.MoveTasksTo, DeleteTasks: in.DeleteTasks}, nil
}
func (f *fakeService) PlanProjectDeletion(_ context.Context, ref string, in core.DeleteProjectInput) (*core.ProjectDeletion, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.plans = append(f.plans, in)
	plan := &core.ProjectDeletion{Project: ref, Tasks: 3, MoveTo: in.MoveTasksTo, DeleteTasks: in.DeleteTasks}
	if in.MoveTasksTo != "" {
		plan.Statuses = []core.StatusMove{{From: "todo", To: "todo", Tasks: 2}, {From: "review", To: "doing", Tasks: 1}}
	}
	return plan, nil
}
func (f *fakeService) PutFieldDef(_ context.Context, _ string, in core.FieldDefInput) (*core.FieldDef, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fieldsPut = append(f.fieldsPut, in)
	if f.fieldErr != nil {
		return nil, f.fieldErr
	}
	return &core.FieldDef{Key: in.Key}, nil
}
func (f *fakeService) ListFieldDefs(context.Context, string) ([]core.FieldDef, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.fieldDefs, nil
}
func (f *fakeService) DeleteFieldDef(_ context.Context, ref, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fieldsGone = append(f.fieldsGone, [2]string{ref, key})
	return f.fieldErr
}

func (f *fakeService) PutWorkflow(context.Context, core.WorkflowInput) (*core.Workflow, error) {
	return nil, nil
}
func (f *fakeService) GetWorkflow(_ context.Context, ref string) (*core.Workflow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.workflowAsked = append(f.workflowAsked, ref)
	if f.workflowErr != nil {
		return nil, f.workflowErr
	}
	for _, w := range f.workflows {
		if w.Key == ref || w.ID == ref {
			found := w
			return &found, nil
		}
	}
	return nil, core.NotFound("workflow %q", ref)
}
func (f *fakeService) DeleteWorkflow(context.Context, string) error { return nil }

func (f *fakeService) CreateTask(_ context.Context, in core.CreateTaskInput) (*core.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.created = append(f.created, in)
	if f.createErr != nil {
		return nil, f.createErr
	}
	return &core.Task{ID: "new", Ref: in.ProjectRef + "-99", Title: in.Title}, nil
}
func (f *fakeService) GetTask(_ context.Context, ref core.TaskRef) (*core.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, t := range f.tasks {
		if t.ID == ref.ID {
			task := t
			return &task, nil
		}
	}
	return nil, core.NotFound("task %q", ref.String())
}
func (f *fakeService) UpdateTask(_ context.Context, _ core.TaskRef, in core.UpdateTaskInput) (*core.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.updated = append(f.updated, in)
	if f.updateErr != nil {
		return nil, f.updateErr
	}
	return &core.Task{}, nil
}
func (f *fakeService) DeleteTask(_ context.Context, ref core.TaskRef, in core.DeleteTaskInput) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deletedRefs = append(f.deletedRefs, ref)
	f.deleted = append(f.deleted, in)
	return f.deleteErr
}
func (f *fakeService) RestoreTask(_ context.Context, ref core.TaskRef) (*core.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.restored = append(f.restored, ref)
	return &core.Task{ID: ref.ID}, nil
}

// PurgeTask is never reached: the board offers no purge.
func (f *fakeService) PurgeTask(context.Context, core.TaskRef) error { return nil }

// TrashStatus reports a trash that is on and empty.
func (f *fakeService) TrashStatus(context.Context) (*core.TrashStatus, error) {
	return &core.TrashStatus{Enabled: true}, nil
}

// GetTimeSettings reports nothing chosen at any level.
func (f *fakeService) GetTimeSettings(context.Context) (*core.TimeSettings, error) {
	return &core.TimeSettings{}, nil
}

// SetTimePrefs is refused: the fake has no person to hold a preference.
func (f *fakeService) SetTimePrefs(context.Context, core.TimePrefsInput) (*core.TimeSettings, error) {
	return nil, core.Invalid("no person")
}

// copyCall is one CopyTask the fake was asked for.
type copyCall struct {
	ref core.TaskRef
	in  core.CopyTaskInput
}

func (*fakeService) BulkTasks(context.Context, core.BulkTaskInput) (*core.BulkResult, error) {
	return nil, core.Internal("the terminal interface makes no bulk requests")
}

func (f *fakeService) CopyTask(_ context.Context, ref core.TaskRef, in core.CopyTaskInput) (*core.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.copies = append(f.copies, copyCall{ref: ref, in: in})
	return &core.Task{ID: "copy", Ref: in.ProjectRef + "-99", Title: in.Title}, nil
}

type moveCall struct {
	ref core.TaskRef
	in  core.MoveTaskInput
}

func (f *fakeService) MoveTask(_ context.Context, ref core.TaskRef, in core.MoveTaskInput) (*core.TaskMove, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.moves = append(f.moves, moveCall{ref: ref, in: in})
	return &core.TaskMove{Task: core.Task{ID: ref.ID, Ref: in.ProjectRef + "-7", Status: "todo"}}, nil
}

func (f *fakeService) SnoozeTask(_ context.Context, ref core.TaskRef, in core.SnoozeInput) (*core.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.snoozes = append(f.snoozes, in)
	until := in.Until
	return &core.Task{ID: ref.ID, SnoozedUntil: &until}, nil
}

func (f *fakeService) SetTaskLevel(_ context.Context, ref core.TaskRef, in core.TaskLevelInput) (*core.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.levels = append(f.levels, in)
	return &core.Task{ID: ref.ID, Level: in.Level}, nil
}

// SetMemberCeiling refuses: the terminal leaves member ceilings to tix member ceiling.
func (f *fakeService) SetMemberCeiling(context.Context, string, core.MemberCeilingInput) (*core.Membership, error) {
	return nil, core.Internal("the terminal interface set a member ceiling")
}

func (f *fakeService) UnsnoozeTask(_ context.Context, ref core.TaskRef) (*core.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.unsnooze = append(f.unsnooze, ref)
	return &core.Task{ID: ref.ID}, nil
}

func (f *fakeService) WakeSnoozed(context.Context, int) (int, error) { return 0, nil }

func (f *fakeService) TaskTree(context.Context, core.TaskRef, int) ([]core.Task, error) {
	return nil, nil
}
func (f *fakeService) AddDependency(_ context.Context, _ core.TaskRef, on core.TaskRef) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deps = append(f.deps, on)
	return nil
}

func (f *fakeService) RemoveDependency(_ context.Context, _ core.TaskRef, on core.TaskRef) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.depsRemoved = append(f.depsRemoved, on)
	return nil
}
func (f *fakeService) ListDependencies(context.Context, core.TaskRef) ([]core.Dependency, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.dependencies, nil
}
func (f *fakeService) DependencyGraph(context.Context, core.TaskRef) (*core.DependencyGraph, error) {
	return &core.DependencyGraph{}, nil
}
func (f *fakeService) AddTag(_ context.Context, _ core.TaskRef, tag string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.tagged = append(f.tagged, tag)
	return nil
}

func (f *fakeService) RemoveTag(_ context.Context, _ core.TaskRef, tag string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.untagged = append(f.untagged, tag)
	return nil
}
func (f *fakeService) StarTask(_ context.Context, ref core.TaskRef) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.starred = append(f.starred, ref)
	return nil
}

func (f *fakeService) UnstarTask(_ context.Context, ref core.TaskRef) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.unstars = append(f.unstars, ref)
	return nil
}

func (f *fakeService) ListStarredProjects(context.Context) ([]core.Project, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []core.Project{}
	for _, p := range f.projects {
		if p.Starred {
			out = append(out, p)
		}
	}
	return out, nil
}

func (f *fakeService) StarProject(_ context.Context, ref string) error {
	return f.markProject(ref, true)
}

func (f *fakeService) UnstarProject(_ context.Context, ref string) error {
	return f.markProject(ref, false)
}

// GetProjectAccess answers the project's access as the grant and restriction
// calls left it, or accessErr.
func (f *fakeService) GetProjectAccess(_ context.Context, ref string) (*core.ProjectAccess, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.accessAsked = append(f.accessAsked, ref)
	if f.accessErr != nil {
		return nil, f.accessErr
	}
	a := f.accessOf(ref)
	out := *a
	out.Grants = slices.Clone(a.Grants)
	return &out, nil
}

// PutProjectGrant sets or replaces one subject's grant.
func (f *fakeService) PutProjectGrant(_ context.Context, ref string, in core.ProjectGrantInput) (*core.ProjectGrant, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.grantsPut = append(f.grantsPut, in)
	if f.grantErr != nil {
		return nil, f.grantErr
	}
	a := f.accessOf(ref)
	g := core.ProjectGrant{Subject: in.Subject, Role: in.Role}
	if i := slices.IndexFunc(a.Grants, func(g core.ProjectGrant) bool { return g.Subject == in.Subject }); i >= 0 {
		a.Grants[i] = g
	} else {
		a.Grants = append(a.Grants, g)
	}
	return &g, nil
}

// RemoveProjectGrant drops one subject's grant.
func (f *fakeService) RemoveProjectGrant(_ context.Context, ref, subject string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.grantsGone = append(f.grantsGone, subject)
	if f.grantErr != nil {
		return f.grantErr
	}
	a := f.accessOf(ref)
	before := len(a.Grants)
	a.Grants = slices.DeleteFunc(a.Grants, func(g core.ProjectGrant) bool { return g.Subject == subject })
	if len(a.Grants) == before {
		return core.NotFound("grant %q", subject)
	}
	return nil
}

// SetProjectRestricted records the restriction on the access and on the
// listed project, as the next listing would read it back.
func (f *fakeService) SetProjectRestricted(_ context.Context, ref string, in core.ProjectRestrictionInput) (*core.Project, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.restrictions = append(f.restrictions, in.Restricted)
	if f.grantErr != nil {
		return nil, f.grantErr
	}
	f.accessOf(ref).Restricted = in.Restricted
	for i := range f.projects {
		if f.projects[i].Key == ref || f.projects[i].ID == ref {
			f.projects[i].Restricted = in.Restricted
			p := f.projects[i]
			return &p, nil
		}
	}
	return &core.Project{Key: ref, Restricted: in.Restricted}, nil
}

// accessOf is the project's access record, made on first use. The caller
// holds the lock.
func (f *fakeService) accessOf(ref string) *core.ProjectAccess {
	if f.access == nil {
		f.access = map[string]*core.ProjectAccess{}
	}
	if a, ok := f.access[ref]; ok {
		return a
	}
	a := &core.ProjectAccess{Project: ref, Grants: []core.ProjectGrant{}}
	f.access[ref] = a
	return a
}

// markProject sets a listed project's star, as the service's would be read
// back on the next listing.
func (f *fakeService) markProject(ref string, starred bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := range f.projects {
		if f.projects[i].Key == ref || f.projects[i].ID == ref {
			f.projects[i].Starred = starred
			f.projectStars = append(f.projectStars, ref)
			return nil
		}
	}
	return core.NotFound("project %q", ref)
}

func (f *fakeService) CheckTaskItem(_ context.Context, ref core.TaskRef, in core.CheckItemInput) (*core.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.checks = append(f.checks, in)
	return &core.Task{ID: ref.ID}, nil
}

func (f *fakeService) ListTags(context.Context) ([]core.Tag, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.tags, f.tagsErr
}
func (f *fakeService) AddComment(_ context.Context, _ core.TaskRef, body string) (*core.Comment, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.comments = append(f.comments, body)
	return &core.Comment{Body: body}, nil
}
func (f *fakeService) ListComments(context.Context, core.TaskRef) ([]core.Comment, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.thread, nil
}
func (f *fakeService) EditComment(_ context.Context, id, body string) (*core.Comment, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.commentsEdited = append(f.commentsEdited, [2]string{id, body})
	return &core.Comment{ID: id, Body: body}, nil
}
func (f *fakeService) DeleteComment(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.commentsGone = append(f.commentsGone, id)
	return nil
}
func (f *fakeService) AddReaction(_ context.Context, id, emoji string) (*core.Comment, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reactions = append(f.reactions, "+"+id+" "+emoji)
	return &core.Comment{ID: id}, nil
}
func (f *fakeService) RemoveReaction(_ context.Context, id, emoji string) (*core.Comment, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reactions = append(f.reactions, "-"+id+" "+emoji)
	return &core.Comment{ID: id}, nil
}
func (f *fakeService) PutArtifact(_ context.Context, _ core.TaskRef, in core.ArtifactInput) (*core.Artifact, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.artifacts = append(f.artifacts, in)
	if f.artifactErr != nil {
		return nil, f.artifactErr
	}
	return &core.Artifact{Kind: in.Kind, Name: in.Name}, nil
}
func (f *fakeService) ListArtifacts(context.Context, core.TaskRef) ([]core.Artifact, error) {
	return nil, nil
}

func (f *fakeService) ArtifactLimits(context.Context) (*core.ArtifactLimits, error) {
	l := core.EffectiveArtifactLimits(core.DefaultArtifactMaxBytes, core.DefaultArtifactTypes, core.Tenant{})
	return &l, nil
}

func (f *fakeService) ClaimNext(context.Context, core.ClaimNextInput) (*core.Claim, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.claimedNext = true
	return &core.Claim{Task: &core.Task{ID: "next"}, LeaseToken: "token-next"}, nil
}

func (f *fakeService) RenewLease(context.Context, core.TaskRef, string, core.Duration) (*core.Claim, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.renewed++
	return &core.Claim{}, nil
}

func (f *fakeService) SweepLeases(context.Context, int) (int, error) { return 0, nil }

func (f *fakeService) ListAudit(_ context.Context, filter core.AuditFilter) ([]core.AuditEntry, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.auditFilter = append(f.auditFilter, filter)
	if f.auditErr != nil {
		return nil, "", f.auditErr
	}
	return f.audit, f.auditCursor, nil
}
func (f *fakeService) AuditFacets(context.Context) (*core.AuditFacets, error) {
	if f.facets != nil {
		return f.facets, nil
	}
	return &core.AuditFacets{}, nil
}
func (f *fakeService) Prune(context.Context, core.PruneInput) (*core.PruneResult, error) {
	return nil, nil
}
func (f *fakeService) GetRetention(context.Context) (*core.RetentionPolicy, error) { return nil, nil }
func (f *fakeService) PutRetention(context.Context, core.RetentionPolicy) (*core.RetentionPolicy, error) {
	return nil, nil
}

func (f *fakeService) GetSCIM(context.Context) (*core.SCIMSettings, error) { return nil, nil }

func (f *fakeService) EnableSCIM(context.Context) (*core.SCIMSettings, error) { return nil, nil }

func (f *fakeService) DisableSCIM(context.Context) (*core.SCIMSettings, error) { return nil, nil }

func (f *fakeService) RotateSCIMToken(context.Context) (*core.SCIMSettings, error) { return nil, nil }

func (f *fakeService) MapSCIMGroup(context.Context, core.SCIMGroupRoleInput) (*core.SCIMGroupRole, error) {
	return nil, nil
}

func (f *fakeService) UnmapSCIMGroup(context.Context, string) error { return nil }

func (f *fakeService) GetHousekeeping(context.Context, string) (*core.HousekeepingView, error) {
	return nil, nil
}

func (f *fakeService) PutHousekeeping(context.Context, core.HousekeepingInput) (*core.HousekeepingView, error) {
	return nil, nil
}

func (f *fakeService) RunHousekeeping(context.Context, core.HousekeepingRunInput) (*core.HousekeepingResult, error) {
	return nil, nil
}

func (f *fakeService) CreateUser(context.Context, core.CreateUserInput) (*core.User, error) {
	return nil, nil
}
func (f *fakeService) CreateInvite(context.Context, core.CreateInviteInput) (*core.IssuedInvite, error) {
	return nil, nil
}
func (f *fakeService) ListInvites(context.Context) ([]core.Invite, error) { return nil, nil }
func (f *fakeService) RevokeInvite(context.Context, string) error         { return nil }
func (f *fakeService) ReissueInvite(context.Context, string, core.ReissueInviteInput) (*core.IssuedInvite, error) {
	return nil, nil
}
func (f *fakeService) PreviewInvite(context.Context, string) (*core.InvitePreview, error) {
	return nil, nil
}
func (f *fakeService) AcceptInvite(context.Context, string, core.AcceptInviteInput) (*core.LoginResult, error) {
	return nil, nil
}
func (f *fakeService) GetActor(_ context.Context, id string) (*core.Actor, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.actorsQueried = append(f.actorsQueried, id)
	if a, ok := f.actors[id]; ok {
		return a, nil
	}
	return nil, core.NotFound("actor %q", id)
}
func (f *fakeService) ListActors(context.Context, core.Page) ([]core.Actor, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.directory, "", f.directoryErr
}
func (f *fakeService) GetUser(context.Context, string) (*core.User, error) { return nil, nil }
func (f *fakeService) ListUsers(context.Context, core.UserFilter) ([]core.User, string, error) {
	return nil, "", nil
}
func (f *fakeService) UpdateUser(context.Context, string, core.UpdateUserInput) (*core.User, error) {
	return nil, nil
}
func (f *fakeService) DeleteUser(context.Context, string) error { return nil }
func (f *fakeService) GrantGlobalAdmin(context.Context, core.GlobalAdminInput) (*core.User, error) {
	return nil, nil
}
func (f *fakeService) RevokeGlobalAdmin(context.Context, string) error       { return nil }
func (f *fakeService) ListGlobalAdmins(context.Context) ([]core.User, error) { return nil, nil }
func (f *fakeService) ListAccounts(context.Context, core.AccountFilter) ([]core.TenantAccount, string, error) {
	return nil, "", nil
}
func (f *fakeService) ListTenantUsers(context.Context, string, core.UserFilter) ([]core.TenantUser, string, error) {
	return nil, "", nil
}
func (f *fakeService) UpdateDomain(context.Context, string, core.UpdateDomainInput) (*core.Domain, error) {
	return nil, nil
}
func (f *fakeService) ListTenantDomains(context.Context, string) ([]core.Domain, error) {
	return nil, nil
}
func (f *fakeService) CreateTenantUser(context.Context, string, core.CreateUserInput) (*core.User, error) {
	return nil, nil
}
func (f *fakeService) GetAccountLog(context.Context, core.Page) ([]core.AccountLogEntry, string, error) {
	return nil, "", nil
}
func (f *fakeService) GetAccountLogFor(context.Context, string, core.Page) ([]core.AccountLogEntry, string, error) {
	return nil, "", nil
}
func (f *fakeService) AddTenantMember(context.Context, string, core.AddTenantMemberInput) (*core.User, error) {
	return nil, nil
}
func (f *fakeService) UpdateTenantUser(context.Context, string, string, core.UpdateUserInput) (*core.User, error) {
	return nil, nil
}
func (f *fakeService) DeleteTenantUser(context.Context, string, string) error { return nil }
func (f *fakeService) Login(context.Context, core.LoginInput) (*core.LoginResult, error) {
	return nil, nil
}
func (f *fakeService) SessionPolicy(context.Context) (*core.SessionPolicy, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var t core.Tenant
	if f.tenant != nil {
		t = *f.tenant
	}
	p := core.EffectiveSessionPolicy(core.SessionPolicy{TTL: core.DefaultSessionTTL,
		RememberTTL: core.DefaultSessionRememberTTL}, t)
	return &p, nil
}
func (f *fakeService) SSHLoginChallenge(context.Context) (*core.SSHChallenge, error) {
	return nil, nil
}
func (f *fakeService) SSHLogin(context.Context, core.SSHLoginInput) (*core.LoginResult, error) {
	return nil, nil
}
func (f *fakeService) TOTPStatus(context.Context) (*core.TOTPStatus, error) { return nil, nil }
func (f *fakeService) BeginTOTPEnrolment(context.Context) (*core.TOTPEnrolment, error) {
	return nil, nil
}
func (f *fakeService) ConfirmTOTPEnrolment(context.Context, string) (*core.TOTPRecoveryCodes, error) {
	return nil, nil
}
func (f *fakeService) VerifySecondFactor(context.Context, string) error { return nil }
func (f *fakeService) RemoveTOTP(context.Context, string) error         { return nil }
func (f *fakeService) RegenerateRecoveryCodes(context.Context) (*core.TOTPRecoveryCodes, error) {
	return nil, nil
}
func (f *fakeService) ClearUserTOTP(context.Context, string) error { return nil }
func (f *fakeService) Logout(context.Context) error                { return nil }
func (f *fakeService) SwitchTenant(context.Context, core.SwitchTenantInput) (*core.LoginResult, error) {
	return nil, nil
}
func (f *fakeService) CreateToken(context.Context, core.CreateTokenInput) (*core.IssuedToken, error) {
	return nil, nil
}
func (f *fakeService) ListTokens(context.Context, string) ([]core.APIToken, error) { return nil, nil }
func (f *fakeService) RevokeToken(context.Context, string) error                   { return nil }
func (f *fakeService) ListSessions(context.Context, core.Page) ([]core.SessionInfo, string, error) {
	return nil, "", nil
}
func (f *fakeService) RevokeSession(context.Context, string) error { return nil }
func (f *fakeService) RotateToken(context.Context, string, core.RotateTokenInput) (*core.IssuedToken, error) {
	return nil, nil
}

func (f *fakeService) ListConnections(context.Context) (*core.ConnectionList, error) {
	return nil, nil
}
func (f *fakeService) EndConnection(context.Context, string) error { return nil }

func (f *fakeService) Status(context.Context) (*core.StatusReport, error) { return nil, nil }

func (f *fakeService) EnrolSSHKey(context.Context, core.EnrolSSHKeyInput) (*core.SSHKey, error) {
	return nil, nil
}
func (f *fakeService) ListSSHKeys(context.Context, string) ([]core.SSHKey, error) { return nil, nil }
func (f *fakeService) RevokeSSHKey(context.Context, string) error                 { return nil }

func (f *fakeService) PutWebhook(context.Context, core.WebhookInput) (*core.IssuedWebhook, error) {
	return nil, nil
}
func (f *fakeService) PingWebhook(context.Context, string) (*core.WebhookDelivery, error) {
	return nil, nil
}
func (f *fakeService) ListWebhooks(context.Context) ([]core.WebhookEndpoint, error) { return nil, nil }
func (f *fakeService) DeleteWebhook(context.Context, string) error                  { return nil }
func (f *fakeService) ListDeliveries(context.Context, core.DeliveryFilter) ([]core.WebhookDelivery, string, error) {
	return nil, "", nil
}
func (f *fakeService) RedeliverWebhook(context.Context, string) error { return nil }

func (f *fakeService) ExportTo(context.Context, core.ExportInput, io.Writer) error { return nil }
func (f *fakeService) ImportTasks(context.Context, io.Reader, core.TaskImportInput) (*core.TaskImportResult, error) {
	return nil, nil
}
func (f *fakeService) ExportTasks(context.Context, core.TaskExportInput, io.Writer) error {
	return nil
}
func (f *fakeService) ImportFrom(context.Context, io.Reader, core.ImportInput) (*core.ImportResult, error) {
	return nil, nil
}

func (f *fakeService) PutSyncSource(context.Context, core.SyncSourceInput) (*core.SyncSource, error) {
	return nil, nil
}
func (f *fakeService) ListSyncSources(context.Context) ([]core.SyncSource, error) { return nil, nil }
func (f *fakeService) DeleteSyncSource(context.Context, string) error             { return nil }
func (f *fakeService) RunSync(context.Context, core.RunSyncInput) (*core.SyncResult, error) {
	return nil, nil
}

func (f *fakeService) ExportBundle(context.Context, core.BundleExportInput, io.Writer) error {
	return nil
}

func (f *fakeService) ImportBundle(context.Context, io.Reader, core.BundleImportInput) (*core.BundleResult, error) {
	return nil, nil
}

func (f *fakeService) ListSSOProviders(context.Context) ([]core.SSOProvider, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]core.SSOProvider(nil), f.ssoProviders...), nil
}

func (f *fakeService) GetSSOProvider(context.Context, string) (*core.SSOProvider, error) {
	return nil, core.NotFound("sso provider")
}

func (f *fakeService) CreateSSOProvider(context.Context, core.CreateSSOProviderInput) (*core.SSOProvider, error) {
	return nil, core.Invalid("not supported by the fake")
}

func (f *fakeService) UpdateSSOProvider(context.Context, string, core.UpdateSSOProviderInput) (*core.SSOProvider, error) {
	return nil, core.Invalid("not supported by the fake")
}

func (f *fakeService) DeleteSSOProvider(context.Context, string) error { return nil }

func (f *fakeService) RefreshSAMLMetadata(context.Context, string) (*core.SSOProvider, error) {
	return &core.SSOProvider{}, nil
}

func (f *fakeService) SignInOptions(context.Context) (*core.SignInOptions, error) {
	return &core.SignInOptions{PasswordLogin: core.PasswordLoginAllowed}, nil
}

func (f *fakeService) SignUp(context.Context, core.SignUpInput) (*core.SignUpReceipt, error) {
	return nil, core.NotFound("self sign-up is not offered by the fake")
}

func (f *fakeService) BeginSSOLogin(context.Context, core.BeginSSOInput) (*core.SSOBegin, error) {
	return nil, core.Invalid("not supported by the fake")
}

func (f *fakeService) CompleteSSOLogin(context.Context, core.CompleteSSOInput) (*core.LoginResult, error) {
	return nil, core.Invalid("not supported by the fake")
}

func (f *fakeService) ExchangeSSOCode(context.Context, core.SSOExchangeInput) (*core.LoginResult, error) {
	return nil, core.Invalid("not supported by the fake")
}

func (f *fakeService) SAMLMetadata(context.Context, core.SAMLMetadataInput) (*core.SAMLMetadata, error) {
	return nil, core.Invalid("not supported by the fake")
}

var _ core.Service = (*fakeService)(nil)

func (f *fakeService) CreatePairing(context.Context, core.CreatePairingInput) (*core.IssuedPairing, error) {
	return nil, nil
}

func (f *fakeService) RedeemPairing(context.Context, core.RedeemPairingInput) (*core.PairingResult, error) {
	return nil, nil
}

func (f *fakeService) CreateAgent(context.Context, core.CreateAgentInput) (*core.Actor, error) {
	return nil, core.Invalid("not supported by the fake")
}

func (f *fakeService) SetAgentOwner(context.Context, string, core.SetAgentOwnerInput) (*core.Actor, error) {
	return nil, core.Invalid("not supported by the fake")
}

func (f *fakeService) ExplainAccess(context.Context, core.AccessExplainInput) (*core.AccessExplanation, error) {
	return nil, core.Invalid("not supported by the fake")
}

func (f *fakeService) SetAgentVisibility(context.Context, string, core.SetAgentVisibilityInput) (*core.Actor, error) {
	return nil, core.Invalid("not supported by the fake")
}

func (f *fakeService) RenameActor(context.Context, string, core.RenameActorInput) (*core.Actor, error) {
	return nil, core.Invalid("not supported by the fake")
}

func (f *fakeService) ListInstanceSSOProviders(context.Context) ([]core.InstanceSSOProvider, error) {
	return nil, core.Invalid("not supported by the fake")
}

func (f *fakeService) GetInstanceSSOProvider(context.Context, string) (*core.InstanceSSOProvider, error) {
	return nil, core.Invalid("not supported by the fake")
}

func (f *fakeService) CreateInstanceSSOProvider(context.Context, core.CreateInstanceSSOProviderInput) (*core.InstanceSSOProvider, error) {
	return nil, core.Invalid("not supported by the fake")
}

func (f *fakeService) UpdateInstanceSSOProvider(context.Context, string, core.UpdateInstanceSSOProviderInput) (*core.InstanceSSOProvider, error) {
	return nil, core.Invalid("not supported by the fake")
}

func (f *fakeService) DeleteInstanceSSOProvider(context.Context, string) error {
	return core.Invalid("not supported by the fake")
}

func (f *fakeService) ListSSOOptIns(context.Context) ([]core.SSOOptIn, error) {
	return nil, core.Invalid("not supported by the fake")
}

func (f *fakeService) SetSSOOptIn(context.Context, string, core.SetSSOOptInInput) (*core.SSOOptIn, error) {
	return nil, core.Invalid("not supported by the fake")
}

func (f *fakeService) DeleteSSOOptIn(context.Context, string) (*core.SSOOptOut, error) {
	return nil, core.Invalid("not supported by the fake")
}
