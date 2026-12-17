// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/clock"
	"github.com/heliopsy/tix/internal/connections"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/egress"
	"github.com/heliopsy/tix/internal/service"
	"github.com/heliopsy/tix/internal/store"
	"github.com/heliopsy/tix/internal/store/sqlite"
	"github.com/heliopsy/tix/internal/store/sqlite/sqlitetest"
	"github.com/heliopsy/tix/internal/web"
)

// webService completes core.Service with stand-ins for the transfer and sync
// groups, which other packages are still implementing.
type webService struct {
	*service.Local
	sources    map[string]*core.SyncSource
	exported   string
	lastImport core.ImportInput
	clock      *clock.Fake
	// syncRuns are the completion entries a real import would have written.
	// The stand-in RunSync below never reaches internal/service, so nothing
	// else would put a "sync.run" entry in the trail, and the run history
	// screen reads exactly those. They are shaped like the entries
	// (*Local).RunSync records: action "sync.run", subject "sync_source",
	// and the whole core.SyncResult as the after image.
	syncRuns []core.AuditEntry
	// logoutSucceeds makes the stand-in accept a sign-out. See Logout below.
	logoutSucceeds bool
	// actorPagesNeverEnd and projectPagesNeverEnd answer every page with a
	// cursor for another one, which is what a directory longer than a bounded
	// walk looks like to a handler. Reaching that case for real needs 20,000
	// actors or projects seeded, which no test can afford, and the behaviour
	// under test is what the screen says when the walk stops short rather than
	// the store's ability to hold them.
	actorPagesNeverEnd   bool
	projectPagesNeverEnd bool
	// auditCalls counts ListAudit calls, so a test can assert a screen never
	// asked for the log on behalf of a reader who may not read it.
	auditCalls atomic.Int64
}

var _ core.Service = (*webService)(nil)

// newWebService wraps the real local service.
func newWebService(l *service.Local, clk *clock.Fake) *webService {
	return &webService{Local: l, clock: clk, sources: map[string]*core.SyncSource{},
		exported: `{"kind":"header","header":{"version":1,"tenant_key":"acme"}}` + "\n"}
}

// Logout accepts the sign-out when the test asked it to. The real service
// ends the session the API middleware resolved from a cookie, and this
// fixture authenticates by header, so every sign-out it sees would otherwise
// fail as unauthenticated and no test here could reach the path a sign-out
// that worked takes through the handler.
func (s *webService) Logout(ctx context.Context) error {
	if s.logoutSucceeds {
		return nil
	}
	return s.Local.Logout(ctx)
}

// ListActors answers with another cursor forever when the fixture asked it to,
// so a walk of the directory stops at its bound rather than at the end.
func (s *webService) ListActors(ctx context.Context, page core.Page) ([]core.Actor, string, error) {
	if !s.actorPagesNeverEnd {
		return s.Local.ListActors(ctx, page)
	}
	page.Cursor = ""
	found, _, err := s.Local.ListActors(ctx, page)
	return found, "there-is-always-another-page", err
}

// ListProjects answers with another cursor forever when the fixture asked it
// to, the same way ListActors above does.
func (s *webService) ListProjects(ctx context.Context, filter core.ProjectFilter) ([]core.Project, string, error) {
	if !s.projectPagesNeverEnd {
		return s.Local.ListProjects(ctx, filter)
	}
	filter.Page.Cursor = ""
	found, _, err := s.Local.ListProjects(ctx, filter)
	return found, "there-is-always-another-page", err
}

func (s *webService) ExportTo(ctx context.Context, _ core.ExportInput, w io.Writer) error {
	if _, err := core.RequireActor(ctx); err != nil {
		return err
	}
	_, err := io.WriteString(w, s.exported)
	return err
}

func (s *webService) ImportFrom(ctx context.Context, r io.Reader, in core.ImportInput) (*core.ImportResult, error) {
	if _, err := core.RequireActor(ctx); err != nil {
		return nil, err
	}
	body, err := io.ReadAll(r)
	if err != nil {
		return nil, core.Invalid("reading snapshot: %v", err)
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, core.Invalid("snapshot is empty")
	}
	s.lastImport = in
	return &core.ImportResult{Created: map[string]int{"task": 2}, DryRun: in.DryRun}, nil
}

