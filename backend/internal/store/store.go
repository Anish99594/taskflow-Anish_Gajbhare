package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/taskflow/backend/internal/models"
)

var ErrNotFound = errors.New("not found")

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) CreateUser(ctx context.Context, name, email, passwordHash string) (*models.User, error) {
	const q = `
		INSERT INTO users (name, email, password)
		VALUES ($1, $2, $3)
		RETURNING id, name, email, created_at`
	var u models.User
	err := s.pool.QueryRow(ctx, q, name, strings.ToLower(strings.TrimSpace(email)), passwordHash).Scan(
		&u.ID, &u.Name, &u.Email, &u.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) UserByEmail(ctx context.Context, email string) (id uuid.UUID, passwordHash string, err error) {
	const q = `SELECT id, password FROM users WHERE email = $1`
	err = s.pool.QueryRow(ctx, q, strings.ToLower(strings.TrimSpace(email))).Scan(&id, &passwordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, "", ErrNotFound
	}
	return id, passwordHash, err
}

func (s *Store) UserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	const q = `SELECT id, name, email, created_at FROM users WHERE id = $1`
	var u models.User
	err := s.pool.QueryRow(ctx, q, id).Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &u, err
}

func (s *Store) ListUsers(ctx context.Context, limit int) ([]models.User, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	rows, err := s.pool.Query(ctx, `SELECT id, name, email, created_at FROM users ORDER BY name ASC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, u)
	}
	if list == nil {
		list = []models.User{}
	}
	return list, rows.Err()
}

func (s *Store) ListUsersByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]models.User, error) {
	if len(ids) == 0 {
		return map[uuid.UUID]models.User{}, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT id, name, email, created_at FROM users WHERE id = ANY($1::uuid[])`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[uuid.UUID]models.User)
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt); err != nil {
			return nil, err
		}
		out[u.ID] = u
	}
	return out, rows.Err()
}

func (s *Store) ListAccessibleProjects(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Project, int, error) {
	base := `
		FROM projects p
		LEFT JOIN tasks t ON t.project_id = p.id AND t.assignee_id = $1
		WHERE p.owner_id = $1 OR t.assignee_id IS NOT NULL`
	var total int
	countQ := `SELECT COUNT(DISTINCT p.id) ` + base
	if err := s.pool.QueryRow(ctx, countQ, userID).Scan(&total); err != nil {
		return nil, 0, err
	}
	q := `
		SELECT DISTINCT p.id, p.name, p.description, p.owner_id, p.created_at ` + base + `
		ORDER BY p.created_at DESC`
	args := []any{userID}
	if limit > 0 {
		q += ` LIMIT $2 OFFSET $3`
		args = append(args, limit, offset)
	}
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var list []models.Project
	for rows.Next() {
		var p models.Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, p)
	}
	if list == nil {
		list = []models.Project{}
	}
	return list, total, rows.Err()
}

