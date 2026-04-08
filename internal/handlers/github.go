package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sethdev/timecraft-be/internal/middleware"
	"github.com/sethdev/timecraft-be/internal/services"
)

type GithubHandler struct {
	svc     *services.GithubService
	authSvc *services.AuthService
}

func NewGithubHandler(svc *services.GithubService, authSvc *services.AuthService) *GithubHandler {
	return &GithubHandler{svc: svc, authSvc: authSvc}
}

// GET /github/connect — returns the GitHub OAuth URL
func (h *GithubHandler) Connect(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	state := fmt.Sprintf("tc-%d", userID)
	c.JSON(http.StatusOK, gin.H{"url": h.svc.GetAuthURL(state)})
}

// GET /github/callback?code=...&state=...
func (h *GithubHandler) Callback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")
	if code == "" || state == "" {
		c.Redirect(http.StatusTemporaryRedirect, frontendURL()+"/settings?github=error")
		return
	}

	parts := strings.Split(state, "-")
	if len(parts) != 2 || parts[0] != "tc" {
		c.Redirect(http.StatusTemporaryRedirect, frontendURL()+"/settings?github=error")
		return
	}

	var userID int
	if _, err := fmt.Sscanf(parts[1], "%d", &userID); err != nil || userID == 0 {
		c.Redirect(http.StatusTemporaryRedirect, frontendURL()+"/settings?github=error")
		return
	}

	token, ghUser, err := h.svc.ExchangeCode(c.Request.Context(), code)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, frontendURL()+"/settings?github=error")
		return
	}

	if err := h.svc.SaveToken(c.Request.Context(), userID, token, ghUser.Login); err != nil {
		c.Redirect(http.StatusTemporaryRedirect, frontendURL()+"/settings?github=error")
		return
	}

	c.Redirect(http.StatusTemporaryRedirect, frontendURL()+"/settings?github=connected")
}

// DELETE /github/disconnect
func (h *GithubHandler) Disconnect(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	if err := h.svc.Disconnect(c.Request.Context(), userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to disconnect"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// GET /github/repos
func (h *GithubHandler) ListRepos(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	user, err := h.authSvc.GetUserRaw(c.Request.Context(), userID)
	if err != nil || !user.GithubToken.Valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "GitHub not connected"})
		return
	}

	repos, err := h.svc.ListRepos(c.Request.Context(), user.GithubToken.String)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"repos": repos})
}

// GET /github/branches?repo=owner/repo
func (h *GithubHandler) ListBranches(c *gin.Context) {
	repo := c.Query("repo")
	if repo == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "repo is required"})
		return
	}

	parts := strings.SplitN(repo, "/", 2)
	if len(parts) != 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "repo must be owner/name"})
		return
	}

	userID, _ := middleware.GetUserID(c)
	user, err := h.authSvc.GetUserRaw(c.Request.Context(), userID)
	if err != nil || !user.GithubToken.Valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "GitHub not connected"})
		return
	}

	branches, err := h.svc.ListBranches(c.Request.Context(), user.GithubToken.String, parts[0], parts[1])
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"branches": branches})
}

func frontendURL() string {
	return "http://localhost:5173"
}
