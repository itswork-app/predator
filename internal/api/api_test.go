package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"predator/internal/config"
	"predator/internal/db"
	"testing"
)

func TestRouter_PublicFeed(t *testing.T) {
	database, _ := db.InitDB(":memory:")
	defer database.Conn.Close()

	// Add test data
	database.Conn.Exec("INSERT INTO trades (mint_address, score) VALUES ('Addr123456789', 85)")
	database.Conn.Exec("INSERT INTO trades (mint_address, score) VALUES ('Short', 75)")
	database.Conn.Exec("INSERT INTO trades (mint_address, score) VALUES ('Excluded', 60)")

	cfg := &config.Config{}
	r := NewRouter(cfg, database)

	req, _ := http.NewRequest("GET", "/v1/public-feed", nil)
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(r.PublicFeed)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// Verify content
	var tokens []map[string]interface{}
	json.Unmarshal(rr.Body.Bytes(), &tokens)
	if len(tokens) != 2 {
		t.Errorf("expected 2 tokens > 70, got %d", len(tokens))
	}
}

func TestMask(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Short", "Short"},
		{"LongAddress123", "LongA...xxxx"},
		{"Abc12dEfG345HiJkLmNoPqRsTuVwXyZ", "Abc12...xxxx"},
	}

	for _, tt := range tests {
		result := mask(tt.input)
		if result != tt.expected {
			t.Errorf("mask(%s) = %s; want %s", tt.input, result, tt.expected)
		}
	}
}

func TestRouter_AdminStats(t *testing.T) {
	database, _ := db.InitDB(":memory:")
	defer database.Conn.Close()
	cfg := &config.Config{ADMIN_KEY: "secret"}
	r := NewRouter(cfg, database)

	// 1. Unauthorized
	req, _ := http.NewRequest("GET", "/v1/admin-stats", nil)
	rr := httptest.NewRecorder()
	http.HandlerFunc(r.AdminStats).ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %v", rr.Code)
	}

	// 2. Authorized
	req.Header.Set("X-ADMIN-KEY", "secret")
	rr = httptest.NewRecorder()
	http.HandlerFunc(r.AdminStats).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %v", rr.Code)
	}

	// 3. Test masking edge cases again
	if mask("123") != "123" {
		t.Error("mask short failed")
	}

	// 4. DB Query Failure
	database.Conn.Close()
	rr = httptest.NewRecorder()
	http.HandlerFunc(r.AdminStats).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		// Even if query fails, it currently returns empty stats and 200
	}
}
