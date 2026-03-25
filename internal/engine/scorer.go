package engine

import (
	"database/sql"
	"log"
	"predator/internal/db"
)

type Scorer struct {
	DB *db.Database
}

func NewScorer(database *db.Database) *Scorer {
	return &Scorer{DB: database}
}

func (s *Scorer) CalculateScore(creatorAddress string, mintAddress string, currentBuyers []string) (int, error) {
	score := 0

	// 1. Creator Reputation (up to 50 points)
	var isGold bool
	var successCount int
	err := s.DB.Conn.QueryRow("SELECT is_gold, success_count FROM creators WHERE creator_address = ?", creatorAddress).Scan(&isGold, &successCount)
	if err != nil && err != sql.ErrNoRows {
		log.Printf("error querying creator %s: %v", creatorAddress, err)
	}

	if isGold {
		score += 40
	} else if successCount > 0 {
		score += 15 * successCount
		if score > 40 {
			score = 40
		}
	}

	// 2. Alpha Wallet inflow (up to 60 points)
	alphaCount := 0
	for _, buyer := range currentBuyers {
		var exists bool
		err := s.DB.Conn.QueryRow("SELECT EXISTS(SELECT 1 FROM alpha_wallets WHERE wallet_address = ?)", buyer).Scan(&exists)
		if err == nil && exists {
			alphaCount++
		}
	}

	score += alphaCount * 10
	if score > 100 {
		score = 100
	}

	return score, nil
}
