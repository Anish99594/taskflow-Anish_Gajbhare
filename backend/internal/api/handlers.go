package api

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/taskflow/backend/internal/authjwt"
	"github.com/taskflow/backend/internal/httpx"
	"github.com/taskflow/backend/internal/middleware"
	"github.com/taskflow/backend/internal/store"
)

type Server struct {
	Store     *store.Store
	JWTSecret []byte
	JWTExpiry time.Duration
	Log       *slog.Logger
}

func (s *Server) Register(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	fields := map[string]string{}
	if strings.TrimSpace(body.Name) == "" {
		fields["name"] = "is required"
	}
	email := strings.TrimSpace(body.Email)
	if email == "" {
		fields["email"] = "is required"
	} else if !strings.Contains(email, "@") {
		fields["email"] = "is invalid"
	}
	if body.Password == "" {
		fields["password"] = "is required"
	} else if len(body.Password) < 8 {
		fields["password"] = "must be at least 8 characters"
	}
	if len(fields) > 0 {
		httpx.WriteValidation(w, fields)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), 12)
	if err != nil {
		s.Log.Error("bcrypt", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	u, err := s.Store.CreateUser(r.Context(), body.Name, email, string(hash))
	if err != nil {
		if isUniqueViolation(err) {
			httpx.WriteValidation(w, map[string]string{"email": "already registered"})
			return
		}
		s.Log.Error("create user", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	token, err := authjwt.Sign(s.JWTSecret, u.ID, u.Email, s.JWTExpiry)
	if err != nil {
		s.Log.Error("sign jwt", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{
		"access_token": token,
		"expires_in":   int(s.JWTExpiry.Seconds()),
		"user":         u,
	})
}

func (s *Server) Login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	fields := map[string]string{}
	if strings.TrimSpace(body.Email) == "" {
		fields["email"] = "is required"
	}
	if body.Password == "" {
		fields["password"] = "is required"
	}
	if len(fields) > 0 {
		httpx.WriteValidation(w, fields)
		return
	}
	id, hash, err := s.Store.UserByEmail(r.Context(), body.Email)
	if errors.Is(err, store.ErrNotFound) {
		httpx.WriteError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	if err != nil {
		s.Log.Error("user by email", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(body.Password)) != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	u, err := s.Store.UserByID(r.Context(), id)
	if err != nil {
		s.Log.Error("user by id", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	token, err := authjwt.Sign(s.JWTSecret, u.ID, u.Email, s.JWTExpiry)
	if err != nil {
		s.Log.Error("sign jwt", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"access_token": token,
		"expires_in":   int(s.JWTExpiry.Seconds()),
		"user":         u,
	})
}

func (s *Server) ListProjects(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserIDFromContext(r.Context())
	limit, offset, paged := parsePagination(r)
	if !paged {
		limit = 0
		offset = 0
	}
	list, total, err := s.Store.ListAccessibleProjects(r.Context(), uid, limit, offset)
	if err != nil {
		s.Log.Error("list projects", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if paged {
		w.Header().Set("X-Total-Count", strconv.Itoa(total))
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"projects": list})
}
