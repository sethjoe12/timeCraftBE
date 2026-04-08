package database

import (
	"database/sql"
	"time"
)

type User struct {
	ID           int            `json:"id"`
	Name         string         `json:"name"`
	Email        string         `json:"email"`
	PasswordHash sql.NullString `json:"-"`
	Role         string         `json:"role"` // admin, member
	WorkspaceID  sql.NullInt64  `json:"workspace_id"`
	GithubToken  sql.NullString `json:"-"`
	GithubLogin  sql.NullString `json:"githubLogin"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

type Workspace struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Project struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	WorkspaceID int       `json:"workspace_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	ProjectID int       `json:"project_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TimeEntry struct {
	ID        int            `json:"id"`
	UserID    int            `json:"user_id"`
	ProjectID sql.NullInt64  `json:"project_id"`
	TaskID    sql.NullInt64  `json:"task_id"`
	StartTime time.Time      `json:"start_time"`
	EndTime   sql.NullTime   `json:"end_time"`
	Duration  sql.NullInt64  `json:"duration"` // in seconds
	Note      sql.NullString `json:"note"`
	Repo      sql.NullString `json:"repo"`
	Branch    sql.NullString `json:"branch"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type GitContext struct {
	ID          int            `json:"id"`
	TimeEntryID int            `json:"time_entry_id"`
	Repo        sql.NullString `json:"repo"`
	Branch      sql.NullString `json:"branch"`
	Commits     sql.NullInt64  `json:"commits"`
	PRURL       sql.NullString `json:"pr_url"`
	CreatedAt   time.Time      `json:"created_at"`
}
