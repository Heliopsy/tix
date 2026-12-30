// SPDX-License-Identifier: AGPL-3.0-or-later

package capability_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/heliopsy/tix/cmd"
	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/capability"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/httpapi"
	"github.com/heliopsy/tix/internal/web"
)

// serviceMethods returns every exported method of the frozen service contract.
func serviceMethods() []string {
	iface := reflect.TypeOf((*core.Service)(nil)).Elem()
	out := make([]string, 0, iface.NumMethod())
	for i := range iface.NumMethod() {
		out = append(out, iface.Method(i).Name)
	}
	return out
}

func TestRegistryCoversEveryServiceMethod(t *testing.T) {
	t.Parallel()
	declared := map[string]int{}
	for _, op := range capability.Operations() {
		declared[op.Method]++
	}
	for _, name := range serviceMethods() {
		switch declared[name] {
		case 1:
		case 0:
			t.Errorf("service method %q has no capability registry entry", name)
		default:
			t.Errorf("service method %q has %d registry entries", name, declared[name])
		}
	}
	known := map[string]bool{}
	for _, name := range serviceMethods() {
		known[name] = true
	}
	for _, op := range capability.Operations() {
		if !known[op.Method] {
			t.Errorf("operation %q names method %q, which the service does not declare", op.Name, op.Method)
		}
	}
	if len(capability.Operations()) != len(serviceMethods()) {
		t.Errorf("registry holds %d operations for %d service methods",
			len(capability.Operations()), len(serviceMethods()))
	}
}

func TestEveryOperationBindsOrIsExempt(t *testing.T) {
	t.Parallel()
	for _, op := range capability.Operations() {
		for _, surface := range capability.Bound {
			exemption, exempted := op.ExemptionFor(surface)
			if surface == capability.SurfaceSSH && op.CLI == "" {
				if exempted {
					t.Errorf("%s: an ssh exemption on an operation the cli does not bind says nothing, "+
						"because ssh hosts the cli", op.Name)
				}
				continue
			}
			switch {
			case op.Binds(surface) && exempted:
				t.Errorf("%s: %s binding is both declared and exempted", op.Name, surface)
			case op.Binds(surface):
			case !exempted:
				t.Errorf("%s: no %s binding and no exemption", op.Name, surface)
			case strings.TrimSpace(exemption.Reason) == "":
				t.Errorf("%s: %s exemption carries no justification", op.Name, surface)
			}
		}
	}
}

// TestSSHHostsEveryCLIBindingNotExempted pins the derivation the listener's
// allowlist rests on: an operation with a CLI binding is on it unless an
// exemption with a reason takes it off, and nothing else is.
func TestSSHHostsEveryCLIBindingNotExempted(t *testing.T) {
	t.Parallel()
	hosted := map[string]bool{}
	for _, path := range capability.SSHCommands() {
		if strings.HasPrefix(path, "tix ") {
			t.Errorf("ssh command %q keeps the program name", path)
		}
		hosted["tix "+path] = true
	}
	for _, op := range capability.Operations() {
		_, off := op.ExemptionFor(capability.SurfaceSSH)
		switch {
		case op.CLI == "" || off:
			if op.Binds(capability.SurfaceSSH) {
				t.Errorf("%s binds ssh with no cli binding to host or with an exemption", op.Name)
			}
		case !hosted[op.CLI]:
			t.Errorf("%s: %q binds the cli, carries no ssh exemption and is not on the ssh allowlist",
				op.Name, op.CLI)
		}
	}
	derived := map[string]bool{}
	for _, op := range capability.Operations() {
		if !op.Binds(capability.SurfaceSSH) {
			continue
		}
		for _, cli := range append([]string{op.CLI}, op.Formats...) {
			derived[cli] = true
			if !hosted[cli] {
				t.Errorf("%s: %q formats or binds an ssh-bound operation and is not on the ssh allowlist", op.Name, cli)
			}
		}
	}
	for path := range hosted {
		if !derived[path] {
			t.Errorf("%q is on the ssh allowlist and no ssh-bound operation binds or formats it", path)
		}
	}
	if !hosted["tix task link"] {
		t.Error("tix task link formats task.show and is not hosted over ssh")
	}
	for _, path := range []string{"tix login", "tix logout"} {
		if hosted[path] {
			t.Errorf("%q signs a local command line in or out and must not be hosted", path)
		}
	}
}

