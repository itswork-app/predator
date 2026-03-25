package engine

import (
	"predator/internal/db"
	"testing"
)

func TestScorer_CalculateScore(t *testing.T) {
	database, _ := db.InitDB(":memory:")
	defer database.Conn.Close()
	s := NewScorer(database)

	creator := "Creator1"
	mint := "Mint1"

	// 1. Initial score (0)
	score, _ := s.CalculateScore(creator, mint, nil)
	if score != 0 {
		t.Errorf("expected score 0, got %d", score)
	}

	// 2. Add Alpha Buyer
	database.Conn.Exec("INSERT INTO alpha_wallets (wallet_address) VALUES ('Alpha1')")
	score, _ = s.CalculateScore(creator, mint, []string{"Alpha1"})
	if score != 10 {
		t.Errorf("expected score 10, got %d", score)
	}

	// 3. Make Creator Gold
	database.Conn.Exec("INSERT INTO creators (creator_address, success_count, is_gold) VALUES (?, 3, TRUE)", creator)
	score, _ = s.CalculateScore(creator, mint, []string{"Alpha1"})
	if score != 50 { // 40 (gold) + 10 (alpha)
		t.Errorf("expected score 50, got %d", score)
	}

	// 4. Max Score
	database.Conn.Exec("INSERT INTO alpha_wallets (wallet_address) VALUES ('A2'), ('A3'), ('A4'), ('A5'), ('A6'), ('A7')")
	score, _ = s.CalculateScore(creator, mint, []string{"A1", "A2", "A3", "A4", "A5", "A6", "A7"})
	if score != 100 {
		t.Errorf("expected score 100, got %d", score)
	}

	// 5. Query Failure
	database.Conn.Close()
	_, err := s.CalculateScore(creator, mint, nil)
	if err == nil {
		t.Error("expected error on closed DB, got nil")
	}
}
