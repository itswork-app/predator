package engine

import (
	"fmt"
	"os"
	"predator/internal/db"
	"sync"
	"testing"
)

func TestEngine_StressConcurrency(t *testing.T) {
	tmpDB := "/tmp/stress_test.db"
	database, err := db.InitDB(tmpDB)
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	defer database.Conn.Close()
	defer os.Remove(tmpDB)
	
	scorer := NewScorer(database)
	
	var wg sync.WaitGroup
	numRequests := 100
	
	for i := 0; i < numRequests; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			creator := fmt.Sprintf("Creator_%d", id%10)
			mint := fmt.Sprintf("Mint_%d", id)
			_, _ = scorer.CalculateScore(creator, mint, nil)
		}(i)
	}
	
	wg.Wait()
}
