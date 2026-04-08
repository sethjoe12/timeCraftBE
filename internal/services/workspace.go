package services

import (
	"context"
	"fmt"
	"time"

	"github.com/sethdev/timecraft-be/internal/database"
	"github.com/sethdev/timecraft-be/internal/logger"
)

type WorkspaceService struct {
	db     *database.DB
	logger *logger.Logger
}

func NewWorkspaceService(db *database.DB, log *logger.Logger) *WorkspaceService {
	return &WorkspaceService{db: db, logger: log}
}

type WorkspaceResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type InviteResponse struct {
	Token     string `json:"token"`
	InviteURL string `json:"inviteUrl"`
	ExpiresIn string `json:"expiresIn"`
}

func (s *WorkspaceService) CreateWorkspace(ctx context.Context, userID int, name string) (*WorkspaceResponse, error) {
	user, err := s.db.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}
	if user.WorkspaceID.Valid {
		return nil, fmt.Errorf("you already belong to a workspace")
	}

	id, err := s.db.CreateWorkspace(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("failed to create workspace: %w", err)
	}
	if err := s.db.SetUserWorkspace(ctx, userID, id, "admin"); err != nil {
		return nil, fmt.Errorf("failed to assign workspace: %w", err)
	}
	return &WorkspaceResponse{ID: int(id), Name: name}, nil
}

func (s *WorkspaceService) GetWorkspace(ctx context.Context, workspaceID int) (*WorkspaceResponse, error) {
	w, err := s.db.GetWorkspaceByID(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	return &WorkspaceResponse{ID: w.ID, Name: w.Name}, nil
}

func (s *WorkspaceService) CreateInvite(ctx context.Context, workspaceID, userID int) (*InviteResponse, error) {
	token, err := s.db.CreateInvite(ctx, workspaceID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to create invite: %w", err)
	}
	return &InviteResponse{
		Token:     token,
		InviteURL: fmt.Sprintf("http://localhost:5173/join?token=%s", token),
		ExpiresIn: "7 days",
	}, nil
}

func (s *WorkspaceService) JoinWorkspace(ctx context.Context, userID int, token string) (*WorkspaceResponse, error) {
	user, err := s.db.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}
	if user.WorkspaceID.Valid {
		return nil, fmt.Errorf("you already belong to a workspace")
	}

	invite, err := s.db.GetInviteByToken(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("invalid invite token")
	}
	if invite.UsedBy.Valid {
		return nil, fmt.Errorf("invite already used")
	}
	if time.Now().UTC().After(invite.ExpiresAt) {
		return nil, fmt.Errorf("invite has expired")
	}

	if err := s.db.SetUserWorkspace(ctx, userID, int64(invite.WorkspaceID), "member"); err != nil {
		return nil, fmt.Errorf("failed to join workspace: %w", err)
	}
	if err := s.db.UseInvite(ctx, invite.ID, userID); err != nil {
		return nil, fmt.Errorf("failed to mark invite used: %w", err)
	}

	w, err := s.db.GetWorkspaceByID(ctx, invite.WorkspaceID)
	if err != nil {
		return nil, err
	}
	return &WorkspaceResponse{ID: w.ID, Name: w.Name}, nil
}

func (s *WorkspaceService) GetTeamStats(ctx context.Context, workspaceID int) ([]*database.MemberStats, error) {
	return s.db.GetTeamStats(ctx, workspaceID)
}

func (s *WorkspaceService) ListMembers(ctx context.Context, workspaceID int) ([]*database.User, error) {
	return s.db.ListWorkspaceMembers(ctx, workspaceID)
}

func (s *WorkspaceService) DeleteWorkspace(ctx context.Context, userID, workspaceID int) error {
	user, err := s.db.GetUserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found")
	}
	if !user.WorkspaceID.Valid || int(user.WorkspaceID.Int64) != workspaceID {
		return fmt.Errorf("workspace not found")
	}
	if user.Role != "admin" {
		return fmt.Errorf("only admins can delete a workspace")
	}
	return s.db.DeleteWorkspace(ctx, workspaceID)
}