func TestOperationsAreWellFormed(t *testing.T) {
	t.Parallel()
	names := map[string]bool{}
	for _, op := range capability.Operations() {
		if op.Name == "" {
			t.Errorf("operation for %q has no name", op.Method)
		}
		if names[op.Name] {
			t.Errorf("operation name %q is declared twice", op.Name)
		}
		names[op.Name] = true
		if op.CLI != "" && !strings.HasPrefix(op.CLI, "tix ") {
			t.Errorf("%s: cli binding %q is not a tix command path", op.Name, op.CLI)
		}
		for _, f := range op.Formats {
			if !strings.HasPrefix(f, "tix ") || op.CLI == "" || f == op.CLI {
				t.Errorf("%s: format %q is not a further tix command beside a cli binding", op.Name, f)
			}
		}
		for _, route := range []capability.Route{op.HTTP, op.Web} {
			if route.Zero() {
				continue
			}
			if route.Method == "" || !strings.HasPrefix(route.Pattern, "/") {
				t.Errorf("%s: route %q %q is malformed", op.Name, route.Method, route.Pattern)
			}
		}
		if op.HTTP.Template != "" {
			t.Errorf("%s: an http route renders no template", op.Name)
		}
		// The start of a single sign-on only redirects to the identity
		// provider, as the root redirects to the start screen.
		if op.Web.Method == http.MethodGet && op.Web.Template == "" && !op.Web.Asset && op.Web.Pattern != web.RouteSSOStart {
			t.Errorf("%s: a browser screen names no template", op.Name)
		}
		if op.Web.Query != "" {
			t.Errorf("%s: a browser route is picked by its path, not by %q", op.Name, op.Web.Query)
		}
		for _, l := range op.Limits {
			if !op.Binds(l.Surface) {
				t.Errorf("%s: a %s limitation sits on a binding the operation does not declare",
					op.Name, l.Surface)
			}
			if strings.TrimSpace(l.Reason) == "" {
				t.Errorf("%s: the %s limitation says nothing", op.Name, l.Surface)
			}
			if _, exempted := op.ExemptionFor(l.Surface); exempted {
				t.Errorf("%s: %s is both exempted and limited", op.Name, l.Surface)
			}
		}
		for _, e := range op.Exempt {
			if e.Gap && !strings.HasPrefix(e.Reason, "GAP:") {
				t.Errorf("%s: gap on %s is not marked in its reason", op.Name, e.Surface)
			}
			if !e.Gap && strings.HasPrefix(e.Reason, "GAP:") {
				t.Errorf("%s: %s reason reads as a gap but is not flagged", op.Name, e.Surface)
			}
		}
	}
	if len(capability.Gaps()) > len(capability.Exemptions()) {
		t.Fatal("gaps outnumber the exemptions they are drawn from")
	}
}

func TestLookupByMethod(t *testing.T) {
	t.Parallel()
	op, ok := capability.ByMethod("CreateTask")
	if !ok || op.Name != "task.create" {
		t.Fatalf("ByMethod(CreateTask) = %q, %v", op.Name, ok)
	}
	if _, ok := capability.ByMethod("NoSuchMethod"); ok {
		t.Fatal("ByMethod resolved a method the service does not declare")
	}
	if op.Binds(capability.Surface("carrier pigeon")) {
		t.Fatal("an unknown surface reported a binding")
	}
	if _, ok := op.ExemptionFor(capability.SurfaceWeb); ok {
		t.Fatal("task.create reported a web exemption")
	}
}

