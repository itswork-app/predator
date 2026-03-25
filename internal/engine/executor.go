package engine

import (
	"fmt"
	"log"
	"predator/internal/config"
	"predator/internal/db"
)

type Executor struct {
	Config *config.Config
	DB     *db.Database
}

func NewExecutor(cfg *config.Config, database *db.Database) *Executor {
	return &Executor{
		Config: cfg,
		DB:     database,
	}
}

func (e *Executor) ExecuteBuy(mintAddress string, score int) error {
	if score < 80 {
		return nil
	}

	// 1. Check Daily Drawdown
	if err := e.CheckDrawdown(); err != nil {
		return fmt.Errorf("drawdown limit reached: %w", err)
	}

	log.Printf("Executing 0.1 SOL Buy for %s (Score: %d) via Jito Bundle", mintAddress, score)

	// Mock Jito Bundle execution
	// In a real implementation, we would use a Solana client and Jito RPC
	txHash := "H3...JitoTxHash"
	log.Printf("Successfully bought %s. Tx Hash: %s", mintAddress, txHash)

	// Save trade to DB
	_, err := e.DB.Conn.Exec(`
		INSERT INTO trades (mint_address, buy_price_sol)
		VALUES (?, 0.1)
	`, mintAddress)
	if err != nil {
		return fmt.Errorf("failed to save trade: %w", err)
	}

	return nil
}

func (e *Executor) CheckDrawdown() error {
	var tradingCapital float64
	var cumulativePNL float64

	err := e.DB.Conn.QueryRow("SELECT value FROM system_stats WHERE key = 'trading_capital'").Scan(&tradingCapital)
	if err != nil {
		return err
	}

	err = e.DB.Conn.QueryRow("SELECT value FROM system_stats WHERE key = 'cumulative_pnl'").Scan(&cumulativePNL)
	if err != nil {
		return err
	}

	maxLoss := tradingCapital * 0.15
	if cumulativePNL < -maxLoss {
		return fmt.Errorf("15%% daily drawdown limit hit (Current PNL: %.4f SOL)", cumulativePNL)
	}

	return nil
}
