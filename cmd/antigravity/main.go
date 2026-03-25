package main

import (
	"log"
	"predator/internal/api"
	"predator/internal/config"
	"predator/internal/db"
	"predator/internal/engine"
	"predator/internal/ingestor"
	"predator/internal/telegram"
)

func main() {
	log.Println("--- PROJECT ANTIGRAVITY (v2.8) STARTING ---")

	// 1. Load Config
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// 2. Initialize DB
	database, err := db.InitDB(cfg.DB_PATH)
	if err != nil {
		log.Fatalf("failed to init db: %v", err)
	}

	// 3. Initialize Components
	pumper := ingestor.NewPumper()
	alphaTracker := engine.NewAlphaTracker(database)
	scorer := engine.NewScorer(database)
	executor := engine.NewExecutor(cfg, database)
	wealthManager := engine.NewWealthManager(database)
	broadcaster := telegram.NewBot(cfg, database)
	router := api.NewRouter(cfg, database)

	// 4. Start Dashboard API (in routine)
	go func() {
		if err := router.Serve(); err != nil {
			log.Printf("API error: %v", err)
		}
	}()

	// 5. Start Telegram Bot (in routine)
	go broadcaster.Start()

	// 6. Start Ingestion & Orchestration
	log.Println("Starting WebSocket listener...")
	go func() {
		if err := pumper.Start(); err != nil {
			log.Printf("Pumper error: %v", err)
		}
	}()

	// Event Loop
	for event := range pumper.Events {
		if event.IsMigration {
			// Mocking top 10 buyers for migration
			buyers := []string{"Alpha1", "Alpha2", "Alpha3"}
			alphaTracker.ProcessMigration(event.MintAddress, buyers, event.Creator)
			continue
		}

		if event.Type == "mint" {
			score, _ := scorer.CalculateScore(event.Creator, event.MintAddress, nil)
			log.Printf("New Mint: %s | Score: %d", event.MintAddress, score)

			if score > 80 {
				if err := executor.ExecuteBuy(event.MintAddress, score); err == nil {
					// Successful buy, queue public alert
					go broadcaster.PostAlert(event.MintAddress, score)
				}
			}
		}

		// Simulated Trade Profit (for demonstration)
		// wealthManager.ProcessProfit(event.MintAddress, 0.2)
	}
}
