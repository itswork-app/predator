package engine

import (
	"predator/internal/config"
	"predator/internal/db"
	"testing"
)

func TestExecutor_ExecuteBuy(t *testing.T) {
	database, _ := db.InitDB(":memory:")
	defer database.Conn.Close()
	cfg := &config.Config{OWNER_ID: "owner-1"}
	exec := NewExecutor(cfg, database)

	// 1. Low score (no buy)
	err := exec.ExecuteBuy("Mint1", 70)
	if err != nil {
		t.Errorf("expected nil error for low score, got %v", err)
	}

	// 2. High score (buy)
	err = exec.ExecuteBuy("Mint2", 85)
	if err != nil {
		t.Errorf("expected buy success, got %v", err)
	}

	// 3. DB Error during buy
	database.Conn.Close()
	err = exec.ExecuteBuy("Mint3", 85)
	if err == nil {
		t.Error("expected DB error, got nil")
	}
}

func TestExecutor_CheckDrawdown_Error(t *testing.T) {
	database, _ := db.InitDB(":memory:")
	database.Conn.Close()
	exec := NewExecutor(&config.Config{}, database)
	err := exec.CheckDrawdown()
	if err == nil {
		t.Error("expected error on closed DB, got nil")
	}
}

func TestExecutor_CheckDrawdown(t *testing.T) {
	database, _ := db.InitDB(":memory:")
	defer database.Conn.Close()
	exec := NewExecutor(&config.Config{}, database)

	// Happy path
	err := exec.CheckDrawdown()
	if err != nil {
		t.Errorf("expected no drawdown, got %v", err)
	}

	// Hit drawdown limit
	database.Conn.Exec("UPDATE system_stats SET value = -0.35 WHERE key = 'cumulative_pnl'") // 0.35 > 15% of 2.0 (0.3)
	err = exec.CheckDrawdown()
	if err == nil {
		t.Error("expected drawdown error, got nil")
	}
}