func (s *webService) PutSyncSource(ctx context.Context, in core.SyncSourceInput) (*core.SyncSource, error) {
	actor, err := core.RequireActor(ctx)
	if err != nil {
		return nil, err
	}
	stored, err := s.Local.PutSyncSource(ctx, in)
	if err != nil {
		return nil, err
	}
	if in.Check {
		return stored, nil
	}
	id := in.ID
	if id == "" {
		id = "src-" + in.Name
	}
	src := *stored
	src.ID, src.TenantID = id, actor.TenantID
	s.sources[id] = &src
	return &src, nil
}

func (s *webService) ListSyncSources(ctx context.Context) ([]core.SyncSource, error) {
	actor, err := core.RequireActor(ctx)
	if err != nil {
		return nil, err
	}
	out := []core.SyncSource{}
	for _, src := range s.sources {
		if src.TenantID == actor.TenantID {
			out = append(out, *src)
		}
	}
	return out, nil
}

func (s *webService) DeleteSyncSource(ctx context.Context, id string) error {
	if _, err := core.RequireActor(ctx); err != nil {
		return err
	}
	if _, ok := s.sources[id]; !ok {
		return core.NotFound("sync source %q", id)
	}
	delete(s.sources, id)
	return nil
}

func (s *webService) RunSync(ctx context.Context, in core.RunSyncInput) (*core.SyncResult, error) {
	actor, err := core.RequireActor(ctx)
	if err != nil {
		return nil, err
	}
	src, ok := s.sources[in.SourceID]
	if !ok {
		return nil, core.NotFound("sync source %q", in.SourceID)
	}
	if strings.HasSuffix(src.MappingPath, "missing.yaml") {
		return nil, core.Invalid("reading mapping file %q: no such file or directory", src.MappingPath)
	}
	// Three distinct counts, so a test asserting on the run history pins each
	// column separately rather than matching whichever one happens to share a
	// value with another.
	result := &core.SyncResult{System: src.System, Source: src.Name,
		ImportResult: core.ImportResult{
			Created:  map[string]int{"task": 2},
			Updated:  map[string]int{"task": 3},
			Skipped:  map[string]int{"task": 5},
			Warnings: []string{"assignee nobody has no tix actor; preserved as a custom field"},
			DryRun:   in.DryRun,
		},
		UnmatchedUsers: []string{"Nobody Known", "Zed External"}}
	if in.DryRun {
		return result, nil
	}
	snapshot, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}
	now := s.now()
	src.LastRunAt, src.LastStatus = &now, "ok"
	s.syncRuns = append(s.syncRuns, core.AuditEntry{
		Seq: int64(len(s.syncRuns) + 1), TenantID: actor.TenantID, ActorID: actor.ID,
		Action: "sync.run", SubjectType: "sync_source", SubjectID: src.ID,
		After: snapshot, Source: core.SourceSystem, OccurredAt: now,
		Via: core.ViaFrom(ctx).Derive(core.ViaSync),
	})
	return result, nil
}

// now is the instant the stand-in stamps a run with, taken from the fixture's
// fake clock so a test never depends on wall time.
func (s *webService) now() time.Time { return s.clock.Now() }

// ListAudit serves the run history from the entries the stand-in RunSync
// above recorded, and delegates every other filter to the real service. A
// real import writes its completion entry through the same trail, so the
// screen reading it cannot tell the difference; nothing else in this package
// asks for that action, so no other test is affected.
func (s *webService) ListAudit(ctx context.Context, f core.AuditFilter) ([]core.AuditEntry, string, error) {
	s.auditCalls.Add(1)
	if !slices.Contains(f.Actions, "sync.run") {
		return s.Local.ListAudit(ctx, f)
	}
	actor, err := core.RequireActor(ctx)
	if err != nil {
		return nil, "", err
	}
	out := []core.AuditEntry{}
	for i := len(s.syncRuns) - 1; i >= 0; i-- {
		if s.syncRuns[i].TenantID == actor.TenantID {
			out = append(out, s.syncRuns[i])
		}
	}
	return out, "", nil
}