func TestEveryCLIBindingResolvesAgainstTheCommandTree(t *testing.T) {
	t.Parallel()
	for _, op := range capability.Operations() {
		if op.CLI == "" {
			continue
		}
		if code, usage := runCLI(t, op.CLI); code != core.ExitOK || !strings.Contains(usage, op.CLI) {
			t.Errorf("%s: cli binding %q is not a command (exit %d)", op.Name, op.CLI, code)
		}
	}
	for _, invented := range []string{"tix no-such-command", "tix task append"} {
		if code, usage := runCLI(t, invented); code == core.ExitOK && strings.Contains(usage, invented) {
			t.Fatalf("invented command %q resolved against the command tree", invented)
		}
	}
}

// runCLI asks the real command tree for a command's help, which cobra answers
// from the nearest command it can resolve, so the usage line has to name the
// whole path for the command to exist.
func runCLI(t *testing.T, path string) (int, string) {
	t.Helper()
	fields := strings.Fields(path)[1:]
	args := make([]string, 0, len(fields)+1)
	args = append(append(args, fields...), "--help")
	var out, errw strings.Builder
	code := cmd.Run(args, strings.NewReader(""), &out, &errw, []string{}, t.TempDir())
	return code, out.String()
}

func TestEveryHTTPBindingResolvesAgainstTheServedMux(t *testing.T) {
	t.Parallel()
	router := newRouter(t)
	for _, op := range capability.Operations() {
		if op.HTTP.Zero() {
			continue
		}
		status := probe(router, op.HTTP.Method, concretePath(op.HTTP.Path()))
		switch status {
		case http.StatusNotFound:
			t.Errorf("%s: http binding %s %s is served by no route", op.Name, op.HTTP.Method, op.HTTP.Pattern)
		case http.StatusMethodNotAllowed:
			t.Errorf("%s: http binding %s %s is served under another method",
				op.Name, op.HTTP.Method, op.HTTP.Pattern)
		}
	}
	if status := probe(router, http.MethodGet, "/api/v1/nowhere"); status != http.StatusNotFound {
		t.Fatalf("an unregistered path answered %d, so routing is not being checked", status)
	}
}

// TestNoTwoOperationsShareOneAPIAddress is the guard the registry lacked while
// project.archive and project.delete both claimed DELETE on a project. One
// address for two operations means the registry cannot say which of them a
// reader reaches, and the branch a caller gets by default there is the
// destructive one, so the collision has to fail the build rather than read as
// two honest entries.
func TestNoTwoOperationsShareOneAPIAddress(t *testing.T) {
	t.Parallel()
	owner := map[string]string{}
	for _, op := range capability.Operations() {
		if op.HTTP.Zero() {
			continue
		}
		addr := op.HTTP.Address()
		if first, taken := owner[addr]; taken {
			t.Errorf("%s and %s are both declared at %s; one of them is unreachable",
				first, op.Name, addr)
			continue
		}
		owner[addr] = op.Name
	}
	archive, _ := capability.ByMethod("ArchiveProject")
	remove, _ := capability.ByMethod("DeleteProject")
	if archive.HTTP.Address() == remove.HTTP.Address() {
		t.Fatalf("archiving and deleting a project share %s again", archive.HTTP.Address())
	}
	if archive.HTTP.Query == "" {
		t.Fatal("archiving a project names no query discriminator, so it is the delete route")
	}
}

// newRouter builds the real router over a service that is never reached, so a
// request reports only whether it was routed.
func newRouter(t *testing.T) *httpapi.Router {
	t.Helper()
	actor := &core.Actor{ID: "u1", TenantID: "t1", Kind: core.ActorUser, Scopes: core.AllScopes}
	router, err := httpapi.New(httpapi.Config{
		Service:         stubService{},
		Authenticator:   auth.NewStaticAuthenticator(actor),
		Resolver:        stubResolver{},
		DefaultTenantID: "t1",
		EventHandler:    okHandler(),
	})
	if err != nil {
		t.Fatalf("building router: %v", err)
	}
	return router
}

// okHandler stands in for the WebSocket handler, which the router registers
// only when one is supplied.
func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
}

// probe reports the status the handler answers a request with.
func probe(handler http.Handler, method, path string) int {
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec.Code
}

