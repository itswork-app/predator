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

	dummyKey := "26moE4dZ81HM2HTDfbQ9c12rr53HdvEG9NmG2n6m5vTkGn4SfAeh9eqf18xQeWVJPpCb6NgKEQzL8jPMbhFE7WLP"
	cfg := &config.Config{PRIVATE_KEY: dummyKey, RPC_URL: "https://api.mainnet-beta.solana.com"}
	alphaTracker := NewAlphaTracker(database)
	scorer := NewScorer(database)
	executor := NewExecutor(cfg, database)
	executor.RPC = &MockSolanaRPC{} // Mock RPC

	// Simulate Migration -> Alpha Wallet setup
	alphaTracker.ProcessMigration("BVYj2HpHsFsvPNTuEvGmL6tsRwywmQGyEUpAwkwnX8Xq", []string{"AlphaBuyer"}, "Creator1")

	// Simulate New Mint with Alpha Buyer involved
	event := ingestor.Event{
		Type:        "mint",
		MintAddress: "BVYj2HpHsFsvPNTuEvGmL6tsRwywmQGyEUpAwkwnX8Xq",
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
