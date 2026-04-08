package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

func (q *Queries) StartTimeEntry(ctx context.Context, userID int, projectID, taskID sql.NullInt64, note sql.NullString) (int64, error) {
	now := time.Now().UTC()
	result, err := q.db.ExecContext(ctx,
		`INSERT INTO time_entries (user_id, project_id, task_id, start_time, note, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		userID, projectID, taskID, now, note, now, now,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to start time entry: %w", err)
	}
	return result.LastInsertId()
}

func (q *Queries) SaveGitContext(ctx context.Context, timeEntryID int, repo, branch sql.NullString) error {
	_, err := q.db.ExecContext(ctx,
		`INSERT INTO git_contexts (time_entry_id, repo, branch, created_at) VALUES (?, ?, ?, NOW())`,
		timeEntryID, repo, branch,
	)
	return err
}

func (q *Queries) StopTimeEntry(ctx context.Context, id, userID int) error {
	now := time.Now().UTC()
	// Fetch start_time to compute duration in Go
	row := q.db.QueryRowContext(ctx,
		`SELECT start_time FROM time_entries WHERE id = ? AND user_id = ? AND end_time IS NULL AND deleted_at IS NULL`,
		id, userID,
	)
	var startTime time.Time
	if err := row.Scan(&startTime); err != nil {
		return err
	}
	duration := int64(now.Sub(startTime.UTC()).Seconds())
	_, err := q.db.ExecContext(ctx,
		`UPDATE time_entries SET end_time = ?, duration = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		now, duration, now, id, userID,
	)
	return err
}

func (q *Queries) GetActiveTimeEntry(ctx context.Context, userID int) (*TimeEntry, error) {
	row := q.db.QueryRowContext(ctx,
		`SELECT te.id, te.user_id, te.project_id, te.task_id, te.start_time, te.end_time, te.duration, te.note,
		        gc.repo, gc.branch, te.created_at, te.updated_at
		 FROM time_entries te
		 LEFT JOIN git_contexts gc ON gc.time_entry_id = te.id
		 WHERE te.user_id = ? AND te.end_time IS NULL AND te.deleted_at IS NULL
		 ORDER BY te.start_time DESC LIMIT 1`,
		userID,
	)
	return scanTimeEntry(row)
}

func (q *Queries) GetTimeEntryByID(ctx context.Context, id, userID int) (*TimeEntry, error) {
	row := q.db.QueryRowContext(ctx,
		`SELECT te.id, te.user_id, te.project_id, te.task_id, te.start_time, te.end_time, te.duration, te.note,
		        gc.repo, gc.branch, te.created_at, te.updated_at
		 FROM time_entries te
		 LEFT JOIN git_contexts gc ON gc.time_entry_id = te.id
		 WHERE te.id = ? AND te.user_id = ? AND te.deleted_at IS NULL`,
		id, userID,
	)
	return scanTimeEntry(row)
}

