package api

import (
	"net/http"

	"github.com/taskflow/backend/internal/httpx"
	"github.com/taskflow/backend/internal/middleware"
)

func (s *Server) ListUsers(w http.ResponseWriter, r *http.Request) {
	_, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	list, err := s.Store.ListUsers(r.Context(), 200)
	if err != nil {
		s.Log.Error("list users", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"users": list})
}
