package database

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

// Init initializes the database connection
func Init() error {
	dialect := os.Getenv("DB_DIALECT")
	if dialect == "" {
		dialect = "sqlite3"
	}

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		// Default DSN for development
		dsn = "./database/%s.db"
	}

	var err error
	DB, err = sql.Open(dialect, dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %%w", err)
	}

	if err = DB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %%w", err)
	}

	return nil
}

// Close closes the database connection
func Close() {
	if DB != nil {
		DB.Close()
	}
}