func (s *Store) CreateProject(ctx context.Context, ownerID uuid.UUID, name string, description *string) (*models.Project, error) {
	const q = `
		INSERT INTO projects (name, description, owner_id)
		VALUES ($1, $2, $3)
		RETURNING id, name, description, owner_id, created_at`
	var p models.Project
	err := s.pool.QueryRow(ctx, q, name, description, ownerID).Scan(
		&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) GetProject(ctx context.Context, projectID uuid.UUID) (*models.Project, error) {
	const q = `SELECT id, name, description, owner_id, created_at FROM projects WHERE id = $1`
	var p models.Project
	err := s.pool.QueryRow(ctx, q, projectID).Scan(&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &p, err
}

func (s *Store) UserHasProjectAccess(ctx context.Context, userID, projectID uuid.UUID) (bool, error) {
	const q = `
		SELECT EXISTS (
			SELECT 1 FROM projects p WHERE p.id = $1 AND p.owner_id = $2
			UNION
			SELECT 1 FROM tasks t WHERE t.project_id = $1 AND t.assignee_id = $2
		)`
	var ok bool
	err := s.pool.QueryRow(ctx, q, projectID, userID).Scan(&ok)
	return ok, err
}

type ProjectPatch struct {
	Name             *string
	Description      *string
	ClearDescription bool
}

func (s *Store) UpdateProject(ctx context.Context, projectID uuid.UUID, patch ProjectPatch) (*models.Project, error) {
	p, err := s.GetProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if patch.Name != nil {
		p.Name = *patch.Name
	}
	if patch.ClearDescription {
		p.Description = nil
	} else if patch.Description != nil {
		p.Description = patch.Description
	}
	const q = `UPDATE projects SET name = $2, description = $3 WHERE id = $1 RETURNING id, name, description, owner_id, created_at`
	err = s.pool.QueryRow(ctx, q, projectID, p.Name, p.Description).Scan(
		&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Store) DeleteProject(ctx context.Context, projectID uuid.UUID) error {
	ct, err := s.pool.Exec(ctx, `DELETE FROM projects WHERE id = $1`, projectID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ListTasks(ctx context.Context, projectID uuid.UUID, status *models.TaskStatus, assignee *uuid.UUID, limit, offset int) ([]models.Task, int, error) {
	countQ := `SELECT COUNT(*) FROM tasks WHERE project_id = $1`
	args := []any{projectID}
	n := 2
	if status != nil {
		countQ += fmt.Sprintf(" AND status = $%d::task_status", n)
		args = append(args, string(*status))
		n++
	}
	if assignee != nil {
		countQ += fmt.Sprintf(" AND assignee_id = $%d", n)
		args = append(args, *assignee)
	}
	var total int
	if err := s.pool.QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	q := `
		SELECT id, title, description, status::text, priority::text, project_id, assignee_id, creator_id,
		       due_date::text, created_at, updated_at
		FROM tasks WHERE project_id = $1`
	args2 := []any{projectID}
	n2 := 2
	if status != nil {
		q += fmt.Sprintf(" AND status = $%d::task_status", n2)
		args2 = append(args2, string(*status))
		n2++
	}
	if assignee != nil {
		q += fmt.Sprintf(" AND assignee_id = $%d", n2)
		args2 = append(args2, *assignee)
		n2++
	}
	q += " ORDER BY created_at ASC"
	if limit > 0 {
		q += fmt.Sprintf(" LIMIT $%d OFFSET $%d", n2, n2+1)
		args2 = append(args2, limit, offset)
	}
	rows, err := s.pool.Query(ctx, q, args2...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list, err := scanTasks(rows)
	if err != nil {
		return nil, 0, err
	}
	if list == nil {
		list = []models.Task{}
	}
	return list, total, nil
}

func scanTasks(rows pgx.Rows) ([]models.Task, error) {
	var list []models.Task
	for rows.Next() {
		var t models.Task
		var desc *string
		var due *string
		var st, pr string
		if err := rows.Scan(
			&t.ID, &t.Title, &desc, &st, &pr, &t.ProjectID, &t.AssigneeID, &t.CreatorID,
			&due, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, err
		}
		t.Description = desc
		t.Status = models.TaskStatus(st)
		t.Priority = models.TaskPriority(pr)
		if due != nil && *due != "" {
			t.DueDate = due
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

func (s *Store) CreateTask(ctx context.Context, creatorID, projectID uuid.UUID, title string, description *string,
	status models.TaskStatus, priority models.TaskPriority, assigneeID *uuid.UUID, dueDate *string,
) (*models.Task, error) {
	if status == "" {
		status = models.TaskTodo
	}
	if priority == "" {
		priority = models.PriorityMedium
	}
	var due any
	if dueDate != nil && *dueDate != "" {
		due = *dueDate
	}
	const q = `
		INSERT INTO tasks (title, description, status, priority, project_id, assignee_id, creator_id, due_date)
		VALUES ($1, $2, $3::task_status, $4::task_priority, $5, $6, $7, $8)
		RETURNING id, title, description, status::text, priority::text, project_id, assignee_id, creator_id,
		          due_date::text, created_at, updated_at`
	var t models.Task
	var desc *string
	var dueOut *string
	var st, pr string
	err := s.pool.QueryRow(ctx, q, title, description, string(status), string(priority), projectID, assigneeID, creatorID, due).Scan(
		&t.ID, &t.Title, &desc, &st, &pr, &t.ProjectID, &t.AssigneeID, &t.CreatorID, &dueOut, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	t.Description = desc
	t.Status = models.TaskStatus(st)
	t.Priority = models.TaskPriority(pr)
	if dueOut != nil && *dueOut != "" {
		t.DueDate = dueOut
	}
	return &t, nil
}

func (s *Store) GetTask(ctx context.Context, taskID uuid.UUID) (*models.Task, error) {
	const q = `
		SELECT id, title, description, status::text, priority::text, project_id, assignee_id, creator_id,
		       due_date::text, created_at, updated_at
		FROM tasks WHERE id = $1`
	var t models.Task
	var desc *string
	var due *string
	var st, pr string
	err := s.pool.QueryRow(ctx, q, taskID).Scan(
		&t.ID, &t.Title, &desc, &st, &pr, &t.ProjectID, &t.AssigneeID, &t.CreatorID, &due, &t.CreatedAt, &t.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	t.Description = desc
	t.Status = models.TaskStatus(st)
	t.Priority = models.TaskPriority(pr)
	if due != nil && *due != "" {
		t.DueDate = due
	}
	return &t, err
}

// TaskPatch describes fields to change; only non-nil optionals are applied.
type TaskPatch struct {
	Title          *string
	Description    *string
	ClearDescription bool
	Status         *models.TaskStatus
	Priority       *models.TaskPriority
	AssigneeID     *uuid.UUID
	ClearAssignee  bool
	DueDate        *string
	ClearDueDate   bool
}

func (s *Store) UpdateTask(ctx context.Context, taskID uuid.UUID, patch TaskPatch) (*models.Task, error) {
	cur, err := s.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if patch.Title != nil {
		cur.Title = *patch.Title
	}
	if patch.ClearDescription {
		cur.Description = nil
	} else if patch.Description != nil {
		cur.Description = patch.Description
	}
	if patch.Status != nil {
		cur.Status = *patch.Status
	}
	if patch.Priority != nil {
		cur.Priority = *patch.Priority
	}
	if patch.ClearAssignee {
		cur.AssigneeID = nil
	} else if patch.AssigneeID != nil {
		cur.AssigneeID = patch.AssigneeID
	}
	if patch.ClearDueDate {
		cur.DueDate = nil
	} else if patch.DueDate != nil {
		cur.DueDate = patch.DueDate
	}
	var due any
	if cur.DueDate != nil && *cur.DueDate != "" {
		due = *cur.DueDate
	}
	const q = `
		UPDATE tasks SET
			title = $2,
			description = $3,
			status = $4::task_status,
			priority = $5::task_priority,
			assignee_id = $6,
			due_date = $7,
			updated_at = $8
		WHERE id = $1
		RETURNING id, title, description, status::text, priority::text, project_id, assignee_id, creator_id,
		          due_date::text, created_at, updated_at`
	now := time.Now().UTC()
	var out models.Task
	var desc *string
	var dueOut *string
	var st, pr string
	err = s.pool.QueryRow(ctx, q, taskID, cur.Title, cur.Description, string(cur.Status), string(cur.Priority), cur.AssigneeID, due, now).Scan(
		&out.ID, &out.Title, &desc, &st, &pr, &out.ProjectID, &out.AssigneeID, &out.CreatorID, &dueOut, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	out.Description = desc
	out.Status = models.TaskStatus(st)
	out.Priority = models.TaskPriority(pr)
	if dueOut != nil && *dueOut != "" {
		out.DueDate = dueOut
	}
	return &out, nil
}

func (s *Store) DeleteTask(ctx context.Context, taskID uuid.UUID) error {
	ct, err := s.pool.Exec(ctx, `DELETE FROM tasks WHERE id = $1`, taskID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) UserExists(ctx context.Context, id uuid.UUID) (bool, error) {
	const q = `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`
	var ok bool
	err := s.pool.QueryRow(ctx, q, id).Scan(&ok)
	return ok, err
}

func (s *Store) GetProjectOwner(ctx context.Context, projectID uuid.UUID) (uuid.UUID, error) {
	const q = `SELECT owner_id FROM projects WHERE id = $1`
	var oid uuid.UUID
	err := s.pool.QueryRow(ctx, q, projectID).Scan(&oid)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrNotFound
	}
	return oid, err
}
