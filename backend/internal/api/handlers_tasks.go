package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/taskflow/backend/internal/httpx"
	"github.com/taskflow/backend/internal/middleware"
	"github.com/taskflow/backend/internal/models"
	"github.com/taskflow/backend/internal/store"
)

func (s *Server) CreateTask(w http.ResponseWriter, r *http.Request) {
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
	var body struct {
		Title       string     `json:"title"`
		Description *string    `json:"description"`
		Status      string     `json:"status"`
		Priority    string     `json:"priority"`
		AssigneeID  *uuid.UUID `json:"assignee_id"`
		DueDate     *string    `json:"due_date"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	fields := map[string]string{}
	if strings.TrimSpace(body.Title) == "" {
		fields["title"] = "is required"
	}
	st := models.TaskStatus(body.Status)
	if body.Status != "" {
		switch st {
		case models.TaskTodo, models.TaskInProgress, models.TaskDone:
		default:
			fields["status"] = "is invalid"
		}
	} else {
		st = models.TaskTodo
	}
	pr := models.TaskPriority(body.Priority)
	if body.Priority != "" {
		switch pr {
		case models.PriorityLow, models.PriorityMedium, models.PriorityHigh:
		default:
			fields["priority"] = "is invalid"
		}
	} else {
		pr = models.PriorityMedium
	}
	if body.AssigneeID != nil {
		ex, err := s.Store.UserExists(r.Context(), *body.AssigneeID)
		if err != nil {
			s.Log.Error("user exists", "err", err)
			httpx.WriteError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if !ex {
			fields["assignee_id"] = "user not found"
		}
	}
	if len(fields) > 0 {
		httpx.WriteValidation(w, fields)
		return
	}
	t, err := s.Store.CreateTask(r.Context(), uid, pid, strings.TrimSpace(body.Title), body.Description, st, pr, body.AssigneeID, body.DueDate)
	if err != nil {
		if isFKViolation(err) {
			httpx.WriteValidation(w, map[string]string{"assignee_id": "user not found"})
			return
		}
		s.Log.Error("create task", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, t)
}

func (s *Server) UpdateTask(w http.ResponseWriter, r *http.Request) {
	tid, ok := parseUUIDParam(w, "id", chi.URLParam(r, "id"))
	if !ok {
		return
	}
	uid, _ := middleware.UserIDFromContext(r.Context())
	task, err := s.Store.GetTask(r.Context(), tid)
	if writeStoreErr(w, err) {
		return
	}
	if err != nil {
		s.Log.Error("get task", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	owner, err := s.Store.GetProjectOwner(r.Context(), task.ProjectID)
	if err != nil {
		s.Log.Error("owner", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	can := owner == uid || (task.AssigneeID != nil && *task.AssigneeID == uid) || task.CreatorID == uid
	if !can {
		httpx.WriteError(w, http.StatusForbidden, "forbidden")
		return
	}
	var raw map[string]json.RawMessage
	if !decodeJSON(w, r, &raw) {
		return
	}
	patch := store.TaskPatch{}
	if v, ok := raw["title"]; ok {
		present, isNull, val, err := optionalStringFromRaw(v)
		if err != nil || isNull || !present || strings.TrimSpace(val) == "" {
			httpx.WriteValidation(w, map[string]string{"title": "is invalid"})
			return
		}
		t := strings.TrimSpace(val)
		patch.Title = &t
	}
	if v, ok := raw["description"]; ok {
		present, isNull, val, err := optionalStringFromRaw(v)
		if err != nil {
			httpx.WriteValidation(w, map[string]string{"description": "is invalid"})
			return
		}
		if isNull {
			patch.ClearDescription = true
		} else if present {
			patch.Description = &val
		}
	}
	if v, ok := raw["status"]; ok {
		present, isNull, val, err := optionalStringFromRaw(v)
		if err != nil || isNull || !present {
			httpx.WriteValidation(w, map[string]string{"status": "is invalid"})
			return
		}
		st := models.TaskStatus(val)
		switch st {
		case models.TaskTodo, models.TaskInProgress, models.TaskDone:
			patch.Status = &st
		default:
			httpx.WriteValidation(w, map[string]string{"status": "is invalid"})
			return
		}
	}
	if v, ok := raw["priority"]; ok {
		present, isNull, val, err := optionalStringFromRaw(v)
		if err != nil || isNull || !present {
			httpx.WriteValidation(w, map[string]string{"priority": "is invalid"})
			return
		}
		pr := models.TaskPriority(val)
		switch pr {
		case models.PriorityLow, models.PriorityMedium, models.PriorityHigh:
			patch.Priority = &pr
		default:
			httpx.WriteValidation(w, map[string]string{"priority": "is invalid"})
			return
		}
	}
	if v, ok := raw["assignee_id"]; ok {
		if string(v) == "null" {
			patch.ClearAssignee = true
		} else {
			var aid uuid.UUID
			if err := json.Unmarshal(v, &aid); err != nil {
				httpx.WriteValidation(w, map[string]string{"assignee_id": "is invalid"})
				return
			}
			ex, err := s.Store.UserExists(r.Context(), aid)
			if err != nil {
				s.Log.Error("user exists", "err", err)
				httpx.WriteError(w, http.StatusInternalServerError, "internal error")
				return
			}
			if !ex {
				httpx.WriteValidation(w, map[string]string{"assignee_id": "user not found"})
				return
			}
			patch.AssigneeID = &aid
		}
	}
	if v, ok := raw["due_date"]; ok {
		present, isNull, val, err := optionalStringFromRaw(v)
		if err != nil {
			httpx.WriteValidation(w, map[string]string{"due_date": "is invalid"})
			return
		}
		if isNull {
			patch.ClearDueDate = true
		} else if present {
			patch.DueDate = &val
		}
	}
	if patch.Title == nil && !patch.ClearDescription && patch.Description == nil && patch.Status == nil && patch.Priority == nil &&
		!patch.ClearAssignee && patch.AssigneeID == nil && !patch.ClearDueDate && patch.DueDate == nil {
		httpx.WriteValidation(w, map[string]string{"body": "no fields to update"})
		return
	}
	out, err := s.Store.UpdateTask(r.Context(), tid, patch)
	if err != nil {
		if isFKViolation(err) {
			httpx.WriteValidation(w, map[string]string{"assignee_id": "user not found"})
			return
		}
		s.Log.Error("update task", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (s *Server) DeleteTask(w http.ResponseWriter, r *http.Request) {
	tid, ok := parseUUIDParam(w, "id", chi.URLParam(r, "id"))
	if !ok {
		return
	}
	uid, _ := middleware.UserIDFromContext(r.Context())
	task, err := s.Store.GetTask(r.Context(), tid)
	if writeStoreErr(w, err) {
		return
	}
	if err != nil {
		s.Log.Error("get task", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	owner, err := s.Store.GetProjectOwner(r.Context(), task.ProjectID)
	if err != nil {
		s.Log.Error("owner", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if owner != uid && task.CreatorID != uid {
		httpx.WriteError(w, http.StatusForbidden, "forbidden")
		return
	}
	if err := s.Store.DeleteTask(r.Context(), tid); writeStoreErr(w, err) {
		return
	} else if err != nil {
		s.Log.Error("delete task", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
