package ingestor

import (
	"testing"
	"time"
)

func TestNewPumper(t *testing.T) {
	p := NewPumper()
	if p.Events == nil {
		t.Fatal("expected non-nil events channel")
	}
	if cap(p.Events) != 100 {
		t.Errorf("expected channel capacity 100, got %d", cap(p.Events))
	}
}

func TestEventStructure(t *testing.T) {
	e := Event{
		Type:        "mint",
		MintAddress: "Mint1",
		Trader:      "Trader1",
		IsMigration: false,
		Creator:     "Creator1",
	}
	if e.Type != "mint" {
		t.Errorf("expected type mint, got %s", e.Type)
	}
}

func TestPumper_Start_FullMock(t *testing.T) {
	p := NewPumper()
	mock := &MockConn{
		ReadData: [][]byte{
			[]byte(`{"type":"mint","mint_address":"abc"}`),
		},
	}
	p.Dial = func(u string) (WebsocketConn, error) {
		return mock, nil
	}

	// Start in routine to handle the block
	go p.Start()

	select {
	case e := <-p.Events:
		if e.MintAddress != "abc" {
			t.Errorf("expected abc, got %s", e.MintAddress)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for event")
	}
}

func TestPumper_HandleMessage(t *testing.T) {
	p := NewPumper()
	msg := []byte(`{"type":"mint","mint_address":"abc"}`)

	go p.HandleMessage(msg)

	select {
	case e := <-p.Events:
		if e.MintAddress != "abc" {
			t.Errorf("expected abc, got %s", e.MintAddress)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("timeout waiting for event")
	}

	// Invalid JSON
	p.HandleMessage([]byte(`{invalid`))

	// Migration event
	p.HandleMessage([]byte(`{"is_migration":true, "mint_address":"mig"}`))
}
