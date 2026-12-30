// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"net/http"
	"net/url"

	"github.com/heliopsy/tix/internal/core"
)

// RouteAccessExplain is the screen explaining whether a subject may act on a
// task or a project, and why.
const RouteAccessExplain = "/access/explain"

// accessRoutes are the explanation screen.
func (h *handler) accessRoutes() []route {
	return []route{get(RouteAccessExplain, "access.html", h.showAccessExplain, "ExplainAccess")}
}

// explainActions are the actions the screen's picker offers, reading first.
var explainActions = []string{"", "update", "transition", "claim", "delete", "level", "comment.write",
	"project.write", "project.grant", "task.create"}

// accessExplainView is what the explanation screen renders: the question as
// asked, and the answer or why there is none.
type accessExplainView struct {
	Subject, Target, Action string
	Actions                 []string
	Result                  *core.AccessExplanation
	// Error is why the question has no answer: an unknown subject or
	// target, one the reader may not see, or a subject they may not explain.
	Error string
}

// BackHref is where the screen leads back to: the task or the subject asked
// about, else the task list.
func (v accessExplainView) BackHref() string {
	switch {
	case v.Result != nil && v.Result.Target.Kind == "task":
		return RouteTasks + "/" + v.Result.Target.Ref
	case v.Result != nil && v.Result.Target.Kind == "project":
		return RouteProjects + "/" + v.Result.Target.Ref
	case v.Subject != "":
		return actorPath(v.Subject)
	}
	return RouteTasks
}

// Refusals counts the factors that refused.
func (v accessExplainView) Refusals() int {
	n := 0
	if v.Result != nil {
		for _, f := range v.Result.Factors {
			if f.Outcome == core.FactorRefuses {
				n++
			}
		}
	}
	return n
}

// showAccessExplain asks the service the question the address carries and
// draws the answer. Without a target it draws only the question.
func (h *handler) showAccessExplain(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	data := accessExplainView{Subject: q.Get("subject"), Target: q.Get("target"), Action: q.Get("action"),
		Actions: explainActions}
	status := http.StatusOK
	if data.Target != "" {
		out, err := h.svc.ExplainAccess(r.Context(), core.AccessExplainInput{Subject: data.Subject,
			Target: data.Target, Action: data.Action})
		switch {
		case err == nil:
			data.Result = out
		case core.IsKind(err, core.KindNotFound), core.IsKind(err, core.KindForbidden),
			core.IsKind(err, core.KindInvalid), core.IsKind(err, core.KindConflict):
			data.Error, status = refusalMessage(err), core.KindOf(err).HTTPStatus()
		default:
			return err
		}
	}
	return h.renderStatus(w, r, status, "access.html", "Why can they see this?", data)
}

// explainHref is the explanation screen asking about a subject and a target,
// either of which may be empty.
func explainHref(subject, target string) string {
	q := url.Values{}
	if subject != "" {
		q.Set("subject", subject)
	}
	if target != "" {
		q.Set("target", target)
	}
	if len(q) == 0 {
		return RouteAccessExplain
	}
	return RouteAccessExplain + "?" + q.Encode()
}

// mayExplain reports whether the actor screen offers explaining the target's
// access: to a tenant admin, to the agent's owner, and to anybody who manages
// a project, who may explain the target there. The service decides each
// explanation; this only decides whether the way in is drawn.
func (h *handler) mayExplain(r *http.Request, reader, target *core.Actor, owns bool) (bool, error) {
	if reader == nil || target == nil || target.Kind == core.ActorSystem {
		return false, nil
	}
	if reader.HasScope(core.ScopeTenantAdmin) || owns {
		return true, nil
	}
	if !reader.HasScope(core.ScopeProjectRead) {
		return false, nil
	}
	projects, _, err := h.svc.ListProjects(r.Context(), core.ProjectFilter{})
	if core.IsKind(err, core.KindForbidden) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	for _, p := range projects {
		if p.YourRole == core.ProjectRoleManager {
			return true, nil
		}
	}
	return false, nil
}
