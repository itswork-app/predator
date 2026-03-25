package engine

import (
	"predator/internal/db"
	"testing"
)

func TestAlphaTracker_ProcessMigration(t *testing.T) {
	database, _ := db.InitDB(":memory:")
	defer database.Conn.Close()
	at := NewAlphaTracker(database)

	mint := "Mint1"
	buyers := []string{"Buyer1", "Buyer2"}
	creator := "Creator1"

	at.ProcessMigration(mint, buyers, creator)

	// Verify buyers saved
	var count int
	database.Conn.QueryRow("SELECT COUNT(*) FROM alpha_wallets").Scan(&count)
	if count != 2 {
		t.Errorf("expected 2 alpha wallets, got %d", count)
	}

	// Verify creator saved
	var successCount int
	database.Conn.QueryRow("SELECT success_count FROM creators WHERE creator_address = ?", creator).Scan(&successCount)
	if successCount != 1 {
		t.Errorf("expected success_count 1, got %d", successCount)
	}

	// 2. Gold Status Check
	at.ProcessMigration(mint, buyers, creator) // 2
	at.ProcessMigration(mint, buyers, creator) // 3
	var isGold bool
	database.Conn.QueryRow("SELECT is_gold FROM creators WHERE creator_address = ?", creator).Scan(&isGold)
	if !isGold {
		t.Errorf("expected creator to be gold after 3 migrations")
	}

	// 3. Error Case (Closed DB)
	database.Conn.Close()
	at.ProcessMigration(mint, buyers, creator) // Should log but not panic
}
