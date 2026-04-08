package database

import (
	"context"
	"database/sql"
	"fmt"
)

func (q *Queries) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	row := q.db.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, role, workspace_id, github_token, github_login, created_at, updated_at
		 FROM users WHERE email = ? AND deleted_at IS NULL LIMIT 1`,
		email,
	)
	u := &User{}
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.WorkspaceID, &u.GithubToken, &u.GithubLogin, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (q *Queries) GetUserByID(ctx context.Context, id int) (*User, error) {
	row := q.db.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, role, workspace_id, github_token, github_login, created_at, updated_at
		 FROM users WHERE id = ? AND deleted_at IS NULL LIMIT 1`,
		id,
	)
	u := &User{}
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.WorkspaceID, &u.GithubToken, &u.GithubLogin, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (q *Queries) SaveGithubToken(ctx context.Context, userID int, token, login string) error {
	_, err := q.db.ExecContext(ctx,
		`UPDATE users SET github_token = ?, github_login = ?, updated_at = NOW() WHERE id = ?`,
		token, login, userID,
	)
	return err
}

func (q *Queries) DisconnectGithub(ctx context.Context, userID int) error {
	_, err := q.db.ExecContext(ctx,
		`UPDATE users SET github_token = NULL, github_login = NULL, updated_at = NOW() WHERE id = ?`,
		userID,
	)
	return err
}

func (q *Queries) CreateUser(ctx context.Context, name, email, passwordHash, role string, workspaceID sql.NullInt64) (int64, error) {
	result, err := q.db.ExecContext(ctx,
		`INSERT INTO users (name, email, password_hash, role, workspace_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, NOW(), NOW())`,
		name, email, passwordHash, role, workspaceID,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create user: %w", err)
	}
	return result.LastInsertId()
}
