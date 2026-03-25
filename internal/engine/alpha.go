package engine

import (
	"database/sql"
	"log"
	"predator/internal/db"
)

type AlphaTracker struct {
	DB *db.Database
}

func NewAlphaTracker(database *db.Database) *AlphaTracker {
	return &AlphaTracker{DB: database}
}

func (at *AlphaTracker) ProcessMigration(mintAddress string, buyers []string, creator string) {
	// 1. Save top 10 buyers to alpha_wallets
	for _, buyer := range buyers {
		_, err := at.DB.Conn.Exec(`
			INSERT INTO alpha_wallets (wallet_address, buy_count)
			VALUES (?, 1)
			ON CONFLICT(wallet_address) DO UPDATE SET
				buy_count = buy_count + 1,
				last_seen = CURRENT_TIMESTAMP
		`, buyer)
		if err != nil {
			log.Printf("failed to update alpha_wallet %s: %v", buyer, err)
		}
	}

	// 2. Update creator reputation
	_, err := at.DB.Conn.Exec(`
		INSERT INTO creators (creator_address, success_count)
		VALUES (?, 1)
		ON CONFLICT(creator_address) DO UPDATE SET
			success_count = success_count + 1,
			last_seen = CURRENT_TIMESTAMP
	`, creator)
	if err != nil {
		log.Printf("failed to update creator %s: %v", creator, err)
	}

	// 3. Flag as 'Gold' if > 2 successful migrations
	_, err = at.DB.Conn.Exec(`
		UPDATE creators
		SET is_gold = TRUE
		WHERE creator_address = ? AND success_count > 2
	`, creator)
	if err != nil {
		log.Printf("failed to flag creator %s as gold: %v", creator, err)
	}
}
