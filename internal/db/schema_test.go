package db

import (
	"testing"
)

func TestInitDB(t *testing.T) {
	database, err := InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	defer database.Conn.Close()

	if database.Conn == nil {
		t.Fatal("expected non-nil database connection")
	}

	// Verify tables exist
	tables := []string{"alpha_wallets", "creators", "trades", "system_stats"}
	for _, table := range tables {
		var name string
		err := database.Conn.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&name)
		if err != nil {
			t.Errorf("table %s not found: %v", table, err)
		}
	}

	// Verify default stats
	var count int
	err = database.Conn.QueryRow("SELECT COUNT(*) FROM system_stats").Scan(&count)
	if err != nil {
		t.Fatalf("failed to query system_stats: %v", err)
	}
	if count != 3 {
		t.Errorf("expected 3 system stats, got %d", count)
	}

	// Test invalid path
	_, err = InitDB("/invalid/path/test.db")
	if err == nil {
		t.Error("expected error for invalid path, got nil")
	}

	// Test createTables with closed DB
	database.Conn.Close()
	err = createTables(database.Conn)
	if err == nil {
		t.Error("expected error for createTables on closed DB, got nil")
	}

	// Test InitDB failure (simulated by invalid driver or path)
	_, err = InitDB("/root/no_access.db")
	if err == nil {
		t.Error("expected error for root path, got nil")
	}
}
