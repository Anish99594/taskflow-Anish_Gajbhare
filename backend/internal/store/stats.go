package store

import (
	"context"

	"github.com/google/uuid"
)

type StatusCount struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

type AssigneeCount struct {
	AssigneeID *uuid.UUID `json:"assignee_id"`
	Count      int        `json:"count"`
}

type ProjectStats struct {
	ByStatus   []StatusCount   `json:"by_status"`
	ByAssignee []AssigneeCount `json:"by_assignee"`
}

func (s *Store) ProjectStats(ctx context.Context, projectID uuid.UUID) (*ProjectStats, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT status::text, COUNT(*)::int FROM tasks WHERE project_id = $1 GROUP BY status ORDER BY status`,
		projectID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var byStatus []StatusCount
	for rows.Next() {
		var sc StatusCount
		if err := rows.Scan(&sc.Status, &sc.Count); err != nil {
			return nil, err
		}
		byStatus = append(byStatus, sc)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows2, err := s.pool.Query(ctx,
		`SELECT assignee_id, COUNT(*)::int FROM tasks WHERE project_id = $1 GROUP BY assignee_id ORDER BY COUNT(*) DESC`,
		projectID,
	)
	if err != nil {
		return nil, err
	}
	defer rows2.Close()
	var byAssignee []AssigneeCount
	for rows2.Next() {
		var ac AssigneeCount
		if err := rows2.Scan(&ac.AssigneeID, &ac.Count); err != nil {
			return nil, err
		}
		byAssignee = append(byAssignee, ac)
	}
	if err := rows2.Err(); err != nil {
		return nil, err
	}
	return &ProjectStats{ByStatus: byStatus, ByAssignee: byAssignee}, nil
}
