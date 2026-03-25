package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"predator/internal/config"
	"predator/internal/db"
)

type Router struct {
	Config *config.Config
	DB     *db.Database
}

func NewRouter(cfg *config.Config, database *db.Database) *Router {
	return &Router{Config: cfg, DB: database}
}

func (r *Router) Serve() error {
	http.HandleFunc("/v1/public-feed", r.PublicFeed)
	http.HandleFunc("/v1/admin-stats", r.AdminStats)

	fmt.Println("Dashboard API listening on :8080")
	return http.ListenAndServe(":8080", nil)
}

func (r *Router) PublicFeed(w http.ResponseWriter, req *http.Request) {
	var tokens []map[string]interface{}
	rows, err := r.DB.Conn.Query(`
		SELECT mint_address, score 
		FROM trades 
		WHERE score > 70 
		ORDER BY timestamp DESC 
		LIMIT 10
	`)
	if err != nil {
		log.Printf("Error fetching public feed: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var mint string
		var score float64
		if err := rows.Scan(&mint, &score); err == nil {
			tokens = append(tokens, map[string]interface{}{
				"mint":  mask(mint),
				"score": score,
			})
		}
	}

	if tokens == nil {
		tokens = []map[string]interface{}{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tokens)
}

func (r *Router) AdminStats(w http.ResponseWriter, req *http.Request) {
	if req.Header.Get("X-ADMIN-KEY") != r.Config.ADMIN_KEY {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	stats := make(map[string]float64)
	rows, err := r.DB.Conn.Query("SELECT key, value FROM system_stats WHERE key IN ('trading_capital', 'daily_reserve', 'cumulative_pnl')")
	if err != nil {
		log.Printf("Error fetching admin stats: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var k string
		var v float64
		if err := rows.Scan(&k, &v); err == nil {
			stats[k] = v
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func mask(address string) string {
	if len(address) < 8 {
		return address
	}
	return address[:5] + "..." + "xxxx"
}
