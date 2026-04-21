package websocket

import (
	"encoding/json"
	"sync"
)

type Hub struct {
	Clients map[string]map[*Client]bool
	// Register and Unregister are channels used to safely send connection
	// events into the hub goroutine.
	Register   chan *Client
	Unregister chan *Client
	mu         sync.RWMutex
}

var activeHub *Hub

func NewHub() *Hub {
	hub := &Hub{
		Clients:    make(map[string]map[*Client]bool),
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
		// select waits for the next connection event. This loop is the center
		// of the real-time system and keeps online users synchronized.
		select {
		case client := <-h.Register:
			h.mu.Lock()
			wasOffline := len(h.Clients[client.UserID]) == 0
			if h.Clients[client.UserID] == nil {
				h.Clients[client.UserID] = make(map[*Client]bool)
			}
			h.Clients[client.UserID][client] = true
			h.mu.Unlock()
			if wasOffline {
				h.BroadcastPresence(client.UserID, true)
			}

		case client := <-h.Unregister:
			h.mu.Lock()
			connections := h.Clients[client.UserID]
			_, existed := connections[client]
			if existed {
				delete(connections, client)
				close(client.Send)
			}
			isOffline := len(connections) == 0
			if isOffline {
				delete(h.Clients, client.UserID)
			}
			h.mu.Unlock()
			if existed && isOffline {
				h.BroadcastPresence(client.UserID, false)
			}
		}
	}
}

func (h *Hub) IsOnline(userID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.Clients[userID]) > 0
}

func (h *Hub) SendToUser(userID string, payload interface{}) {
	// Convert Go data into JSON before sending it through the WebSocket.
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}

	h.mu.RLock()
	connections := h.Clients[userID]
	for client := range connections {
		// Non-blocking send: if one connection is slow, it should not freeze
		// the hub or other users' messages.
		select {
		case client.Send <- data:
		default:
		}
	}
	h.mu.RUnlock()
}

func (h *Hub) OnlineUserIDs() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()

	userIDs := make([]string, 0, len(h.Clients))
	for userID, connections := range h.Clients {
		if len(connections) > 0 {
			userIDs = append(userIDs, userID)
		}
	}
	return userIDs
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

func (h *Hub) Broadcast(payload interface{}) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, connections := range h.Clients {
		for client := range connections {
			select {
			case client.Send <- data:
			default:
			}
		}
	}
}

func (h *Hub) BroadcastPresence(userID string, online bool) {
	h.Broadcast(map[string]interface{}{
		"type":    "presence",
		"user_id": userID,
		"online":  online,
	})
}
