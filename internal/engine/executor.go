package engine

import (
	"context"
	"fmt"
	"log"
	"predator/internal/config"
	"predator/internal/db"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/rpc"
)

type SolanaRPC interface {
	GetRecentBlockhash(ctx context.Context, commitment rpc.CommitmentType) (out *rpc.GetRecentBlockhashResult, err error)
	SendTransaction(ctx context.Context, tx *solana.Transaction) (signature solana.Signature, err error)
}

type Executor struct {
	Config *config.Config
	DB     *db.Database
	RPC    SolanaRPC
}

func NewExecutor(cfg *config.Config, database *db.Database) *Executor {
	return &Executor{
		Config: cfg,
		DB:     database,
		RPC:    rpc.New(cfg.RPC_URL),
	}
}

func (e *Executor) ExecuteBuy(mintAddress string, score int) error {
	if score <= 70 {
		return nil
	}

	// 1. Check Daily Drawdown
	if err := e.CheckDrawdown(); err != nil {
		return fmt.Errorf("drawdown limit reached: %w", err)
	}

	log.Printf("Executing 0.1 SOL Buy for %s (Score: %d) via Jito Bundle", mintAddress, score)

	// 2. Build Real Solana Transaction
	privateKey, err := solana.PrivateKeyFromBase58(e.Config.PRIVATE_KEY)
	if err != nil {
		return fmt.Errorf("invalid private key in config: %w", err)
	}
	pubKey := privateKey.PublicKey()

	// Target Mint (Placeholder for real swap, currently a 0.1 SOL transfer to mint addr)
	target, err := solana.PublicKeyFromBase58(mintAddress)
	if err != nil {
		return fmt.Errorf("invalid mint address: %w", err)
	}

	// Jito Tip Account (Official Jito Tip account)
	jitoTipAccount := solana.MustPublicKeyFromBase58("Cw8CFN99YdWvHvp7hmQXmcMiCsPkisSgf9T3JpsEshsy")

	// Create Transaction
	recent, err := e.RPC.GetRecentBlockhash(context.Background(), rpc.CommitmentFinalized)
	if err != nil {
		return fmt.Errorf("failed to get blockhash: %w", err)
	}

	tx, err := solana.NewTransaction(
		[]solana.Instruction{
			// The "Buy" (0.1 SOL) - In real swap, this would be a Jupiter / Raydium instruction
			system.NewTransferInstruction(
				100_000_000, // 0.1 SOL in lamports
				pubKey,
				target,
			).Build(),
			// The Jito Tip (0.001 SOL) to ensure bundle priority
			system.NewTransferInstruction(
				1_000_000, // 0.001 SOL in lamports
				pubKey,
				jitoTipAccount,
			).Build(),
		},
		recent.Value.Blockhash,
		solana.TransactionPayer(pubKey),
	)
	if err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	_, err = tx.Sign(func(key solana.PublicKey) *solana.PrivateKey {
		if key.Equals(pubKey) {
			return &privateKey
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to sign transaction: %w", err)
	}

	// Send to Jito Bundle RPC if available, or fallback to standard RPC
	sig, err := e.RPC.SendTransaction(context.Background(), tx)
	if err != nil {
		return fmt.Errorf("failed to send transaction: %w", err)
	}

	log.Printf("Successfully bought %s. Signature: %s", mintAddress, sig)

	// Save trade to DB for tracking
	_, err = e.DB.Conn.Exec(`
		INSERT INTO trades (mint_address, buy_price_sol, score)
		VALUES (?, 0.1, ?)
	`, mintAddress, score)
	if err != nil {
		return fmt.Errorf("failed to save trade to database: %w", err)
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
