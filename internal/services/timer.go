package services

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/sethdev/timecraft-be/internal/database"
	"github.com/sethdev/timecraft-be/internal/logger"
)

type TimerService struct {
	db     *database.DB
	logger *logger.Logger
}

func NewTimerService(db *database.DB, log *logger.Logger) *TimerService {
	return &TimerService{db: db, logger: log}
}

type TimeEntryResponse struct {
	ID        int     `json:"id"`
	UserID    int     `json:"userId"`
	ProjectID *int64  `json:"projectId"`
	TaskID    *int64  `json:"taskId"`
	StartTime string  `json:"startTime"`
	EndTime   *string `json:"endTime"`
	Duration  *int64  `json:"duration"`
	Note      *string `json:"note"`
	Repo      *string `json:"repo"`
	Branch    *string `json:"branch"`
	CreatedAt string  `json:"createdAt"`
}

type DashboardStats struct {
	TodaySeconds  int64                `json:"todaySeconds"`
	WeekSeconds   int64                `json:"weekSeconds"`
	ProjectCount  int                  `json:"projectCount"`
	ActiveEntry   *TimeEntryResponse   `json:"activeEntry"`
	RecentEntries []*TimeEntryResponse `json:"recentEntries"`
}

func (s *TimerService) Start(ctx context.Context, userID int, projectID *int, note *string, repo *string, branch *string) (*TimeEntryResponse, error) {
	// Check no active entry already running
	existing, err := s.db.GetActiveTimeEntry(ctx, userID)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("a timer is already running, stop it first")
	}

	var dbProjectID sql.NullInt64
	if projectID != nil {
		dbProjectID = sql.NullInt64{Int64: int64(*projectID), Valid: true}
	}

	var dbNote sql.NullString
	if note != nil && *note != "" {
		dbNote = sql.NullString{String: *note, Valid: true}
	}

	id, err := s.db.StartTimeEntry(ctx, userID, dbProjectID, sql.NullInt64{}, dbNote)
	if err != nil {
		return nil, fmt.Errorf("failed to start timer: %w", err)
	}

	// Save git context if provided
	if repo != nil && *repo != "" {
		var dbBranch sql.NullString
		if branch != nil && *branch != "" {
			dbBranch = sql.NullString{String: *branch, Valid: true}
		}
		_ = s.db.SaveGitContext(ctx, int(id), sql.NullString{String: *repo, Valid: true}, dbBranch)
	}

	entry, err := s.db.GetTimeEntryByID(ctx, int(id), userID)
	if err != nil {
		return nil, err
	}

	return toResponse(entry), nil
}

func (s *TimerService) Stop(ctx context.Context, userID, entryID int) (*TimeEntryResponse, error) {
	if err := s.db.StopTimeEntry(ctx, entryID, userID); err != nil {
		return nil, fmt.Errorf("failed to stop timer: %w", err)
	}

	entry, err := s.db.GetTimeEntryByID(ctx, entryID, userID)
	if err != nil {
		return nil, err
	}

	return toResponse(entry), nil
}

func (s *TimerService) GetActive(ctx context.Context, userID int) (*TimeEntryResponse, error) {
	entry, err := s.db.GetActiveTimeEntry(ctx, userID)
	if err != nil {
		return nil, nil // no active entry is not an error
	}
	return toResponse(entry), nil
}

func (s *TimerService) List(ctx context.Context, userID, limit, offset int) ([]*TimeEntryResponse, error) {
	entries, err := s.db.ListTimeEntries(ctx, userID, limit, offset)
	if err != nil {
		return nil, err
	}

	result := make([]*TimeEntryResponse, len(entries))
	for i, e := range entries {
		result[i] = toResponse(e)
	}
	return result, nil
}

func (s *TimerService) ListFiltered(ctx context.Context, userID, limit, offset int, date string, projectID *int) ([]*TimeEntryResponse, error) {
	entries, err := s.db.ListTimeEntriesFiltered(ctx, database.ListTimeEntriesFilter{
		UserID:    userID,
		Date:      date,
		ProjectID: projectID,
		Limit:     limit,
		Offset:    offset,
	})
	if err != nil {
		return nil, err
	}
	result := make([]*TimeEntryResponse, len(entries))
	for i, e := range entries {
		result[i] = toResponse(e)
	}
	return result, nil
}

func (s *TimerService) UpdateNote(ctx context.Context, userID, entryID int, note string) (*TimeEntryResponse, error) {
	err := s.db.UpdateTimeEntryNote(ctx, entryID, userID, sql.NullString{String: note, Valid: true})
	if err != nil {
		return nil, fmt.Errorf("failed to update note: %w", err)
	}
	entry, err := s.db.GetTimeEntryByID(ctx, entryID, userID)
	if err != nil {
		return nil, err
	}
	return toResponse(entry), nil
}

func (s *TimerService) Delete(ctx context.Context, userID, entryID int) error {
	return s.db.DeleteTimeEntry(ctx, entryID, userID)
}

func (s *TimerService) DailySummary(ctx context.Context, userID int, date string) ([]*database.DailySummaryRow, error) {
	return s.db.DailySummary(ctx, userID, date)
}

func (s *TimerService) WeeklyTimesheet(ctx context.Context, userID int, weekStart string) ([]*database.WeeklyRow, error) {
	return s.db.WeeklyTimesheet(ctx, userID, weekStart)
}

func (s *TimerService) GetDashboardStats(ctx context.Context, userID int) (*DashboardStats, error) {
	todaySeconds, err := s.db.TodayTotalSeconds(ctx, userID)
	if err != nil {
		todaySeconds = 0
	}

	weekSeconds, err := s.db.WeekTotalSeconds(ctx, userID)
	if err != nil {
		weekSeconds = 0
	}

	projectCount, err := s.db.CountProjects(ctx, 1) // workspace_id=1 for MVP
	if err != nil {
		projectCount = 0
	}

	active, _ := s.GetActive(ctx, userID)

	recentRaw, err := s.db.ListTimeEntries(ctx, userID, 5, 0)
	var recent []*TimeEntryResponse
	if err == nil {
		recent = make([]*TimeEntryResponse, len(recentRaw))
		for i, e := range recentRaw {
			recent[i] = toResponse(e)
		}
	}

	return &DashboardStats{
		TodaySeconds:  todaySeconds,
		WeekSeconds:   weekSeconds,
		ProjectCount:  projectCount,
		ActiveEntry:   active,
		RecentEntries: recent,
	}, nil
}

func toResponse(e *database.TimeEntry) *TimeEntryResponse {
	r := &TimeEntryResponse{
		ID:        e.ID,
		UserID:    e.UserID,
		StartTime: e.StartTime.Format(time.RFC3339),
		CreatedAt: e.CreatedAt.Format(time.RFC3339),
	}
	if e.ProjectID.Valid {
		r.ProjectID = &e.ProjectID.Int64
	}
	if e.TaskID.Valid {
		r.TaskID = &e.TaskID.Int64
	}
	if e.EndTime.Valid {
		s := e.EndTime.Time.Format(time.RFC3339)
		r.EndTime = &s
	}
	if e.Duration.Valid {
		r.Duration = &e.Duration.Int64
	}
	if e.Note.Valid {
		r.Note = &e.Note.String
	}
	if e.Repo.Valid {
		r.Repo = &e.Repo.String
	}
	if e.Branch.Valid {
		r.Branch = &e.Branch.String
	}
	return r
}
