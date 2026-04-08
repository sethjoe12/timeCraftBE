package database

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/sethdev/timecraft-be/config"
	_ "github.com/go-sql-driver/mysql"
)

// DB wraps raw queries with additional database utilities
type DB struct {
	*Queries
	conn *sql.DB
}

func NewDB(cfg *config.DatabaseConfig) (*DB, error) {
	conn, err := sql.Open("mysql", cfg.GetDSN())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	conn.SetMaxOpenConns(25)
	conn.SetMaxIdleConns(25)
	conn.SetConnMaxLifetime(5 * time.Minute)

	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &DB{
		Queries: New(conn),
		conn:    conn,
	}, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func (db *DB) GetConn() *sql.DB {
	return db.conn
}


func (db *DB) Health() error {
	return db.conn.Ping()
}
