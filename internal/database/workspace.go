package database

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"time"
)

func (q *Queries) DeleteWorkspace(ctx context.Context, workspaceID int) error {
	// Remove all members from workspace
	_, err := q.db.ExecContext(ctx,
		`UPDATE users SET workspace_id = NULL, role = 'member', updated_at = NOW() WHERE workspace_id = ?`,
		workspaceID,
	)
	if err != nil {
		return err
	}
	// Soft delete the workspace
	_, err = q.db.ExecContext(ctx,
		`UPDATE workspaces SET deleted_at = NOW() WHERE id = ?`,
		workspaceID,
	)
	return err
}

func (q *Queries) CreateWorkspace(ctx context.Context, name string) (int64, error) {
	result, err := q.db.ExecContext(ctx,
		`INSERT INTO workspaces (name, created_at, updated_at) VALUES (?, NOW(), NOW())`,
		name,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (q *Queries) GetWorkspaceByID(ctx context.Context, id int) (*Workspace, error) {
	row := q.db.QueryRowContext(ctx,
		`SELECT id, name, created_at, updated_at FROM workspaces WHERE id = ? AND deleted_at IS NULL`,
		id,
	)
	w := &Workspace{}
	err := row.Scan(&w.ID, &w.Name, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return w, nil
}

func (q *Queries) SetUserWorkspace(ctx context.Context, userID int, workspaceID int64, role string) error {
	_, err := q.db.ExecContext(ctx,
		`UPDATE users SET workspace_id = ?, role = ?, updated_at = NOW() WHERE id = ?`,
		workspaceID, role, userID,
	)
	return err
}

func (q *Queries) ListWorkspaceMembers(ctx context.Context, workspaceID int) ([]*User, error) {
	rows, err := q.db.QueryContext(ctx,
		`SELECT id, name, email, password_hash, role, workspace_id, github_token, github_login, created_at, updated_at
		 FROM users WHERE workspace_id = ? AND deleted_at IS NULL ORDER BY created_at ASC`,
		workspaceID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []*User
	for rows.Next() {
		u := &User{}
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.WorkspaceID, &u.GithubToken, &u.GithubLogin, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		members = append(members, u)
	}
	return members, rows.Err()
}

func (q *Queries) CreateInvite(ctx context.Context, workspaceID, createdBy int) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := hex.EncodeToString(b)
	expires := time.Now().UTC().Add(7 * 24 * time.Hour)
	_, err := q.db.ExecContext(ctx,
		`INSERT INTO workspace_invites (workspace_id, token, created_by, expires_at, created_at)
		 VALUES (?, ?, ?, ?, NOW())`,
		workspaceID, token, createdBy, expires,
	)
	return token, err
}

type WorkspaceInvite struct {
	ID          int
	WorkspaceID int
	Token       string
	CreatedBy   int
	UsedBy      sql.NullInt64
	ExpiresAt   time.Time
}

func (q *Queries) GetInviteByToken(ctx context.Context, token string) (*WorkspaceInvite, error) {
	row := q.db.QueryRowContext(ctx,
		`SELECT id, workspace_id, token, created_by, used_by, expires_at
		 FROM workspace_invites WHERE token = ?`,
		token,
	)
	inv := &WorkspaceInvite{}
	err := row.Scan(&inv.ID, &inv.WorkspaceID, &inv.Token, &inv.CreatedBy, &inv.UsedBy, &inv.ExpiresAt)
	if err != nil {
		return nil, err
	}
	return inv, nil
}

func (q *Queries) UseInvite(ctx context.Context, inviteID, userID int) error {
	_, err := q.db.ExecContext(ctx,
		`UPDATE workspace_invites SET used_by = ? WHERE id = ?`,
		userID, inviteID,
	)
	return err
}

type MemberStats struct {
	UserID       int    `json:"userId"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	Role         string `json:"role"`
	TodaySeconds int64  `json:"todaySeconds"`
	WeekSeconds  int64  `json:"weekSeconds"`
	EntryCount   int    `json:"entryCount"`
}

func (q *Queries) GetTeamStats(ctx context.Context, workspaceID int) ([]*MemberStats, error) {
	rows, err := q.db.QueryContext(ctx,
		`SELECT u.id, u.name, u.email, u.role,
		        COALESCE(SUM(CASE WHEN DATE(te.start_time) = CURDATE() THEN te.duration ELSE 0 END), 0) as today_seconds,
		        COALESCE(SUM(CASE WHEN te.start_time >= DATE_SUB(CURDATE(), INTERVAL WEEKDAY(CURDATE()) DAY) THEN te.duration ELSE 0 END), 0) as week_seconds,
		        COUNT(te.id) as entry_count
		 FROM users u
		 LEFT JOIN time_entries te ON te.user_id = u.id AND te.deleted_at IS NULL AND te.end_time IS NOT NULL
		 WHERE u.workspace_id = ? AND u.deleted_at IS NULL
		 GROUP BY u.id, u.name, u.email, u.role
		 ORDER BY week_seconds DESC`,
		workspaceID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []*MemberStats
	for rows.Next() {
		s := &MemberStats{}
		if err := rows.Scan(&s.UserID, &s.Name, &s.Email, &s.Role, &s.TodaySeconds, &s.WeekSeconds, &s.EntryCount); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}
