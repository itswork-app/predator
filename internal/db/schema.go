package db

import (
	"database/sql"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
)

type Database struct {
	Conn *sql.DB
}

func InitDB(path string) (*Database, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	if err := createTables(db); err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	return &Database{Conn: db}, nil
}

func createTables(db *sql.DB) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS alpha_wallets (
			wallet_address TEXT PRIMARY KEY,
			buy_count INTEGER DEFAULT 0,
			last_seen TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS creators (
			creator_address TEXT PRIMARY KEY,
			success_count INTEGER DEFAULT 0,
			is_gold BOOLEAN DEFAULT FALSE,
			last_seen TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS trades (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			mint_address TEXT,
			buy_price_sol REAL,
			sell_price_sol REAL,
			profit_sol REAL,
			score REAL,
			timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS system_stats (
			key TEXT PRIMARY KEY,
			value REAL
		);`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return err
		}
	}

	// Initialize system stats if not exists
	db.Exec("INSERT OR IGNORE INTO system_stats (key, value) VALUES ('trading_capital', 2.0)")
	db.Exec("INSERT OR IGNORE INTO system_stats (key, value) VALUES ('daily_reserve', 0.0)")
	db.Exec("INSERT OR IGNORE INTO system_stats (key, value) VALUES ('cumulative_pnl', 0.0)")

	return nil
}
