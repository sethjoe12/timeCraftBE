package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/sethdev/timecraft-be/internal/database"
	"github.com/sethdev/timecraft-be/internal/logger"
)

type GithubService struct {
	db           *database.DB
	logger       *logger.Logger
	clientID     string
	clientSecret string
}

func NewGithubService(db *database.DB, log *logger.Logger, clientID, clientSecret string) *GithubService {
	return &GithubService{db: db, logger: log, clientID: clientID, clientSecret: clientSecret}
}

func (s *GithubService) GetAuthURL(state string) string {
	return fmt.Sprintf(
		"https://github.com/login/oauth/authorize?client_id=%s&scope=repo&state=%s",
		s.clientID, state,
	)
}

type githubTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
	Error       string `json:"error"`
}

type GithubUser struct {
	Login string `json:"login"`
	ID    int    `json:"id"`
}

func (s *GithubService) ExchangeCode(ctx context.Context, code string) (string, *GithubUser, error) {
	data := url.Values{}
	data.Set("client_id", s.clientID)
	data.Set("client_secret", s.clientSecret)
	data.Set("code", code)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://github.com/login/oauth/access_token",
		strings.NewReader(data.Encode()),
	)
	if err != nil {
		return "", nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", nil, fmt.Errorf("failed to exchange code: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var tokenResp githubTokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", nil, fmt.Errorf("failed to parse token response: %w", err)
	}
	if tokenResp.Error != "" {
		return "", nil, fmt.Errorf("github oauth error: %s", tokenResp.Error)
	}

	ghUser, err := s.getGithubUser(ctx, tokenResp.AccessToken)
	if err != nil {
		return "", nil, err
	}

	return tokenResp.AccessToken, ghUser, nil
}

func (s *GithubService) SaveToken(ctx context.Context, userID int, token, login string) error {
	return s.db.SaveGithubToken(ctx, userID, token, login)
}

func (s *GithubService) Disconnect(ctx context.Context, userID int) error {
	return s.db.DisconnectGithub(ctx, userID)
}

func (s *GithubService) getGithubUser(ctx context.Context, token string) (*GithubUser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/user", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch github user: %w", err)
	}
	defer resp.Body.Close()

	var u GithubUser
	if err := json.NewDecoder(resp.Body).Decode(&u); err != nil {
		return nil, err
	}
	return &u, nil
}

type GithubRepo struct {
	FullName string `json:"full_name"`
	Name     string `json:"name"`
	Private  bool   `json:"private"`
}

func (s *GithubService) ListRepos(ctx context.Context, token string) ([]GithubRepo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://api.github.com/user/repos?sort=updated&per_page=100&affiliation=owner,collaborator",
		nil,
	)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to list repos: %w", err)
	}
	defer resp.Body.Close()

	var repos []GithubRepo
	if err := json.NewDecoder(resp.Body).Decode(&repos); err != nil {
		return nil, err
	}
	return repos, nil
}

type GithubBranch struct {
	Name string `json:"name"`
}

func (s *GithubService) ListBranches(ctx context.Context, token, owner, repo string) ([]GithubBranch, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/branches?per_page=100", owner, repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to list branches: %w", err)
	}
	defer resp.Body.Close()

	var branches []GithubBranch
	if err := json.NewDecoder(resp.Body).Decode(&branches); err != nil {
		return nil, err
	}
	return branches, nil
}
