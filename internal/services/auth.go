package services

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/sethdev/timecraft-be/internal/database"
	"github.com/sethdev/timecraft-be/internal/logger"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	db                 *database.DB
	accessTokenSecret  string
	refreshTokenSecret string
	accessTokenTTL     time.Duration
	refreshTokenTTL    time.Duration
	logger             *logger.Logger
}

type Claims struct {
	UserID int    `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

type AuthResponse struct {
	AccessToken  string         `json:"accessToken"`
	RefreshToken string         `json:"refreshToken"`
	User         UserResponse   `json:"user"`
	ExpiresIn    int64          `json:"expiresIn"`
}

type UserResponse struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	WorkspaceID *int64 `json:"workspaceId"`
	GithubLogin string `json:"githubLogin,omitempty"`
}

func NewAuthService(
	db *database.DB,
	accessSecret, refreshSecret string,
	accessTTL time.Duration,
	refreshTTL time.Duration,
	log *logger.Logger,
) *AuthService {
	return &AuthService{
		db:                 db,
		accessTokenSecret:  accessSecret,
		refreshTokenSecret: refreshSecret,
		accessTokenTTL:     accessTTL,
		refreshTokenTTL:    refreshTTL,
		logger:             log,
	}
}

func (s *AuthService) Register(ctx context.Context, name, email, password string) (*AuthResponse, error) {
	// Check if email already exists
	existing, err := s.db.GetUserByEmail(ctx, email)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("email already in use")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	id, err := s.db.CreateUser(ctx, name, email, string(hash), "member", sql.NullInt64{})
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	user, err := s.db.GetUserByID(ctx, int(id))
	if err != nil {
		return nil, fmt.Errorf("failed to fetch created user: %w", err)
	}

	return s.buildAuthResponse(user)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*AuthResponse, error) {
	user, err := s.db.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	if !user.PasswordHash.Valid {
		return nil, fmt.Errorf("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash.String), []byte(password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	return s.buildAuthResponse(user)
}

func (s *AuthService) ValidateAccessToken(tokenStr string) (*Claims, error) {
	return s.validateToken(tokenStr, s.accessTokenSecret)
}

func (s *AuthService) RefreshTokens(ctx context.Context, refreshToken string) (*AuthResponse, error) {
	claims, err := s.validateToken(refreshToken, s.refreshTokenSecret)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token")
	}

	user, err := s.db.GetUserByID(ctx, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	return s.buildAuthResponse(user)
}

func (s *AuthService) buildAuthResponse(user *database.User) (*AuthResponse, error) {
	accessToken, expiresIn, err := s.generateToken(user.ID, user.Email, s.accessTokenSecret, s.accessTokenTTL)
	if err != nil {
		return nil, err
	}

	refreshToken, _, err := s.generateToken(user.ID, user.Email, s.refreshTokenSecret, s.refreshTokenTTL)
	if err != nil {
		return nil, err
	}

	resp := &AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
		User: UserResponse{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Role:  user.Role,
		},
	}

	if user.WorkspaceID.Valid {
		resp.User.WorkspaceID = &user.WorkspaceID.Int64
	}

	return resp, nil
}

func (s *AuthService) generateToken(userID int, email, secret string, ttl time.Duration) (string, int64, error) {
	expiresAt := time.Now().Add(ttl)
	claims := &Claims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", 0, fmt.Errorf("failed to sign token: %w", err)
	}

	return signed, expiresAt.Unix(), nil
}

func (s *AuthService) GetUserByID(ctx context.Context, id int) (*UserResponse, error) {
	user, err := s.db.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := &UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Role:  user.Role,
	}
	if user.WorkspaceID.Valid {
		resp.WorkspaceID = &user.WorkspaceID.Int64
	}
	if user.GithubLogin.Valid {
		resp.GithubLogin = user.GithubLogin.String
	}
	return resp, nil
}

// GetUserRaw returns the full database user including sensitive fields like GithubToken.
func (s *AuthService) GetUserRaw(ctx context.Context, id int) (*database.User, error) {
	return s.db.GetUserByID(ctx, id)
}

func (s *AuthService) validateToken(tokenStr, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}