// fixture is the browser interface over a real service on a temporary database.
type fixture struct {
	t       *testing.T
	server  *httptest.Server
	svc     *webService
	store   *sqlite.Store
	clock   *clock.Fake
	tenantA core.Tenant
	tenantB core.Tenant
	actorA  core.Actor
	actorB  core.Actor
	project core.Project
	live    *connections.Registry
}

// testTOTPKey seals the second factors these tests enrol. A fixed value
// rather than a generated one, so a failure is reproducible.
const testTOTPKey = "dGl4LXdlYi10ZXN0LXNlY29uZC1mYWN0b3Ita2V5ISE="

// contextActor is the actor a test request speaks for, chosen by a header the
// fixture's stand-in for the API middleware reads.
const actorHeader = "X-Test-Actor"

// newFixture builds two tenants, each with a project, behind the web handler.
func newFixture(t *testing.T) *fixture { t.Helper(); return newFixtureWith(t) }

// newFixtureWith is newFixture with further options on the web handler.
func newFixtureWith(t *testing.T, opts ...web.Option) *fixture {
	t.Helper()
	return newFixtureHooks(t, service.HookOff, opts...)
}

// newFixtureHooks is newFixtureWith with the service queueing webhook
// deliveries the way the mode says, for a screen that needs them queued.
func newFixtureHooks(t *testing.T, hooks service.HookMode, opts ...web.Option) *fixture {
	t.Helper()
	return newFixtureService(t, []service.Option{service.WithHooks(hooks)}, opts...)
}

