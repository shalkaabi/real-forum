package websocket

import (
	"encoding/json"
	"sync"
)

type Hub struct {
	Clients    map[string]*Client
	Register   chan *Client
	Unregister chan *Client
	mu         sync.RWMutex
}

var activeHub *Hub

func NewHub() *Hub {
	hub := &Hub{
		Clients:    make(map[string]*Client),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
	}
	activeHub = hub
	return hub
}

func GetHub() *Hub {
	return activeHub
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			h.Clients[client.UserID] = client
			h.mu.Unlock()
			h.BroadcastPresence(client.UserID, true)

		case client := <-h.Unregister:
			h.mu.Lock()
			delete(h.Clients, client.UserID)
			h.mu.Unlock()
			close(client.Send)
			h.BroadcastPresence(client.UserID, false)
		}
	}
}

func (h *Hub) IsOnline(userID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.Clients[userID]
	return ok
}

func (h *Hub) SendToUser(userID string, payload interface{}) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}

	h.mu.RLock()
	client, ok := h.Clients[userID]
	h.mu.RUnlock()
	if !ok {
		return
	}

	select {
	case client.Send <- data:
	default:
	}
}

func (h *Hub) SendToUsers(userIDs []string, payload interface{}) {
	sent := map[string]bool{}
	for _, userID := range userIDs {
		if userID == "" || sent[userID] {
			continue
		}
		sent[userID] = true
		h.SendToUser(userID, payload)
	}
}

func (h *Hub) BroadcastPresence(userID string, online bool) {
	data, err := json.Marshal(map[string]interface{}{
		"type":    "presence",
		"user_id": userID,
		"online":  online,
	})
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, client := range h.Clients {
		select {
		case client.Send <- data:
		default:
		}
	}
}
