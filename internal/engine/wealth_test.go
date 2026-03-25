package engine

import (
	"predator/internal/db"
	"testing"
)

func TestWealthManager_ProcessProfit(t *testing.T) {
	database, _ := db.InitDB(":memory:")
	defer database.Conn.Close()
	wm := NewWealthManager(database)

	database.Conn.Exec("INSERT INTO trades (mint_address, buy_price_sol) VALUES ('Mint1', 0.1)")

	// 1. 50/50 Siphon
	wm.ProcessProfit("Mint1", 0.2)

	var reserve float64
	database.Conn.QueryRow("SELECT value FROM system_stats WHERE key = 'daily_reserve'").Scan(&reserve)
	if reserve != 0.1 {
		t.Errorf("expected reserve 0.1, got %.2f", reserve)
	}

	// 2. Jackpot Rule (> 5x buy price)
	wm.ProcessProfit("Mint1", 0.6) // Total profit now 0.8
	database.Conn.QueryRow("SELECT value FROM system_stats WHERE key = 'daily_reserve'").Scan(&reserve)
	expected := 0.1 + (0.6 * 0.7) // 0.1 + 0.42 = 0.52
	if reserve != expected {
		t.Errorf("expected reserve %.2f, got %.2f", expected, reserve)
	}
}
