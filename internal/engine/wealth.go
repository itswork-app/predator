package engine

import (
	"log"
	"predator/internal/db"
)

type WealthManager struct {
	DB *db.Database
}

func NewWealthManager(database *db.Database) *WealthManager {
	return &WealthManager{DB: database}
}

func (wm *WealthManager) ProcessProfit(mintAddress string, profit float64) {
	log.Printf("Processing %.4f SOL profit for %s", profit, mintAddress)

	var toReserve float64
	var toCapital float64

	// Jackpot Rule (70/30) if profit > 5x (Assuming 0.1 SOL buy, so > 0.5 profit)
	if profit > 0.5 {
		log.Printf("Jackpot Rule triggered (+5x profit)!")
		toReserve = profit * 0.70
		toCapital = profit * 0.30
	} else {
		// 50/50 Siphon
		toReserve = profit * 0.50
		toCapital = profit * 0.50
	}

	// Update DB
	tx, err := wm.DB.Conn.Begin()
	if err != nil {
		log.Printf("failed to begin transaction: %v", err)
		return
	}
	defer tx.Rollback()

	_, _ = tx.Exec("UPDATE system_stats SET value = value + ? WHERE key = 'daily_reserve'", toReserve)
	_, _ = tx.Exec("UPDATE system_stats SET value = value + ? WHERE key = 'trading_capital'", toCapital)
	_, _ = tx.Exec("UPDATE system_stats SET value = value + ? WHERE key = 'cumulative_pnl'", profit)
	
	_, _ = tx.Exec("UPDATE trades SET sell_price_sol = buy_price_sol + ?, profit_sol = ? WHERE mint_address = ?", profit, profit, mintAddress)

	if err := tx.Commit(); err != nil {
		log.Printf("failed to commit wealth transaction: %v", err)
	}

	log.Printf("Distributed profit: Reserve: %.4f, Capital: %.4f", toReserve, toCapital)
}
