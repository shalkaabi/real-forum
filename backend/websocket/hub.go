package websocket

import (
	"log"
)

type Hub struct {
	Clients    map[string]*Client
	Register   chan *Client
	Unregister chan *Client
}

var GlobalHub *Hub

func NewHub() *Hub {
	h := &Hub{
		Clients:    make(map[string]*Client),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
	}
	GlobalHub = h
	return h
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.Clients[client.UserID] = client

		case client := <-h.Unregister:
			delete(h.Clients, client.UserID)
			close(client.Send)
		}
	}
}

func (h *Hub) IsOnline(userID string) bool {
	_, ok := h.Clients[userID]
	return ok
}

func (h *Hub) BroadcastToUser(userID string, message []byte) {
	if client, ok := h.Clients[userID]; ok {
		select {
		case client.Send <- message:
		default:
			log.Printf("Notification send buffer full for user %s", userID)
		}
	}
}
