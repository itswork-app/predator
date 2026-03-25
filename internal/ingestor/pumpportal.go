package ingestor

import (
	"encoding/json"
	"fmt"
	"log"
	"net/url"

	"github.com/gorilla/websocket"
)

type Event struct {
	Type        string `json:"type"`
	MintAddress string `json:"mint_address"`
	Trader      string `json:"trader"`
	IsMigration bool   `json:"is_migration"`
	Creator     string `json:"creator"`
}

type Pumper struct {
	Events chan Event
	Dial   func(url string) (WebsocketConn, error)
}

type WebsocketConn interface {
	WriteJSON(v interface{}) error
	ReadMessage() (int, []byte, error)
	Close() error
}

func NewPumper() *Pumper {
	return &Pumper{
		Events: make(chan Event, 100),
		Dial: func(u string) (WebsocketConn, error) {
			c, _, err := websocket.DefaultDialer.Dial(u, nil)
			return c, err
		},
	}
}

func (p *Pumper) Start() error {
	u := url.URL{Scheme: "wss", Host: "pumpportal.fun", Path: "/events"}
	log.Printf("connecting to %s", u.String())

	c, err := p.Dial(u.String())
	if err != nil {
		return fmt.Errorf("dial: %w", err)
	}
	defer c.Close()

	// Subscribe to mints and trades
	subscribe := map[string]interface{}{
		"method": "subscribeNewToken",
	}
	if err := c.WriteJSON(subscribe); err != nil {
		return err
	}

	subscribeTrades := map[string]interface{}{
		"method": "subscribeTokenTrade",
	}
	if err := c.WriteJSON(subscribeTrades); err != nil {
		return err
	}

	for {
		_, message, err := c.ReadMessage()
		if err != nil {
			log.Println("read:", err)
			return err
		}

		p.HandleMessage(message)
	}
}

func (p *Pumper) HandleMessage(message []byte) {
	var event Event
	if err := json.Unmarshal(message, &event); err != nil {
		log.Println("unmarshal:", err)
		return
	}

	p.Events <- event
}
