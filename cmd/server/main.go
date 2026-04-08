package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"
	"github.com/sethdev/timecraft-be/config"
	"github.com/sethdev/timecraft-be/internal/database"
	"github.com/sethdev/timecraft-be/internal/handlers"
	"github.com/sethdev/timecraft-be/internal/logger"
	"github.com/sethdev/timecraft-be/internal/middleware"
	"github.com/sethdev/timecraft-be/internal/services"
)

var publicRoutes = map[string]bool{
	"/auth/register":      true,
	"/auth/login":         true,
	"/auth/refresh-token": true,
	"/health":             true,
	"/github/callback":    true,
}

func isPublicRoute(path string) bool {
	return publicRoutes[path]
}

func init() {
	if err := godotenv.Load(".env.local"); err != nil {
		log.Println("No .env.local file found, using environment variables")
	}
}

func main() {
	cfg := config.Load()
	appLogger := logger.NewLogger(cfg.Log.Level)

	db, err := database.NewDB(&cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	if err := runMigrations(db.GetConn(), cfg.Migration.Directory); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Services
	authService := services.NewAuthService(
		db,
		cfg.JWT.AccessTokenSecret,
		cfg.JWT.RefreshTokenSecret,
		time.Duration(cfg.JWT.AccessTokenTTL)*time.Hour,
		time.Duration(cfg.JWT.RefreshTokenTTL)*24*time.Hour,
		appLogger,
	)
	timerService := services.NewTimerService(db, appLogger)
	projectService := services.NewProjectService(db, appLogger)
	githubService := services.NewGithubService(db, appLogger, cfg.Github.ClientID, cfg.Github.ClientSecret)
	workspaceService := services.NewWorkspaceService(db, appLogger)

	// Handlers
	authHandler := handlers.NewAuthHandler(authService)
	timerHandler := handlers.NewTimerHandler(timerService)
	projectHandler := handlers.NewProjectHandler(projectService)
	githubHandler := handlers.NewGithubHandler(githubService, authService)
	workspaceHandler := handlers.NewWorkspaceHandler(workspaceService, authService)

	router := gin.Default()

	// CORS
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	// JWT middleware
	router.Use(func(c *gin.Context) {
		if isPublicRoute(c.Request.URL.Path) {
			c.Next()
			return
		}
		middleware.JWTMiddleware(authService)(c)
	})

	// Public auth routes
	auth := router.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh-token", authHandler.RefreshToken)
	}

	// Protected auth
	router.GET("/auth/me", authHandler.Me)

	// Timer routes
	timer := router.Group("/timer")
	{
		timer.POST("/start", timerHandler.Start)
		timer.POST("/stop/:id", timerHandler.Stop)
		timer.GET("/active", timerHandler.GetActive)
		timer.GET("/entries", timerHandler.List)
		timer.PUT("/entries/:id/note", timerHandler.UpdateNote)
		timer.DELETE("/entries/:id", timerHandler.Delete)
	}

	// Reports
	router.GET("/reports/daily", timerHandler.DailySummary)
	router.GET("/reports/weekly", timerHandler.WeeklyTimesheet)

	// Dashboard stats
	router.GET("/dashboard/stats", timerHandler.DashboardStats)

	// Project routes
	projects := router.Group("/projects")
	{
		projects.POST("", projectHandler.Create)
		projects.GET("", projectHandler.List)
		projects.GET("/stats", projectHandler.Stats)
	}

	// Workspace routes
	workspace := router.Group("/workspace")
	{
		workspace.POST("", workspaceHandler.Create)
		workspace.GET("", workspaceHandler.Get)
		workspace.POST("/invite", workspaceHandler.CreateInvite)
		workspace.POST("/join", workspaceHandler.Join)
		workspace.GET("/team", workspaceHandler.TeamStats)
		workspace.DELETE("", workspaceHandler.Delete)
	}

	// GitHub OAuth + API proxy routes
	github := router.Group("/github")
	{
		github.GET("/connect", githubHandler.Connect)
		github.GET("/callback", githubHandler.Callback)
		github.DELETE("/disconnect", githubHandler.Disconnect)
		github.GET("/repos", githubHandler.ListRepos)
		github.GET("/branches", githubHandler.ListBranches)
	}

	// Health
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	addr := cfg.Server.Host + ":" + strconv.Itoa(cfg.Server.Port)
	log.Printf("timecraft-be starting on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func runMigrations(db *sql.DB, dir string) error {
	if err := goose.SetDialect("mysql"); err != nil {
		return fmt.Errorf("failed to set goose dialect: %w", err)
	}
	if err := goose.Up(db, dir); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}
	log.Println("Migrations completed")
	return nil
}
