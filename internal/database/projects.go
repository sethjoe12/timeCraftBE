package database

import (
	"context"
	"fmt"
)

func (q *Queries) CreateProject(ctx context.Context, name string, workspaceID int) (int64, error) {
	result, err := q.db.ExecContext(ctx,
		`INSERT INTO projects (name, workspace_id, created_at, updated_at) VALUES (?, ?, NOW(), NOW())`,
		name, workspaceID,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create project: %w", err)
	}
	return result.LastInsertId()
}

func (q *Queries) ListProjects(ctx context.Context, workspaceID int) ([]*Project, error) {
	rows, err := q.db.QueryContext(ctx,
		`SELECT id, name, workspace_id, created_at, updated_at
		 FROM projects WHERE workspace_id = ? AND deleted_at IS NULL ORDER BY name ASC`,
		workspaceID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []*Project
	for rows.Next() {
		p := &Project{}
		if err := rows.Scan(&p.ID, &p.Name, &p.WorkspaceID, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}
	return projects, rows.Err()
}

func (q *Queries) CountProjects(ctx context.Context, workspaceID int) (int, error) {
	row := q.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM projects WHERE workspace_id = ? AND deleted_at IS NULL`,
		workspaceID,
	)
	var count int
	return count, row.Scan(&count)
}

func (q *Queries) GetProjectByID(ctx context.Context, id int) (*Project, error) {
	row := q.db.QueryRowContext(ctx,
		`SELECT id, name, workspace_id, created_at, updated_at FROM projects WHERE id = ? AND deleted_at IS NULL`,
		id,
	)
	p := &Project{}
	err := row.Scan(&p.ID, &p.Name, &p.WorkspaceID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}
