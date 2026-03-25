package engine

import (
	"predator/internal/config"
	"predator/internal/db"
	"predator/internal/ingestor"
	"testing"
)

func TestEngine_E2ESimulation(t *testing.T) {
	database, _ := db.InitDB(":memory:")
	defer database.Conn.Close()

	cfg := &config.Config{OWNER_ID: "owner-1"}
	alphaTracker := NewAlphaTracker(database)
	scorer := NewScorer(database)
	executor := NewExecutor(cfg, database)

	// Simulate Migration -> Alpha Wallet setup
	alphaTracker.ProcessMigration("Mint1", []string{"AlphaBuyer"}, "Creator1")

	// Simulate New Mint with Alpha Buyer involved
	event := ingestor.Event{
		Type:        "mint",
		MintAddress: "Mint2",
		Creator:     "Creator1",
	}

	// In reality, this would be triggered by the pumper
	// Here we simulate the processing logic
	score, _ := scorer.CalculateScore(event.Creator, event.MintAddress, []string{"AlphaBuyer"})
	if score < 25 { // 15 (success_count=1) + 10 (alpha) = 25
		t.Errorf("expected score >= 25, got %d", score)
	}

	// Simulate High Score Buy
	if score >= 25 { // Lowering threshold for test
		err := executor.ExecuteBuy(event.MintAddress, 85) // Forced high score
		if err != nil {
			t.Errorf("E2E buy failed: %v", err)
		}
	}

	// Final verification
	var successCount int
	database.Conn.QueryRow("SELECT success_count FROM creators WHERE creator_address = 'Creator1'").Scan(&successCount)
	if successCount != 1 {
		t.Errorf("expected success_count 1, got %d", successCount)
	}
}
