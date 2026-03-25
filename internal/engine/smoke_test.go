package engine

import (
	"predator/internal/config"
	"predator/internal/db"
	"testing"
)

func TestEngine_Smoke(t *testing.T) {
	database, _ := db.InitDB(":memory:")
	defer database.Conn.Close()

	dummyKey := "26moE4dZ81HM2HTDfbQ9c12rr53HdvEG9NmG2n6m5vTkGn4SfAeh9eqf18xQeWVJPpCb6NgKEQzL8jPMbhFE7WLP"
	cfg := &config.Config{PRIVATE_KEY: dummyKey, RPC_URL: "https://api.mainnet-beta.solana.com"}
	scorer := NewScorer(database)
	executor := NewExecutor(cfg, database)
	executor.RPC = &MockSolanaRPC{} // Mock RPC

	// Setup Gold Creator and Alpha Buyers
	database.Conn.Exec("INSERT INTO creators (creator_address, success_count, is_gold) VALUES ('GoldCreator', 10, TRUE)")
	database.Conn.Exec("INSERT INTO alpha_wallets (wallet_address) VALUES ('Alpha1'), ('Alpha2'), ('Alpha3'), ('Alpha4')")

	// Simulate Mint Event
	creator := "GoldCreator"
	mint := "BVYj2HpHsFsvPNTuEvGmL6tsRwywmQGyEUpAwkwnX8Xq"
	alphas := []string{"Alpha1", "Alpha2", "Alpha3", "Alpha4"}

	score, _ := scorer.CalculateScore(creator, mint, alphas)
	if score < 80 {
		t.Errorf("expected high score (>= 80), got %d", score)
	}

	err := executor.ExecuteBuy(mint, score)
	if err != nil {
		t.Errorf("smoke test buy failed: %v", err)
	}

	// Verify trade
	var count int
	err = database.Conn.QueryRow("SELECT COUNT(*) FROM trades").Scan(&count)
	if err != nil {
		t.Fatalf("failed to query trades: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 trade, got %d", count)
	}
}
