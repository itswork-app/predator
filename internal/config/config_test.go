package config

import (
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	os.Setenv("RPC_URL", "https://api.mainnet-beta.solana.com")
	os.Setenv("PRIVATE_KEY", "test-key")
	os.Setenv("ADMIN_KEY", "admin-123")
	os.Setenv("TELEGRAM_TOKEN", "tg-token")
	os.Setenv("OWNER_ID", "owner-456")
	os.Setenv("DB_PATH", ":memory:")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.RPC_URL != "https://api.mainnet-beta.solana.com" {
		t.Errorf("expected RPC_URL, got %s", cfg.RPC_URL)
	}
	if cfg.PRIVATE_KEY != "test-key" {
		t.Errorf("expected PRIVATE_KEY, got %s", cfg.PRIVATE_KEY)
	}
	if cfg.DB_PATH != ":memory:" {
		t.Errorf("expected DB_PATH, got %s", cfg.DB_PATH)
	}
}
