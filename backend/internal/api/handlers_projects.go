package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/taskflow/backend/internal/httpx"
	"github.com/taskflow/backend/internal/middleware"
	"github.com/taskflow/backend/internal/models"
	"github.com/taskflow/backend/internal/store"
)

func (s *Server) CreateProject(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserIDFromContext(r.Context())
	var body struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	fields := map[string]string{}
	if strings.TrimSpace(body.Name) == "" {
		fields["name"] = "is required"
	}
	if len(fields) > 0 {
		httpx.WriteValidation(w, fields)
		return
	}
	p, err := s.Store.CreateProject(r.Context(), uid, strings.TrimSpace(body.Name), body.Description)
	if err != nil {
		s.Log.Error("create project", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, p)
}

func (s *Server) GetProject(w http.ResponseWriter, r *http.Request) {
	pid, ok := parseUUIDParam(w, "id", chi.URLParam(r, "id"))
	if !ok {
		return
	}
	uid, _ := middleware.UserIDFromContext(r.Context())
	access, err := s.Store.UserHasProjectAccess(r.Context(), uid, pid)
	if err != nil {
		s.Log.Error("access", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !access {
		httpx.WriteNotFound(w)
		return
	}
	p, err := s.Store.GetProject(r.Context(), pid)
	if writeStoreErr(w, err) {
		return
	}
	if err != nil {
		s.Log.Error("get project", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	tasks, _, err := s.Store.ListTasks(r.Context(), pid, nil, nil, 0, 0)
	if err != nil {
		s.Log.Error("list tasks", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, models.ProjectDetail{Project: *p, Tasks: tasks})
}

func (s *Server) UpdateProject(w http.ResponseWriter, r *http.Request) {
	pid, ok := parseUUIDParam(w, "id", chi.URLParam(r, "id"))
	if !ok {
		return
	}
	uid, _ := middleware.UserIDFromContext(r.Context())
	owner, err := s.Store.GetProjectOwner(r.Context(), pid)
	if writeStoreErr(w, err) {
		return
	}
	if err != nil {
		s.Log.Error("owner", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if owner != uid {
		httpx.WriteError(w, http.StatusForbidden, "forbidden")
		return
	}
	var raw map[string]json.RawMessage
	if !decodeJSON(w, r, &raw) {
		return
	}
	var name *string
	var desc *string
	var clearDesc bool
	if v, ok := raw["name"]; ok {
		present, isNull, val, err := optionalStringFromRaw(v)
		if err != nil || isNull {
			httpx.WriteValidation(w, map[string]string{"name": "is invalid"})
			return
		}
		if !present {
			httpx.WriteValidation(w, map[string]string{"name": "is invalid"})
			return
		}
		if strings.TrimSpace(val) == "" {
			httpx.WriteValidation(w, map[string]string{"name": "is required"})
			return
		}
		t := strings.TrimSpace(val)
		name = &t
	}
	if v, ok := raw["description"]; ok {
		present, isNull, val, err := optionalStringFromRaw(v)
		if err != nil {
			httpx.WriteValidation(w, map[string]string{"description": "is invalid"})
			return
		}
		if isNull {
			clearDesc = true
		} else if present {
			desc = &val
		}
	}
	if name == nil && !clearDesc && desc == nil {
		httpx.WriteValidation(w, map[string]string{"body": "no fields to update"})
		return
	}
	out, err := s.Store.UpdateProject(r.Context(), pid, store.ProjectPatch{
		Name:             name,
		Description:      desc,
		ClearDescription: clearDesc,
	})
	if writeStoreErr(w, err) {
		return
	}
	if err != nil {
		s.Log.Error("update project", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (s *Server) DeleteProject(w http.ResponseWriter, r *http.Request) {
	pid, ok := parseUUIDParam(w, "id", chi.URLParam(r, "id"))
	if !ok {
		return
	}
	uid, _ := middleware.UserIDFromContext(r.Context())
	owner, err := s.Store.GetProjectOwner(r.Context(), pid)
	if writeStoreErr(w, err) {
		return
	}
	if err != nil {
		s.Log.Error("owner", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if owner != uid {
		httpx.WriteError(w, http.StatusForbidden, "forbidden")
		return
	}
	if err := s.Store.DeleteProject(r.Context(), pid); writeStoreErr(w, err) {
		return
	} else if err != nil {
		s.Log.Error("delete project", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) ListTasks(w http.ResponseWriter, r *http.Request) {
	pid, ok := parseUUIDParam(w, "id", chi.URLParam(r, "id"))
	if !ok {
		return
	}
	uid, _ := middleware.UserIDFromContext(r.Context())
	access, err := s.Store.UserHasProjectAccess(r.Context(), uid, pid)
	if err != nil {
		s.Log.Error("access", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !access {
		httpx.WriteNotFound(w)
		return
	}
	var st *models.TaskStatus
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" {
		switch v {
		case "todo", "in_progress", "done":
			x := models.TaskStatus(v)
			st = &x
		default:
			httpx.WriteValidation(w, map[string]string{"status": "is invalid"})
			return
		}
	}
	var assignee *uuid.UUID
	if v := strings.TrimSpace(r.URL.Query().Get("assignee")); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			httpx.WriteValidation(w, map[string]string{"assignee": "is invalid"})
			return
		}
		assignee = &id
	}
	limit, offset, paged := parsePagination(r)
	if !paged {
		limit = 0
		offset = 0
	}
	list, total, err := s.Store.ListTasks(r.Context(), pid, st, assignee, limit, offset)
	if err != nil {
		s.Log.Error("list tasks", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if paged {
		w.Header().Set("X-Total-Count", strconv.Itoa(total))
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"tasks": list})
}

func (s *Server) ProjectStats(w http.ResponseWriter, r *http.Request) {
	pid, ok := parseUUIDParam(w, "id", chi.URLParam(r, "id"))
	if !ok {
		return
	}
	uid, _ := middleware.UserIDFromContext(r.Context())
	access, err := s.Store.UserHasProjectAccess(r.Context(), uid, pid)
	if err != nil {
		s.Log.Error("access", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !access {
		httpx.WriteNotFound(w)
		return
	}
	st, err := s.Store.ProjectStats(r.Context(), pid)
	if err != nil {
		s.Log.Error("stats", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, st)
}
