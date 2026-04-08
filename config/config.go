package config

import (
	"fmt"
	"os"
	"strconv"
)

type DatabaseConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	Database string
	Charset  string
}

type ServerConfig struct {
	Port int
	Host string
}

type JWTConfig struct {
	AccessTokenSecret  string
	RefreshTokenSecret string
	AccessTokenTTL     int // in hours
	RefreshTokenTTL    int // in days
}

type MigrationConfig struct {
	Directory string
}

type LogConfig struct {
	Level string // debug, info, warn, error
}

type GithubConfig struct {
	ClientID     string
	ClientSecret string
}

type Config struct {
	Database  DatabaseConfig
	Server    ServerConfig
	JWT       JWTConfig
	Migration MigrationConfig
	Log       LogConfig
	Github    GithubConfig
}

func Load() *Config {
	return &Config{
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvAsInt("DB_PORT", 3306),
			Username: getEnv("DB_USERNAME", "root"),
			Password: getEnv("DB_PASSWORD", ""),
			Database: getEnv("DB_DATABASE", "timecraft"),
			Charset:  getEnv("DB_CHARSET", "utf8mb4"),
		},
		Server: ServerConfig{
			Port: getEnvAsInt("SERVER_PORT", 8080),
			Host: getEnv("SERVER_HOST", "0.0.0.0"),
		},
		JWT: JWTConfig{
			AccessTokenSecret:  getEnv("JWT_ACCESS_SECRET", "timecraft-access-secret-change-me"),
			RefreshTokenSecret: getEnv("JWT_REFRESH_SECRET", "timecraft-refresh-secret-change-me"),
			AccessTokenTTL:     getEnvAsInt("JWT_ACCESS_TTL", 24),  // 24 hours
			RefreshTokenTTL:    getEnvAsInt("JWT_REFRESH_TTL", 30), // 30 days
		},
		Migration: MigrationConfig{
			Directory: getEnv("MIGRATION_DIRECTORY", "./migrations"),
		},
		Log: LogConfig{
			Level: getEnv("LOG_LEVEL", "info"),
		},
		Github: GithubConfig{
			ClientID:     getEnv("GITHUB_CLIENT_ID", ""),
			ClientSecret: getEnv("GITHUB_CLIENT_SECRET", ""),
		},
	}
}

func (d DatabaseConfig) GetDSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		d.Username,
		d.Password,
		d.Host,
		d.Port,
		d.Database,
		d.Charset,
	)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
