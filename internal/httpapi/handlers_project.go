// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi

import (
	"net/http"
	"strconv"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/wire"
)

// registerProjectRoutes binds projects, their field definitions and workflows.
func (rt *Router) registerProjectRoutes() {
	rt.mux.HandleFunc("GET "+wire.RouteProjects, rt.handleListProjects)
	rt.mux.HandleFunc("POST "+wire.RouteProjects, rt.handleCreateProject)
	rt.mux.HandleFunc("GET "+wire.RouteProject, rt.handleGetProject)
	rt.mux.HandleFunc("PATCH "+wire.RouteProject, rt.handleUpdateProject)
	rt.mux.HandleFunc("DELETE "+wire.RouteProject, rt.handleDeleteProject)
	rt.mux.HandleFunc("GET "+wire.RouteProjectIcon, rt.handleGetProjectIcon)
	rt.mux.HandleFunc("GET "+wire.RouteProjectDeletion, rt.handlePlanProjectDeletion)
	rt.mux.HandleFunc("GET "+wire.RouteStarredProjects, rt.handleListStarredProjects)
	rt.mux.HandleFunc("PUT "+wire.RouteProjectStar, rt.handleStarProject)
	rt.mux.HandleFunc("DELETE "+wire.RouteProjectStar, rt.handleUnstarProject)
	rt.mux.HandleFunc("GET "+wire.RouteProjectAccess, rt.handleGetProjectAccess)
	rt.mux.HandleFunc("PUT "+wire.RouteProjectRestriction, rt.handleSetProjectRestricted)
	rt.mux.HandleFunc("PUT "+wire.RouteProjectGrants, rt.handlePutProjectGrant)
	rt.mux.HandleFunc("DELETE "+wire.RouteProjectGrant, rt.handleRemoveProjectGrant)

	rt.mux.HandleFunc("GET "+wire.RouteProjectFields, rt.handleListFieldDefs)
	rt.mux.HandleFunc("PUT "+wire.RouteProjectFields, rt.handlePutFieldDef)
	rt.mux.HandleFunc("DELETE "+wire.RouteProjectField, rt.handleDeleteFieldDef)

	rt.mux.HandleFunc("GET "+wire.RouteWorkflows, rt.handleListWorkflows)
	rt.mux.HandleFunc("PUT "+wire.RouteWorkflows, rt.handlePutWorkflow)
	rt.mux.HandleFunc("GET "+wire.RouteWorkflow, rt.handleGetWorkflow)
	rt.mux.HandleFunc("PUT "+wire.RouteWorkflow, rt.handlePutWorkflowByKey)
	rt.mux.HandleFunc("DELETE "+wire.RouteWorkflow, rt.handleDeleteWorkflow)
	rt.mux.HandleFunc("GET "+wire.RouteWorkflowTemplates, rt.handleListWorkflowTemplates)
	rt.mux.HandleFunc("POST "+wire.RouteWorkflowTemplateApply, rt.handleApplyWorkflowTemplate)
}

// handleListProjects returns a page of projects.
func (rt *Router) handleListProjects(w http.ResponseWriter, r *http.Request) {
	page, err := pageFrom(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	f := core.ProjectFilter{
		Keys:            r.URL.Query()["key"],
		IncludeArchived: boolParam(r, "include_archived"),
		Page:            page,
	}
	projects, next, err := rt.cfg.Service.ListProjects(r.Context(), f)
	if err != nil {
		WriteError(w, err)
		return
	}
	writeList(w, r, projects, next)
}

// handleListStarredProjects returns the projects the caller starred.
func (rt *Router) handleListStarredProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := rt.cfg.Service.ListStarredProjects(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}
	writeList(w, r, projects, "")
}

// handleStarProject sets the caller's own star on a project.
func (rt *Router) handleStarProject(w http.ResponseWriter, r *http.Request) {
	if err := rt.cfg.Service.StarProject(r.Context(), r.PathValue("ref")); err != nil {
		WriteError(w, err)
		return
	}
	writeNoContent(w)
}

