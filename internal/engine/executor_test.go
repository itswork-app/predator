package engine

import (
	"context"
	"fmt"
	"predator/internal/config"
	"predator/internal/db"
	"testing"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

type MockSolanaRPC struct {
	GetRecentBlockhashFunc func(ctx context.Context, commitment rpc.CommitmentType) (out *rpc.GetRecentBlockhashResult, err error)
	SendTransactionFunc    func(ctx context.Context, tx *solana.Transaction) (signature solana.Signature, err error)
}

func (m *MockSolanaRPC) GetRecentBlockhash(ctx context.Context, commitment rpc.CommitmentType) (out *rpc.GetRecentBlockhashResult, err error) {
	if m.GetRecentBlockhashFunc != nil {
		return m.GetRecentBlockhashFunc(ctx, commitment)
	}
	return &rpc.GetRecentBlockhashResult{
		Value: &rpc.BlockhashResult{
			Blockhash: solana.Hash{1, 2, 3},
		},
	}, nil
}

func (m *MockSolanaRPC) SendTransaction(ctx context.Context, tx *solana.Transaction) (signature solana.Signature, err error) {
	if m.SendTransactionFunc != nil {
		return m.SendTransactionFunc(ctx, tx)
	}
	return solana.Signature{1, 2, 3}, nil
}

func TestExecutor_ExecuteBuy(t *testing.T) {
	database, _ := db.InitDB(":memory:")
	defer database.Conn.Close()
	// Use a valid Base58 private key format for testing (32 bytes or more)
	dummyKey := "26moE4dZ81HM2HTDfbQ9c12rr53HdvEG9NmG2n6m5vTkGn4SfAeh9eqf18xQeWVJPpCb6NgKEQzL8jPMbhFE7WLP"
	cfg := &config.Config{PRIVATE_KEY: dummyKey, RPC_URL: "https://api.mainnet-beta.solana.com"}
	exec := NewExecutor(cfg, database)
	exec.RPC = &MockSolanaRPC{} // Use Mock

	// 1. Low score (no buy)
	err := exec.ExecuteBuy("BVYj2HpHsFsvPNTuEvGmL6tsRwywmQGyEUpAwkwnX8Xq", 70)
	if err != nil {
		t.Errorf("expected nil error for low score, got %v", err)
	}

	// 2. High score (buy)
	err = exec.ExecuteBuy("BVYj2HpHsFsvPNTuEvGmL6tsRwywmQGyEUpAwkwnX8Xq", 85)
	if err != nil {
		t.Errorf("expected buy success, got %v", err)
	}

	// 3. RPC Error during buy
	exec.RPC = &MockSolanaRPC{
		GetRecentBlockhashFunc: func(ctx context.Context, commitment rpc.CommitmentType) (*rpc.GetRecentBlockhashResult, error) {
			return nil, fmt.Errorf("rpc failure")
		},
	}
	err = exec.ExecuteBuy("BVYj2HpHsFsvPNTuEvGmL6tsRwywmQGyEUpAwkwnX8Xq", 85)
	if err == nil {
		t.Error("expected RPC error, got nil")
	}

	// 4. DB Error during buy
	exec.RPC = &MockSolanaRPC{} // Reset RPC
	database.Conn.Close()
	err = exec.ExecuteBuy("BVYj2HpHsFsvPNTuEvGmL6tsRwywmQGyEUpAwkwnX8Xq", 85)
	if err == nil {
		t.Error("expected DB error, got nil")
	}
}

func TestExecutor_CheckDrawdown_Error(t *testing.T) {
	database, _ := db.InitDB(":memory:")
	database.Conn.Close()
	exec := NewExecutor(&config.Config{}, database)
	err := exec.CheckDrawdown()
	if err == nil {
		t.Error("expected error on closed DB, got nil")
	}
}

func TestExecutor_CheckDrawdown(t *testing.T) {
	database, _ := db.InitDB(":memory:")
	defer database.Conn.Close()
	exec := NewExecutor(&config.Config{}, database)

	// Happy path
	err := exec.CheckDrawdown()
	if err != nil {
		t.Errorf("expected no drawdown, got %v", err)
	}

	// Hit drawdown limit
	database.Conn.Exec("UPDATE system_stats SET value = -0.35 WHERE key = 'cumulative_pnl'") // 0.35 > 15% of 2.0 (0.3)
	err = exec.CheckDrawdown()
	if err == nil {
		t.Error("expected drawdown error, got nil")
	}
}
