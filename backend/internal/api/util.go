package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/taskflow/backend/internal/httpx"
	"github.com/taskflow/backend/internal/store"
)

func parseUUIDParam(w http.ResponseWriter, name, raw string) (uuid.UUID, bool) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		httpx.WriteNotFound(w)
		return uuid.UUID{}, false
	}
	return id, true
}

func writeStoreErr(w http.ResponseWriter, err error) bool {
	if errors.Is(err, store.ErrNotFound) {
		httpx.WriteNotFound(w)
		return true
	}
	return false
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func isFKViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		httpx.WriteValidation(w, map[string]string{"body": "invalid JSON"})
		return false
	}
	return true
}

func parsePagination(r *http.Request) (limit, offset int, use bool) {
	q := r.URL.Query()
	if q.Get("page") == "" && q.Get("limit") == "" {
		return 0, 0, false
	}
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ = strconv.Atoi(q.Get("limit"))
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	offset = (page - 1) * limit
	return limit, offset, true
}

func optionalStringFromRaw(raw json.RawMessage) (present bool, isNull bool, value string, err error) {
	if raw == nil {
		return false, false, "", nil
	}
	s := strings.TrimSpace(string(raw))
	if s == "null" {
		return true, true, "", nil
	}
	var str string
	if err := json.Unmarshal(raw, &str); err != nil {
		return false, false, "", err
	}
	return true, false, str, nil
}
