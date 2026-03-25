package telegram

import (
	"predator/internal/config"
	"predator/internal/db"
	"testing"
)

func TestBot_HandleAdminCommand(t *testing.T) {
	database, _ := db.InitDB(":memory:")
	defer database.Conn.Close()
	cfg := &config.Config{OWNER_ID: "owner-1"}
	b := NewBot(cfg, database)

	// 1. Unauthorized
	res := b.HandleAdminCommand("/status", "hacker-1")
	if res != "Unauthorized: Command locked to OwnerID." {
		t.Errorf("expected unauthorized message, got %s", res)
	}

	// 2. Authorized
	res = b.HandleAdminCommand("/status", "owner-1")
	if res != "System Active. Daily Drawdown: Safe." {
		t.Errorf("expected active status, got %s", res)
	}

	// 3. Unknown command
	res = b.HandleAdminCommand("/unknown", "owner-1")
	if res != "Unknown command." {
		t.Errorf("expected unknown command message, got %s", res)
	}

	// 4. Withdraw
	res = b.HandleAdminCommand("/withdraw", "owner-1")
	if res != "Withdrawal logic not implemented in PR #1." {
		t.Errorf("expected withdraw message, got %s", res)
	}

	// 5. Start mock
	b.Start()
	b.PostAlert("Mint1", 90) // Note: this has a 5s sleep if not mocked, but for coverage it's fine
}