func (q *Queries) ListTimeEntries(ctx context.Context, userID int, limit, offset int) ([]*TimeEntry, error) {
	rows, err := q.db.QueryContext(ctx,
		`SELECT te.id, te.user_id, te.project_id, te.task_id, te.start_time, te.end_time, te.duration, te.note,
		        gc.repo, gc.branch, te.created_at, te.updated_at
		 FROM time_entries te
		 LEFT JOIN git_contexts gc ON gc.time_entry_id = te.id
		 WHERE te.user_id = ? AND te.deleted_at IS NULL
		 ORDER BY te.start_time DESC
		 LIMIT ? OFFSET ?`,
		userID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []*TimeEntry
	for rows.Next() {
		e := &TimeEntry{}
		if err := rows.Scan(&e.ID, &e.UserID, &e.ProjectID, &e.TaskID, &e.StartTime, &e.EndTime, &e.Duration, &e.Note, &e.Repo, &e.Branch, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func (q *Queries) UpdateTimeEntryNote(ctx context.Context, id, userID int, note sql.NullString) error {
	_, err := q.db.ExecContext(ctx,
		`UPDATE time_entries SET note = ?, updated_at = NOW() WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		note, id, userID,
	)
	return err
}

func (q *Queries) DeleteTimeEntry(ctx context.Context, id, userID int) error {
	_, err := q.db.ExecContext(ctx,
		`UPDATE time_entries SET deleted_at = NOW() WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		id, userID,
	)
	return err
}

type ListTimeEntriesFilter struct {
	UserID    int
	Date      string // YYYY-MM-DD, optional
	ProjectID *int   // optional
	Limit     int
	Offset    int
}

func (q *Queries) ListTimeEntriesFiltered(ctx context.Context, f ListTimeEntriesFilter) ([]*TimeEntry, error) {
	query := `SELECT te.id, te.user_id, te.project_id, te.task_id, te.start_time, te.end_time, te.duration, te.note,
	                 gc.repo, gc.branch, te.created_at, te.updated_at
	          FROM time_entries te
	          LEFT JOIN git_contexts gc ON gc.time_entry_id = te.id
	          WHERE te.user_id = ? AND te.deleted_at IS NULL`
	args := []any{f.UserID}

	if f.Date != "" {
		query += ` AND DATE(te.start_time) = ?`
		args = append(args, f.Date)
	}
	if f.ProjectID != nil {
		query += ` AND te.project_id = ?`
		args = append(args, *f.ProjectID)
	}

	query += ` ORDER BY te.start_time DESC LIMIT ? OFFSET ?`
	args = append(args, f.Limit, f.Offset)

	rows, err := q.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []*TimeEntry
	for rows.Next() {
		e := &TimeEntry{}
		if err := rows.Scan(&e.ID, &e.UserID, &e.ProjectID, &e.TaskID, &e.StartTime, &e.EndTime, &e.Duration, &e.Note, &e.Repo, &e.Branch, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func (q *Queries) DailySummary(ctx context.Context, userID int, date string) ([]*DailySummaryRow, error) {
	rows, err := q.db.QueryContext(ctx,
		`SELECT COALESCE(p.name, 'No Project') as project_name,
		        COALESCE(SUM(te.duration), 0) as total_seconds,
		        COUNT(*) as entry_count
		 FROM time_entries te
		 LEFT JOIN projects p ON te.project_id = p.id
		 WHERE te.user_id = ? AND DATE(te.start_time) = ? AND te.deleted_at IS NULL
		 GROUP BY te.project_id, p.name
		 ORDER BY total_seconds DESC`,
		userID, date,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summary []*DailySummaryRow
	for rows.Next() {
		r := &DailySummaryRow{}
		if err := rows.Scan(&r.ProjectName, &r.TotalSeconds, &r.EntryCount); err != nil {
			return nil, err
		}
		summary = append(summary, r)
	}
	return summary, rows.Err()
}

func (q *Queries) WeeklyTimesheet(ctx context.Context, userID int, weekStart string) ([]*WeeklyRow, error) {
	rows, err := q.db.QueryContext(ctx,
		`SELECT DATE(start_time) as day,
		        COALESCE(SUM(duration), 0) as total_seconds,
		        COUNT(*) as entry_count
		 FROM time_entries
		 WHERE user_id = ? AND DATE(start_time) >= ? AND DATE(start_time) < DATE_ADD(?, INTERVAL 7 DAY) AND deleted_at IS NULL
		 GROUP BY DATE(start_time)
		 ORDER BY day ASC`,
		userID, weekStart, weekStart,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sheet []*WeeklyRow
	for rows.Next() {
		r := &WeeklyRow{}
		if err := rows.Scan(&r.Day, &r.TotalSeconds, &r.EntryCount); err != nil {
			return nil, err
		}
		sheet = append(sheet, r)
	}
	return sheet, rows.Err()
}

type ProjectStatRow struct {
	ProjectID    int    `json:"projectId"`
	ProjectName  string `json:"projectName"`
	TotalSeconds int64  `json:"totalSeconds"`
	EntryCount   int    `json:"entryCount"`
}

func (q *Queries) ProjectStats(ctx context.Context, workspaceID int) ([]*ProjectStatRow, error) {
	rows, err := q.db.QueryContext(ctx,
		`SELECT p.id, p.name,
		        COALESCE(SUM(te.duration), 0) as total_seconds,
		        COUNT(te.id) as entry_count
		 FROM projects p
		 LEFT JOIN time_entries te ON te.project_id = p.id AND te.deleted_at IS NULL AND te.duration IS NOT NULL
		 WHERE p.workspace_id = ? AND p.deleted_at IS NULL
		 GROUP BY p.id, p.name
		 ORDER BY total_seconds DESC`,
		workspaceID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []*ProjectStatRow
	for rows.Next() {
		r := &ProjectStatRow{}
		if err := rows.Scan(&r.ProjectID, &r.ProjectName, &r.TotalSeconds, &r.EntryCount); err != nil {
			return nil, err
		}
		stats = append(stats, r)
	}
	return stats, rows.Err()
}

type DailySummaryRow struct {
	ProjectName  string `json:"projectName"`
	TotalSeconds int64  `json:"totalSeconds"`
	EntryCount   int    `json:"entryCount"`
}

type WeeklyRow struct {
	Day          string `json:"day"`
	TotalSeconds int64  `json:"totalSeconds"`
	EntryCount   int    `json:"entryCount"`
}

func (q *Queries) TodayTotalSeconds(ctx context.Context, userID int) (int64, error) {
	row := q.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(duration), 0)
		 FROM time_entries
		 WHERE user_id = ? AND DATE(start_time) = CURDATE() AND deleted_at IS NULL`,
		userID,
	)
	var total int64
	return total, row.Scan(&total)
}

func (q *Queries) WeekTotalSeconds(ctx context.Context, userID int) (int64, error) {
	row := q.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(duration), 0)
		 FROM time_entries
		 WHERE user_id = ? AND start_time >= DATE_SUB(CURDATE(), INTERVAL WEEKDAY(CURDATE()) DAY) AND deleted_at IS NULL`,
		userID,
	)
	var total int64
	return total, row.Scan(&total)
}

func scanTimeEntry(row *sql.Row) (*TimeEntry, error) {
	e := &TimeEntry{}
	err := row.Scan(
		&e.ID, &e.UserID, &e.ProjectID, &e.TaskID,
		&e.StartTime, &e.EndTime, &e.Duration, &e.Note,
		&e.Repo, &e.Branch,
		&e.CreatedAt, &e.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return e, nil
}

// Unused import guard
var _ = time.Now
