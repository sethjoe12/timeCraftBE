package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sethdev/timecraft-be/internal/middleware"
	"github.com/sethdev/timecraft-be/internal/services"
)

type WorkspaceHandler struct {
	svc     *services.WorkspaceService
	authSvc *services.AuthService
}

func NewWorkspaceHandler(svc *services.WorkspaceService, authSvc *services.AuthService) *WorkspaceHandler {
	return &WorkspaceHandler{svc: svc, authSvc: authSvc}
}

// POST /workspace — create a new workspace
func (h *WorkspaceHandler) Create(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)

	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	ws, err := h.svc.CreateWorkspace(c.Request.Context(), userID, req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, ws)
}

// GET /workspace — get current user's workspace
func (h *WorkspaceHandler) Get(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	user, err := h.authSvc.GetUserRaw(c.Request.Context(), userID)
	if err != nil || !user.WorkspaceID.Valid {
		c.JSON(http.StatusNotFound, gin.H{"error": "no workspace"})
		return
	}

	ws, err := h.svc.GetWorkspace(c.Request.Context(), int(user.WorkspaceID.Int64))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ws)
}

// POST /workspace/invite — generate an invite link
func (h *WorkspaceHandler) CreateInvite(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	user, err := h.authSvc.GetUserRaw(c.Request.Context(), userID)
	if err != nil || !user.WorkspaceID.Valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "you must be in a workspace to invite members"})
		return
	}

	invite, err := h.svc.CreateInvite(c.Request.Context(), int(user.WorkspaceID.Int64), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, invite)
}

// POST /workspace/join — join via invite token
func (h *WorkspaceHandler) Join(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)

	var req struct {
		Token string `json:"token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "token is required"})
		return
	}

	ws, err := h.svc.JoinWorkspace(c.Request.Context(), userID, req.Token)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ws)
}

// DELETE /workspace — delete workspace (admin only)
func (h *WorkspaceHandler) Delete(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	user, err := h.authSvc.GetUserRaw(c.Request.Context(), userID)
	if err != nil || !user.WorkspaceID.Valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no workspace found"})
		return
	}

	if err := h.svc.DeleteWorkspace(c.Request.Context(), userID, int(user.WorkspaceID.Int64)); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// GET /workspace/team — team stats for current workspace
func (h *WorkspaceHandler) TeamStats(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	user, err := h.authSvc.GetUserRaw(c.Request.Context(), userID)
	if err != nil || !user.WorkspaceID.Valid {
		c.JSON(http.StatusOK, gin.H{"members": []interface{}{}})
		return
	}

	stats, err := h.svc.GetTeamStats(c.Request.Context(), int(user.WorkspaceID.Int64))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if stats == nil {
		c.JSON(http.StatusOK, gin.H{"members": []interface{}{}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"members": stats})
}
