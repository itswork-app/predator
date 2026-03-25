package engine

import (
	"predator/internal/config"
	"predator/internal/db"
	"testing"
)

func BenchmarkScorer_CalculateScore(b *testing.B) {
	database, _ := db.InitDB(":memory:")
	defer database.Conn.Close()
	s := NewScorer(database)
	
	database.Conn.Exec("INSERT INTO creators (creator_address, success_count, is_gold) VALUES ('C1', 5, TRUE)")
	database.Conn.Exec("INSERT INTO alpha_wallets (wallet_address) VALUES ('A1')")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = s.CalculateScore("C1", "M1", []string{"A1"})
	}
}

func BenchmarkExecutor_CheckDrawdown(b *testing.B) {
	database, _ := db.InitDB(":memory:")
	defer database.Conn.Close()
	exec := NewExecutor(&config.Config{}, database)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = exec.CheckDrawdown()
	}
}