// handleUnstarProject clears the caller's own star on a project.
func (rt *Router) handleUnstarProject(w http.ResponseWriter, r *http.Request) {
	if err := rt.cfg.Service.UnstarProject(r.Context(), r.PathValue("ref")); err != nil {
		WriteError(w, err)
		return
	}
	writeNoContent(w)
}

// handleGetProjectAccess returns whether a project is restricted and its grants.
func (rt *Router) handleGetProjectAccess(w http.ResponseWriter, r *http.Request) {
	access, err := rt.cfg.Service.GetProjectAccess(r.Context(), r.PathValue("ref"))
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, access)
}

// handleSetProjectRestricted restricts a project or opens it again.
func (rt *Router) handleSetProjectRestricted(w http.ResponseWriter, r *http.Request) {
	var in core.ProjectRestrictionInput
	if !readJSON(w, r, &in) {
		return
	}
	project, err := rt.cfg.Service.SetProjectRestricted(r.Context(), r.PathValue("ref"), in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, project)
}

// handlePutProjectGrant sets one subject's role in a project.
func (rt *Router) handlePutProjectGrant(w http.ResponseWriter, r *http.Request) {
	var in core.ProjectGrantInput
	if !readJSON(w, r, &in) {
		return
	}
	grant, err := rt.cfg.Service.PutProjectGrant(r.Context(), r.PathValue("ref"), in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, grant)
}

// handleRemoveProjectGrant removes one subject's grant on a project.
func (rt *Router) handleRemoveProjectGrant(w http.ResponseWriter, r *http.Request) {
	if err := rt.cfg.Service.RemoveProjectGrant(r.Context(), r.PathValue("ref"), r.PathValue("subject")); err != nil {
		WriteError(w, err)
		return
	}
	writeNoContent(w)
}

// handleCreateProject creates a project.
func (rt *Router) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	var in core.CreateProjectInput
	if !readJSON(w, r, &in) {
		return
	}
	project, err := rt.cfg.Service.CreateProject(r.Context(), in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, project)
}

// handleGetProject returns one project.
func (rt *Router) handleGetProject(w http.ResponseWriter, r *http.Request) {
	project, err := rt.cfg.Service.GetProject(r.Context(), r.PathValue("ref"))
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, project)
}

// handleGetProjectIcon answers with a project's uploaded icon image, as the
// image itself rather than JSON, so it can be saved or drawn directly.
func (rt *Router) handleGetProjectIcon(w http.ResponseWriter, r *http.Request) {
	img, err := rt.cfg.Service.GetProjectIcon(r.Context(), r.PathValue("ref"))
	if err != nil {
		WriteError(w, err)
		return
	}
	writeIcon(w, r, img.Digest, img.ContentType, img.Data)
}

// writeIcon answers with an icon image, typed and fingerprinted, under a
// sandboxing policy, or 304 when the reader already holds it.
func writeIcon(w http.ResponseWriter, r *http.Request, digest, contentType string, data []byte) {
	etag := wire.IconETag(digest)
	h := w.Header()
	h.Set("ETag", etag)
	h.Set("Cache-Control", "private, no-cache")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", wire.IconPolicy)
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	h.Set(wire.HeaderContentType, contentType)
	h.Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data) // #nosec G705 -- a checked image, served nosniff under a sandboxing CSP
}

// handleUpdateProject changes one project.
func (rt *Router) handleUpdateProject(w http.ResponseWriter, r *http.Request) {
	var in core.UpdateProjectInput
	if !readJSON(w, r, &in) {
		return
	}
	project, err := rt.cfg.Service.UpdateProject(r.Context(), r.PathValue("ref"), in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, project)
}

// handleDeleteProject deletes a project, or archives it when asked to. A
// deletion answers with what happened to the project's tasks.
func (rt *Router) handleDeleteProject(w http.ResponseWriter, r *http.Request) {
	ref := r.PathValue("ref")
	if boolParam(r, "archive") {
		if err := rt.cfg.Service.ArchiveProject(r.Context(), ref); err != nil {
			WriteError(w, err)
			return
		}
		writeNoContent(w)
		return
	}
	done, err := rt.cfg.Service.DeleteProject(r.Context(), ref, deletionInput(r))
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, done)
}