// concretePath fills a pattern's wildcards with usable values.
func concretePath(pattern string) string {
	r := strings.NewReplacer(
		"{ref}", "infra-1",
		"{dep}", "infra-2",
		"{key}", "infra",
		"{id}", "abc",
		"{name}", "urgent",
		"{hostname}", "acme.example",
		"{actorID}", "u1",
		"{file}", "feed.ics",
	)
	return r.Replace(pattern)
}

// stubService satisfies the contract without implementing it; every call
// panics, and the router recovers a panic as an internal error.
type stubService struct{ core.Service }

// PreviewInvite and AcceptInvite answer for the two public browser routes that
// reach the service with no session behind them: the invite page has to call
// one before it can draw anything.
func (stubService) PreviewInvite(context.Context, string) (*core.InvitePreview, error) {
	return nil, core.Invalid("no invite")
}

// SessionPolicy answers for the sign-in screen, the third public route that
// asks the service something before anybody signed in.
func (stubService) SessionPolicy(context.Context) (*core.SessionPolicy, error) {
	return nil, core.Invalid("no policy")
}

// SignInOptions answers for the same screen, which offers the tenant's
// providers beside the password form.
func (stubService) SignInOptions(context.Context) (*core.SignInOptions, error) {
	return nil, core.Invalid("no options")
}

// BeginSSOLogin and CompleteSSOLogin answer for the two public routes a
// single sign-on passes through.
func (stubService) BeginSSOLogin(context.Context, core.BeginSSOInput) (*core.SSOBegin, error) {
	return nil, core.Invalid("no provider")
}

func (stubService) CompleteSSOLogin(context.Context, core.CompleteSSOInput) (*core.LoginResult, error) {
	return nil, core.Unauthenticated("no flow")
}

func (stubService) ExchangeSSOCode(context.Context, core.SSOExchangeInput) (*core.LoginResult, error) {
	return nil, core.Unauthenticated("invalid credentials")
}

// SAMLMetadata answers for the public metadata address a SAML IdP imports.
func (stubService) SAMLMetadata(context.Context, core.SAMLMetadataInput) (*core.SAMLMetadata, error) {
	return nil, core.Invalid("no saml provider")
}

func (stubService) AcceptInvite(context.Context, string, core.AcceptInviteInput) (*core.LoginResult, error) {
	return nil, core.Invalid("no invite")
}

// stubResolver serves no host, which leaves the configured default tenant.
type stubResolver struct{}

func (stubResolver) ResolveDomain(context.Context, string) (*core.Tenant, error) {
	return nil, core.NotFound("no tenant serves this host")
}

func TestEveryWebBindingResolvesAgainstTheBrowserRoutes(t *testing.T) {
	t.Parallel()
	declared := map[string][]string{}
	for _, b := range web.Bindings() {
		key := b.Method + " " + b.Pattern
		declared[key] = append(declared[key], b.Services...)
		if b.Template != "" && !web.HasTemplate(b.Template) {
			t.Errorf("web route %q names missing template %q", key, b.Template)
		}
	}

	handler := web.Handler(stubService{})
	for _, op := range capability.Operations() {
		if op.Web.Zero() {
			continue
		}
		key := op.Web.Method + " " + op.Web.Pattern
		services, ok := declared[key]
		if !ok {
			t.Errorf("%s: web binding %q is served by no browser route", op.Name, key)
			continue
		}
		if !contains(services, op.Method) {
			t.Errorf("%s: browser route %q does not expose %q", op.Name, key, op.Method)
		}
		if op.Web.Template != "" && !web.HasTemplate(op.Web.Template) {
			t.Errorf("%s: web binding names missing template %q", op.Name, op.Web.Template)
		}
		if status := probe(handler, op.Web.Method, concretePath(op.Web.Pattern)); status == http.StatusNotFound {
			t.Errorf("%s: web binding %q is served by no route", op.Name, key)
		}
	}
	// The browser mux serves "GET /" as the root screen, so only a method it
	// registers for no pattern proves an unbound path is not dispatched.
	if status := probe(handler, http.MethodPost, "/nowhere-at-all"); status < http.StatusBadRequest {
		t.Fatalf("an unregistered browser path answered %d, so routing is not being checked", status)
	}
	if web.HasTemplate("absent.html") {
		t.Fatal("a template that is not embedded reported as present")
	}
}

