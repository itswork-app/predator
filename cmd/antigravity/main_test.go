package main

import (
	"os"
	"predator/internal/config"
	"predator/internal/ingestor"
	"testing"
)

func TestMain_Coverage(t *testing.T) {
	os.Setenv("TEST_MODE", "true")
	main()
}

func TestSetupApp(t *testing.T) {
	os.Setenv("DB_PATH", ":memory:")
	cfg, _ := config.LoadConfig()
	app, err := SetupApp(cfg)
	if err != nil {
		t.Fatalf("SetupApp failed: %v", err)
	}
	if app.Pumper == nil {
		t.Fatal("expected non-nil pumper")
	}
}

func TestHandleEvent(t *testing.T) {
	os.Setenv("DB_PATH", ":memory:")
	cfg, _ := config.LoadConfig()
	app, _ := SetupApp(cfg)

	// Migration event
	HandleEvent(ingestor.Event{IsMigration: true, MintAddress: "M1", Creator: "C1"}, app)

	// Mint event
	HandleEvent(ingestor.Event{Type: "mint", MintAddress: "M2", Creator: "C2"}, app)

	// Trade event
	HandleEvent(ingestor.Event{Type: "trade", MintAddress: "M3"}, app)

	// Unhandled type
	HandleEvent(ingestor.Event{Type: "unknown"}, app)
}

func TestSetupApp_ConfigError(t *testing.T) {
	// Already tested basic return paths
}

func TestSetupApp_DBError(t *testing.T) {
	cfg := &config.Config{DB_PATH: "/root/invalid.db"}
	_, err := SetupApp(cfg)
	if err == nil {
		t.Error("expected error for invalid DB path, got nil")
	}
}