// handlePlanProjectDeletion reports what deleting a project would do.
func (rt *Router) handlePlanProjectDeletion(w http.ResponseWriter, r *http.Request) {
	plan, err := rt.cfg.Service.PlanProjectDeletion(r.Context(), r.PathValue("ref"), deletionInput(r))
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, plan)
}

// deletionInput reads the task choice off a deletion's query string.
func deletionInput(r *http.Request) core.DeleteProjectInput {
	return core.DeleteProjectInput{
		MoveTasksTo: r.URL.Query().Get("move_tasks_to"),
		DeleteTasks: boolParam(r, "delete_tasks"),
	}
}

// handleListFieldDefs returns a project's custom field definitions.
func (rt *Router) handleListFieldDefs(w http.ResponseWriter, r *http.Request) {
	defs, err := rt.cfg.Service.ListFieldDefs(r.Context(), r.PathValue("ref"))
	if err != nil {
		WriteError(w, err)
		return
	}
	writeList(w, r, defs, "")
}

// handlePutFieldDef defines or redefines a custom field.
func (rt *Router) handlePutFieldDef(w http.ResponseWriter, r *http.Request) {
	var in core.FieldDefInput
	if !readJSON(w, r, &in) {
		return
	}
	def, err := rt.cfg.Service.PutFieldDef(r.Context(), r.PathValue("ref"), in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, def)
}

// handleDeleteFieldDef removes a custom field definition.
func (rt *Router) handleDeleteFieldDef(w http.ResponseWriter, r *http.Request) {
	err := rt.cfg.Service.DeleteFieldDef(r.Context(), r.PathValue("ref"), r.PathValue("key"))
	if err != nil {
		WriteError(w, err)
		return
	}
	writeNoContent(w)
}

// handleListWorkflows returns every workflow in the resolved tenant.
func (rt *Router) handleListWorkflows(w http.ResponseWriter, r *http.Request) {
	workflows, err := rt.cfg.Service.ListWorkflows(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}
	writeList(w, r, workflows, "")
}

// handlePutWorkflow defines or redefines a workflow named in the body.
func (rt *Router) handlePutWorkflow(w http.ResponseWriter, r *http.Request) {
	rt.putWorkflow(w, r, "")
}

// handlePutWorkflowByKey defines or redefines the workflow named in the path.
func (rt *Router) handlePutWorkflowByKey(w http.ResponseWriter, r *http.Request) {
	rt.putWorkflow(w, r, r.PathValue("key"))
}

// putWorkflow upserts a workflow, preferring the key from the path.
func (rt *Router) putWorkflow(w http.ResponseWriter, r *http.Request, key string) {
	var in core.WorkflowInput
	if !readJSON(w, r, &in) {
		return
	}
	if key != "" {
		in.Key = key
	}
	workflow, err := rt.cfg.Service.PutWorkflow(r.Context(), in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, workflow)
}

// handleGetWorkflow returns one workflow.
func (rt *Router) handleGetWorkflow(w http.ResponseWriter, r *http.Request) {
	workflow, err := rt.cfg.Service.GetWorkflow(r.Context(), r.PathValue("key"))
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, workflow)
}

// handleDeleteWorkflow removes one workflow.
func (rt *Router) handleDeleteWorkflow(w http.ResponseWriter, r *http.Request) {
	if err := rt.cfg.Service.DeleteWorkflow(r.Context(), r.PathValue("key")); err != nil {
		WriteError(w, err)
		return
	}
	writeNoContent(w)
}

// handleListWorkflowTemplates returns the built-in workflow templates.
func (rt *Router) handleListWorkflowTemplates(w http.ResponseWriter, r *http.Request) {
	templates, err := rt.cfg.Service.ListWorkflowTemplates(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}
	writeList(w, r, templates, "")
}

// handleApplyWorkflowTemplate creates a workflow from the template the path
// names.
func (rt *Router) handleApplyWorkflowTemplate(w http.ResponseWriter, r *http.Request) {
	var in core.ApplyWorkflowTemplateInput
	if !readJSON(w, r, &in) {
		return
	}
	workflow, err := rt.cfg.Service.ApplyWorkflowTemplate(r.Context(), r.PathValue("key"), in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, workflow)
}
