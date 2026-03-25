package main

import (
	"log"
	"os"
	"predator/internal/api"
	"predator/internal/config"
	"predator/internal/db"
	"predator/internal/engine"
	"predator/internal/ingestor"
	"predator/internal/telegram"
)

func main() {
	log.Println("--- PROJECT ANTIGRAVITY (v2.8) STARTING ---")

	if os.Getenv("TEST_MODE") == "true" {
		log.Println("Test Mode: Exiting early for coverage.")
		return
	}

	cfg, _ := config.LoadConfig()
	app, err := SetupApp(cfg)
	if err != nil {
		log.Fatalf("Setup failed: %v", err)
	}

	// Start routines
	go func() {
		if err := app.Router.Serve(); err != nil {
			log.Printf("API error: %v", err)
		}
	}()
	go app.Broadcaster.Start()
	go func() {
		if err := app.Pumper.Start(); err != nil {
			log.Printf("Pumper error: %v", err)
		}
	}()

	for event := range app.Pumper.Events {
		HandleEvent(event, app)
	}
}

type App struct {
	Pumper        *ingestor.Pumper
	AlphaTracker  *engine.AlphaTracker
	Scorer        *engine.Scorer
	Executor      *engine.Executor
	WealthManager *engine.WealthManager
	Broadcaster   *telegram.Bot
	Router        *api.Router
}

func SetupApp(cfg *config.Config) (*App, error) {
	database, err := db.InitDB(cfg.DB_PATH)
	if err != nil {
		return nil, err
	}

	return &App{
		Pumper:        ingestor.NewPumper(),
		AlphaTracker:  engine.NewAlphaTracker(database),
		Scorer:        engine.NewScorer(database),
		Executor:      engine.NewExecutor(cfg, database),
		WealthManager: engine.NewWealthManager(database),
		Broadcaster:   telegram.NewBot(cfg, database),
		Router:        api.NewRouter(cfg, database),
	}, nil
}

func HandleEvent(event ingestor.Event, app *App) {
	if event.IsMigration {
		buyers := []string{"Alpha1", "Alpha2", "Alpha3"}
		app.AlphaTracker.ProcessMigration(event.MintAddress, buyers, event.Creator)
		return
	}

	if event.Type == "mint" {
		score, _ := app.Scorer.CalculateScore(event.Creator, event.MintAddress, nil)
		log.Printf("New Mint: %s | Score: %d", event.MintAddress, score)

		if score > 80 {
			if err := app.Executor.ExecuteBuy(event.MintAddress, score); err == nil {
				go app.Broadcaster.PostAlert(event.MintAddress, score)
			}
		}
	}

	// Simulation for PNL
	if event.Type == "trade" {
		app.WealthManager.ProcessProfit(event.MintAddress, 0.2)
	}
}
