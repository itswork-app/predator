package engine

import (
	"predator/internal/config"
	"predator/internal/db"
	"testing"
)

func TestEngine_Smoke(t *testing.T) {
	database, _ := db.InitDB(":memory:")
	defer database.Conn.Close()
	
	cfg := &config.Config{OWNER_ID: "owner-1"}
	scorer := NewScorer(database)
	executor := NewExecutor(cfg, database)
	
	// Setup Gold Creator and Alpha Buyers
	database.Conn.Exec("INSERT INTO creators (creator_address, success_count, is_gold) VALUES ('GoldCreator', 10, TRUE)")
	database.Conn.Exec("INSERT INTO alpha_wallets (wallet_address) VALUES ('Alpha1'), ('Alpha2'), ('Alpha3'), ('Alpha4')")
	
	// Simulate Mint Event
	creator := "GoldCreator"
	mint := "MoonToken_123"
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