// newFixtureService is newFixture with further options on the service, for a
// screen that depends on how the server was configured.
func newFixtureService(t *testing.T, svcOpts []service.Option, opts ...web.Option) *fixture {
	t.Helper()
	ctx := context.Background()
	clk := clock.NewFakeAt()

	st, err := sqlite.Open(sqlitetest.Path(t), clk)
	if err != nil {
		t.Fatalf("opening store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.Migrate(ctx); err != nil {
		t.Fatalf("migrating: %v", err)
	}

	f := &fixture{t: t, store: st, clock: clk}
	f.tenantA = seedTenant(t, st, "acme", "Acme Works")
	f.tenantB = seedTenant(t, st, "other", "Other Ltd")
	f.live = connections.New(connections.WithClock(clk), connections.WithServerID("srv-test"))
	local := service.New(st, append([]service.Option{service.WithClock(clk),
		service.WithConnections(f.live), service.WithTOTPKey(testTOTPKey),
		// Identity providers in tests are httptest servers on loopback.
		service.WithEgress(egress.Permissive()),
		// A shared host, as tix serve is, with a sync directory and tenant
		// acme bound to the server's sync environment.
		service.WithSyncHost(service.SyncHost{FileRoot: t.TempDir(), EnvSources: []string{"acme/*"}})}, svcOpts...)...)
	f.svc = newWebService(local, clk)
	f.actorA = seedPerson(t, st, f.tenantA.ID, "alice", "alice@acme.test", core.RoleAdmin)
	f.actorB = seedActor(t, st, f.tenantB.ID, "bob", core.RoleAdmin)
	f.project = seedProject(t, st, f.tenantA.ID, "infra")
	seedProject(t, st, f.tenantB.ID, "other")

	handler := web.Handler(f.svc, append([]web.Option{web.WithEventsPath("/api/v1/events")}, opts...)...)
	f.server = httptest.NewServer(f.authenticate(handler))
	t.Cleanup(f.server.Close)
	return f
}

// authenticate stands in for the API middleware, which resolves the tenant and
// the actor before the browser interface sees a request.
func (f *fixture) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := core.WithTenant(r.Context(), core.TenantScope{TenantID: f.tenantA.ID})
		if actor := f.actorFor(r.Header.Get(actorHeader)); actor != nil {
			ctx = core.WithActor(ctx, actor)
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// actorFor resolves the actor a test request names.
func (f *fixture) actorFor(name string) *core.Actor {
	switch name {
	case "":
		return nil
	case "alice":
		return copyActor(f.actorA, []core.Scope{core.ScopeAll}, core.RoleAdmin)
	case "bob":
		return copyActor(f.actorB, []core.Scope{core.ScopeAll}, core.RoleAdmin)
	case "viewer":
		return copyActor(f.actorA, core.RoleViewer.Scopes(), core.RoleViewer)
	case "session":
		// alice signed in through a browser session, which is what puts
		// her memberships on whoami's answer.
		out := copyActor(f.actorA, []core.Scope{core.ScopeAll}, core.RoleAdmin)
		out.SessionID = "session-test"
		return out
	case "token":
		// alice through an API token of hers rather than a sign-in.
		out := copyActor(f.actorA, []core.Scope{core.ScopeAll}, core.RoleAdmin)
		out.TokenID, out.TokenName = "token-test", "alice-cli"
		return out
	case "useradmin":
		// user:admin and nothing else. It can read the user list and cannot
		// clear anybody's second factor, which is the pair the enrolment
		// control on that screen is drawn from.
		return copyActor(f.actorA, []core.Scope{core.ScopeUserAdmin}, core.Role(""))
	case "script":
		// alice's member scopes on a token without account:read, as a
		// script holds: it acts as her and may not issue her tokens.
		out := copyActor(f.actorA, core.RoleMember.Scopes(), core.RoleMember)
		out.TokenID, out.TokenName = "token-script", "alice-script"
		return out
	case "tokenkeeper":
		// token:admin, and task:read so it can mint a token of its own
		// (a creator cannot grant a scope it does not hold). Short of the
		// tenant:admin that lets the screen show somebody else's
		// credentials. No role, so the role grants nothing on top.
		return copyActor(f.actorA,
			[]core.Scope{core.ScopeTokenAdmin, core.ScopeTaskRead}, core.Role(""))
	default:
		// "actor:<id>" speaks for an identifier the test made rather than one
		// the fixture seeded, which is how a request can come from an account
		// the screens themselves created. A user account and its actor share
		// an identifier, so this is what "the reader is one of the rows" looks
		// like on the user administration screen.
		if id, ok := strings.CutPrefix(name, "member:"); ok {
			as := f.actorA
			as.ID = id
			return copyActor(as, core.RoleMember.Scopes(), core.RoleMember)
		}
		if id, ok := strings.CutPrefix(name, "viewer:"); ok {
			// A person signed in with the tenant role viewer and nothing
			// else, so a project grant can raise as well as narrow them.
			as := f.actorA
			as.ID = id
			return copyActor(as, nil, core.RoleViewer)
		}
		if id, ok := strings.CutPrefix(name, "actor:"); ok {
			as := f.actorA
			as.ID = id
			return copyActor(as, []core.Scope{core.ScopeAll}, core.RoleAdmin)
		}
		return nil
	}
}

// asActor returns a browser speaking for one actor identifier.
func (f *fixture) asActor(id string) *browser { return f.as("actor:" + id) }

// copyActor builds a request actor with the given authority.
func copyActor(a core.Actor, scopes []core.Scope, role core.Role) *core.Actor {
	out := a
	out.Scopes = scopes
	out.Role = role
	return &out
}

func seedTenant(t *testing.T, st *sqlite.Store, key, name string) core.Tenant {
	t.Helper()
	ctx := context.Background()
	tenant := core.Tenant{Key: key, Name: name}
	if err := st.Unscoped(ctx, func(u store.UnscopedTx) error {
		return u.CreateTenant(ctx, &tenant)
	}); err != nil {
		t.Fatalf("creating tenant %q: %v", key, err)
	}
	return tenant
}

func seedActor(t *testing.T, st *sqlite.Store, tenantID, handle string, role core.Role) core.Actor {
	t.Helper()
	ctx := context.Background()
	actor := core.Actor{Kind: core.ActorUser, Handle: handle, Role: role,
		Scopes: []core.Scope{core.ScopeAll}}
	if err := st.Update(ctx, core.TenantScope{TenantID: tenantID}, func(tx store.Tx) error {
		return tx.CreateActor(ctx, &actor)
	}); err != nil {
		t.Fatalf("creating actor %q: %v", handle, err)
	}
	actor.TenantID = tenantID
	return actor
}

// seedPerson is seedActor for a person: an account with no password, and an
// actor linked to it, as user administration writes them.
func seedPerson(t *testing.T, st *sqlite.Store, tenantID, handle, email string, role core.Role) core.Actor {
	t.Helper()
	ctx := context.Background()
	user := core.User{Email: email}
	actor := core.Actor{Kind: core.ActorUser, Handle: handle, Role: role,
		Scopes: []core.Scope{core.ScopeAll}}
	if err := st.Update(ctx, core.TenantScope{TenantID: tenantID}, func(tx store.Tx) error {
		if err := tx.CreateUser(ctx, &user, ""); err != nil {
			return err
		}
		actor.UserID = user.ID
		return tx.CreateActor(ctx, &actor)
	}); err != nil {
		t.Fatalf("creating person %q: %v", handle, err)
	}
	actor.TenantID = tenantID
	return actor
}

func seedProject(t *testing.T, st *sqlite.Store, tenantID, key string) core.Project {
	t.Helper()
	ctx := context.Background()
	wf := core.Workflow{Key: "default", Name: "Default", Definition: service.BuiltinWorkflow()}
	project := core.Project{Key: key, Name: strings.ToUpper(key)}
	if err := st.Update(ctx, core.TenantScope{TenantID: tenantID}, func(tx store.Tx) error {
		if err := tx.PutWorkflow(ctx, &wf); err != nil {
			return err
		}
		project.WorkflowID = wf.ID
		return tx.CreateProject(ctx, &project)
	}); err != nil {
		t.Fatalf("seeding project %q: %v", key, err)
	}
	return project
}

// browser is one test client with its own cookie jar, as a browser has.
type browser struct {
	t      *testing.T
	fix    *fixture
	client *http.Client
	actor  string
	// lang is the Accept-Language the browser sends, empty for none.
	lang string
}

// as returns a browser signed in as the named actor.
func (f *fixture) as(actor string) *browser {
	f.t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		f.t.Fatalf("building cookie jar: %v", err)
	}
	// The server's own transport, never http.DefaultTransport: every
	// httptest.Server.Close calls CloseIdleConnections on the default one, so a
	// parallel test shutting its server down broke this browser's request in
	// flight ("transport connection broken: CloseIdleConnections called").
	client := &http.Client{Jar: jar, Transport: f.server.Client().Transport, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	return &browser{t: f.t, fix: f, client: client, actor: actor}
}

// get fetches one page.
func (b *browser) get(path string) *http.Response {
	b.t.Helper()
	req, err := http.NewRequest(http.MethodGet, b.fix.server.URL+path, nil)
	if err != nil {
		b.t.Fatalf("building request: %v", err)
	}
	b.stamp(req)
	resp, err := b.client.Do(req)
	if err != nil {
		b.t.Fatalf("getting %s: %v", path, err)
	}
	return resp
}

// page fetches one page and returns its body.
func (b *browser) page(path string) string {
	b.t.Helper()
	resp := b.get(path)
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		b.t.Fatalf("GET %s = %d, want 200", path, resp.StatusCode)
	}
	return readAll(b.t, resp)
}

// post submits a form the way a browser without JavaScript does, carrying the
// CSRF value the page it was rendered from issued.
func (b *browser) post(path string, form url.Values) *http.Response {
	b.t.Helper()
	form.Set("csrf_token", b.csrf())
	return b.postRaw(path, form)
}

// postRaw submits a form exactly as given, without adding a CSRF value.
func (b *browser) postRaw(path string, form url.Values) *http.Response {
	b.t.Helper()
	req, err := http.NewRequest(http.MethodPost, b.fix.server.URL+path,
		strings.NewReader(form.Encode()))
	if err != nil {
		b.t.Fatalf("building request: %v", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	b.stamp(req)
	resp, err := b.client.Do(req)
	if err != nil {
		b.t.Fatalf("posting %s: %v", path, err)
	}
	return resp
}

// postMultipart submits a form carrying an uploaded file.
func (b *browser) postMultipart(path string, fields map[string]string, filename, content string) *http.Response {
	b.t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	fields["csrf_token"] = b.csrf()
	for name, value := range fields {
		if err := writer.WriteField(name, value); err != nil {
			b.t.Fatalf("writing field %q: %v", name, err)
		}
	}
	if filename != "" {
		part, err := writer.CreateFormFile("snapshot", filename)
		if err != nil {
			b.t.Fatalf("creating file part: %v", err)
		}
		if _, err := io.WriteString(part, content); err != nil {
			b.t.Fatalf("writing file part: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		b.t.Fatalf("closing multipart writer: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, b.fix.server.URL+path, &body)
	if err != nil {
		b.t.Fatalf("building request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	b.stamp(req)
	resp, err := b.client.Do(req)
	if err != nil {
		b.t.Fatalf("posting %s: %v", path, err)
	}
	return resp
}

// stamp names the actor the request speaks for.
func (b *browser) stamp(req *http.Request) {
	if b.actor != "" {
		req.Header.Set(actorHeader, b.actor)
	}
	if b.lang != "" {
		req.Header.Set("Accept-Language", b.lang)
	}
}

// csrf returns a form token for the browser's current CSRF cookie and
// session, as a page would carry it.
func (b *browser) csrf() string {
	b.t.Helper()
	return web.FormToken(b.csrfCookie(), b.cookie(auth.SessionCookieName))
}

// csrfCookie returns the value the browser's CSRF cookie carries, fetching a
// page first when it holds none.
func (b *browser) csrfCookie() string {
	b.t.Helper()
	if value := b.cookie(web.CSRFCookieName); value != "" {
		return value
	}
	resp := b.get("/login")
	_ = resp.Body.Close()
	return b.cookie(web.CSRFCookieName)
}

// cookie reads one cookie from the browser's jar.
func (b *browser) cookie(name string) string {
	parsed, err := url.Parse(b.fix.server.URL)
	if err != nil {
		b.t.Fatalf("parsing server url: %v", err)
	}
	for _, c := range b.client.Jar.Cookies(parsed) {
		if c.Name == name {
			return c.Value
		}
	}
	return ""
}

// readAll drains a response body.
func readAll(t *testing.T, resp *http.Response) string {
	t.Helper()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading body: %v", err)
	}
	return string(body)
}

// body drains a response body and closes it.
func body(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	return readAll(t, resp)
}

// wantStatus fails unless the response carries the expected status.
func wantStatus(t *testing.T, resp *http.Response, want int) {
	t.Helper()
	if resp.StatusCode != want {
		t.Fatalf("status = %d, want %d: %s", resp.StatusCode, want, body(t, resp))
	}
}

// createTask creates a task through the browser and returns its reference.
func (b *browser) createTask(project, title string) string {
	b.t.Helper()
	resp := b.post("/tasks", url.Values{
		"project_ref": {project}, "title": {title}})
	defer func() { _ = resp.Body.Close() }()
	wantStatus(b.t, resp, http.StatusSeeOther)
	location := resp.Header.Get("Location")
	ref := createdRef(location)
	if ref == "" {
		b.t.Fatalf("no task reference in %q", location)
	}
	return ref
}

// createdRef reads the new task's reference out of the redirect a create
// answers with: the toast's flashref when the reader stays on the listing,
// or the task's own path when the preference opens it.
func createdRef(location string) string {
	u, err := url.Parse(location)
	if err != nil {
		return ""
	}
	if ref := u.Query().Get("flashref"); ref != "" {
		return ref
	}
	ref, ok := strings.CutPrefix(u.Path, "/tasks/")
	if !ok {
		return ""
	}
	return ref
}

// refPattern finds a task reference in a redirect target.

// TestFixtureBrowsersUseTheirServersTransport is the other half of
// TestTestsNeverUseTheSharedDefaultTransport: a client with no Transport set
// falls back to http.DefaultTransport without naming it.
func TestFixtureBrowsersUseTheirServersTransport(t *testing.T) {
	t.Parallel()
	b := newFixture(t).as("alice")
	if b.client.Transport == nil || b.client.Transport != b.fix.server.Client().Transport {
		t.Fatal("fixture browsers send through http.DefaultTransport, which any parallel httptest.Server.Close can break")
	}
}
