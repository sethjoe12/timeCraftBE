package services

import (
	"context"
	"fmt"

	"github.com/sethdev/timecraft-be/internal/database"
	"github.com/sethdev/timecraft-be/internal/logger"
)

type ProjectService struct {
	db     *database.DB
	logger *logger.Logger
}

func (s *ProjectService) GetUserRaw(ctx context.Context, userID int) (*database.User, error) {
	return s.db.GetUserByID(ctx, userID)
}

func NewProjectService(db *database.DB, log *logger.Logger) *ProjectService {
	return &ProjectService{db: db, logger: log}
}

type ProjectResponse struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	WorkspaceID int    `json:"workspaceId"`
	CreatedAt   string `json:"createdAt"`
}

func (s *ProjectService) Create(ctx context.Context, name string, workspaceID int) (*ProjectResponse, error) {
	id, err := s.db.CreateProject(ctx, name, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to create project: %w", err)
	}
	p, err := s.db.GetProjectByID(ctx, int(id))
	if err != nil {
		return nil, err
	}
	return toProjectResponse(p), nil
}

func (s *ProjectService) List(ctx context.Context, workspaceID int) ([]*ProjectResponse, error) {
	projects, err := s.db.ListProjects(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	result := make([]*ProjectResponse, len(projects))
	for i, p := range projects {
		result[i] = toProjectResponse(p)
	}
	return result, nil
}

func (s *ProjectService) Stats(ctx context.Context, workspaceID int) ([]*database.ProjectStatRow, error) {
	return s.db.ProjectStats(ctx, workspaceID)
}

func toProjectResponse(p *database.Project) *ProjectResponse {
	return &ProjectResponse{
		ID:          p.ID,
		Name:        p.Name,
		WorkspaceID: p.WorkspaceID,
		CreatedAt:   p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