func TestWebExemptionsAgreeWithTheBrowserInterface(t *testing.T) {
	t.Parallel()
	absent := map[string]bool{}
	for _, e := range web.Exemptions() {
		absent[e.Service] = true
	}
	for _, op := range capability.Operations() {
		_, exempted := op.ExemptionFor(capability.SurfaceWeb)
		if exempted != absent[op.Method] {
			t.Errorf("%s: capability exempts it from the web %v, internal/web %v",
				op.Name, exempted, absent[op.Method])
		}
	}
}

// contains reports whether a slice holds a value.
func contains(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

// tuiViews are the screens the terminal interface offers. A TUI binding must
// name one of them, so the registry cannot claim an operation is reachable
// from a view that does not exist.
var tuiViews = map[string]bool{
	"projects": true, "board": true, "detail": true, "activity": true, "tenant": true,
	"stats": true, "project": true, "history": true, "inbox": true, "people": true,
	"integrations": true, "server": true, "globaladmin": true, "account": true, "transfer": true,
}

// TestEveryTUIViewCarriesAnOperation is the other half of the previous guard.
// A view the registry names but binds nothing to is a screen with no declared
// capability, and a view with capability but no attribution was how the
// activity screen shipped unrecorded.
func TestEveryTUIViewCarriesAnOperation(t *testing.T) {
	t.Parallel()
	bound := map[string]bool{}
	for _, view := range capability.TUIViews() {
		bound[view] = true
	}
	for view := range tuiViews {
		if !bound[view] {
			t.Errorf("the interface has a %q view and the registry binds nothing to it", view)
		}
	}
	for view := range bound {
		if !tuiViews[view] {
			t.Errorf("the registry binds an operation to view %q, which the interface does not have", view)
		}
	}
}

// TestEveryTUIViewHasAReadToOfferIt guards the gating rule: a view is offered
// when the reader may perform one of its reads, or, for a view binding no read,
// one of its scoped operations. A view with neither would be permanently hidden
// from everyone, which is a navigation the reader can never reach rather than
// one the policy refused.
func TestEveryTUIViewHasAReadToOfferIt(t *testing.T) {
	t.Parallel()
	reads, scoped := map[string]int{}, map[string]int{}
	for _, op := range capability.Operations() {
		if op.TUI != "" && op.Reads() {
			reads[op.TUI]++
		}
		if op.TUI != "" && op.Scope != "" {
			scoped[op.TUI]++
		}
	}
	for _, view := range capability.TUIViews() {
		if reads[view] == 0 && scoped[view] == 0 {
			t.Errorf("view %q binds no read and no scoped operation, so no reader can ever be offered it", view)
		}
	}
}

func TestEveryTUIBindingNamesAKnownView(t *testing.T) {
	t.Parallel()
	for _, op := range capability.Operations() {
		if op.TUI == "" {
			continue
		}
		if !tuiViews[op.TUI] {
			t.Errorf("%s: tui binding names view %q, which the interface does not have", op.Name, op.TUI)
		}
	}
}

// TestTheOperationsAPersonWorksWithDailyReachTheTUI names the work a person
// does on a board by hand. These are the operations the terminal interface
// exists for, so a gap in one of them is a defect rather than a backlog item.
func TestTheOperationsAPersonWorksWithDailyReachTheTUI(t *testing.T) {
	t.Parallel()
	daily := []string{
		"ListProjects", "CreateProject",
		"ListTasks", "GetTask", "CreateTask", "UpdateTask", "TransitionTask",
		"AddComment", "ListComments", "AddTag", "RemoveTag",
		"AddDependency", "ListDependencies",
		"ClaimTask", "ClaimNext", "RenewLease", "ReleaseLease",
		"Subscribe", "TaskTree", "ListFieldDefs", "ListArtifacts", "ListWorkflows",
		"ListAudit", "ListActors", "PutArtifact", "RestoreTask",
	}
	for _, method := range daily {
		op, ok := capability.ByMethod(method)
		if !ok {
			t.Errorf("%s is not in the registry", method)
			continue
		}
		if !op.Binds(capability.SurfaceTUI) {
			t.Errorf("%s: %s is daily work and has no tui binding", op.Name, method)
		}
	}
}

// recordedCLIGaps are the operations with no command, named rather than
// counted so that one more cannot arrive unnoticed and so that deleting one
// from here without writing the command fails rather than passes.
//
// It is empty, which is the line this test holds. The second factor opened it
// once, when the service, the policy and the API landed ahead of the commands;
// `tix user totp` and the prompt in `tix login` closed all six again.
var recordedCLIGaps = map[string]bool{}

// TestNoCLIGapRemains holds the line at no command missing, and on the empty
// list above not quietly growing an entry.
func TestNoCLIGapRemains(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, absence := range capability.Gaps() {
		if absence.Surface != capability.SurfaceCLI {
			continue
		}
		if !recordedCLIGaps[absence.Method] {
			t.Errorf("%s: the cli gap on %s is back", absence.Method, absence.Surface)
		}
		seen[absence.Method] = true
	}
	for method := range recordedCLIGaps {
		if !seen[method] {
			t.Errorf("%s: the cli gap is recorded and gone; drop it from recordedCLIGaps", method)
		}
	}
}

// TestGapsStandWhereTheyAreRecorded states where parity actually stands, so
// the number cannot grow quietly and cannot be mistaken for zero. The browser
// count is none: it came down from two when the settings screen's Profile
// section bound WhoAmI and the actor screen bound GetActor, which until then
// were called only for an error and to label an identifier.
//
// It came down from eight when the second factor reached the browser, closing
// the six it had been recorded against: the status, enrolment and recovery
// codes on the settings screen, removal beside them, and the administrative
// clear on the user list.
//
// The terminal count came down from 58 when the confirmation and the form landed
// with the five operations that needed them: task.delete, dependency.remove,
// tag.list, comment.edit and comment.delete.
//
// It came down from 53 with the project screen, which closed seven: project.show,
// project.update, project.archive, project.delete, workflow.get, field.put and
// field.delete. Two more left the count without a binding, because a terminal
// cannot serve them rather than has not yet: workflow.put edits a state machine,
// and workflow.delete would only ever be offered where the service refuses it.
//
// It came down from 44 with the four remaining pieces of daily work: audit.list
// on a history view of its own, artifact.put on a prompt and a form, task.restore
// on the deleted cards the board's own is:deleted filter reveals, and actor.list
// behind the assignee picker that replaced a prompt for an actor identifier.
//
// It came down from 40 when the tenant screen stopped being a statement of which
// tenant a session was pinned to and became the administration view for it,
// closing nine: tenant.show, tenant.list, tenant.update, domain.add, domain.list,
// domain.remove, member.add, member.list and member.remove. tenant.create and
// tenant.delete stay recorded, because a session pinned to one tenant is neither
// where another is made nor where the one in use is destroyed.
//
// It came down from 44 with the people screen, which closed ten: user.list,
// user.show, user.create, user.update, user.delete, invite.create, invite.list,
// invite.reissue, invite.revoke and totp.clear.
//
// It came down from 34 with the integrations view, which closed twelve: the
// five webhook operations, the four external sync operations and the three
// retention operations, each on a tab its own scope gates.
//
// It came down from 22 with the server and global admin views: status.read,
// connection.list and connection.end on the server view, and tenant.create and
// tenant.delete on the global admin view, since every global admin operation
// names the tenant it acts on and the pin was never what stood in the way.
//
// It came down from 17 with the account view, which closed eleven: token.create,
// token.list, token.revoke, sshkey.enrol, sshkey.list, sshkey.revoke,
// totp.status, totp.enrol, totp.confirm, totp.codes and totp.remove. The same
// view took account.log off the absences, which was never a gap.
//
// It came down from 6 to none with the transfer view, which binds the six
// import and export operations: task.export, task.import, bundle.export,
// bundle.import, snapshot.export and snapshot.import.
//
// Both stood at one for a change while access.explain had its API and command
// line and waited for its browser screen.
//
// The browser stands at eight while the instance sign-in providers have their
// API and command line and wait for the screens of the follow-up change.
func TestGapsStandWhereTheyAreRecorded(t *testing.T) {
	t.Parallel()
	want := map[capability.Surface]int{
		capability.SurfaceTUI: 0,
		capability.SurfaceWeb: 8,
		capability.SurfaceCLI: len(recordedCLIGaps),
	}
	got := map[capability.Surface]int{}
	for _, absence := range capability.Gaps() {
		got[absence.Surface]++
	}
	for surface, count := range got {
		if _, expected := want[surface]; !expected {
			t.Errorf("%d unexpected gaps on %s", count, surface)
		}
	}
	for surface, expected := range want {
		switch {
		case got[surface] > expected:
			t.Errorf("%s gaps grew to %d, from %d", surface, got[surface], expected)
		case got[surface] < expected:
			t.Errorf("%s gaps fell to %d from %d; lower the constant so the gate keeps holding",
				surface, got[surface], expected)
		}
	}
}

// recordedShortfalls are the bindings that exist and reach less far than the
// same operation reaches elsewhere. Naming them rather than counting them is
// what stops one being deleted along with the surface behaviour it described,
// which a count of "more than none" would not notice.
var recordedShortfalls = map[string][]capability.Surface{
	"PutArtifact":           {capability.SurfaceTUI},
	"ApplyWorkflowTemplate": {capability.SurfaceTUI},
	// Over SSH the transfer view names the ssh command instead of a path.
	"ExportTo":     {capability.SurfaceTUI},
	"ImportFrom":   {capability.SurfaceTUI},
	"ExportTasks":  {capability.SurfaceTUI},
	"ImportTasks":  {capability.SurfaceTUI},
	"ExportBundle": {capability.SurfaceTUI},
	"ImportBundle": {capability.SurfaceTUI},
	"AddDomain":    {capability.SurfaceTUI},
	"DeleteTenant": {capability.SurfaceTUI},
	"ListTokens":   {capability.SurfaceTUI},
	// The account view pairs the reader's own sign-in; a token pairing takes
	// scopes, which the cli, the api and the browser's actor screen choose.
	"CreatePairing": {capability.SurfaceTUI},
	"ListSSHKeys":   {capability.SurfaceTUI},
	"RenameActor":   {capability.SurfaceTUI},
}

// TestEveryLimitationIsJustified keeps the recorded shortfalls attributable,
// and keeps each of them recorded.
func TestEveryLimitationIsJustified(t *testing.T) {
	t.Parallel()
	held := map[string][]capability.Surface{}
	for _, s := range capability.Limitations() {
		held[s.Method] = append(held[s.Method], s.Surface)
	}
	for method, surfaces := range recordedShortfalls {
		got, ok := held[method]
		if !ok {
			t.Errorf("%s no longer records that its binding reaches less far", method)
			continue
		}
		for _, surface := range surfaces {
			if !slices.Contains(got, surface) {
				t.Errorf("%s no longer records that its %s binding reaches less far", method, surface)
			}
		}
		for _, surface := range got {
			if !slices.Contains(surfaces, surface) {
				t.Errorf("%s records a shortfall on %s nobody reviewed", method, surface)
			}
		}
	}
	for method := range held {
		if _, expected := recordedShortfalls[method]; !expected {
			t.Errorf("%s records a shortfall nobody reviewed", method)
		}
	}
	for _, s := range capability.Limitations() {
		op, ok := capability.ByMethod(s.Method)
		if !ok {
			t.Errorf("a limitation names %q, which the registry does not declare", s.Method)
			continue
		}
		if _, found := op.LimitationFor(s.Surface); !found {
			t.Errorf("%s: the %s limitation is not readable back off the operation",
				op.Name, s.Surface)
		}
	}
}
