package websocket

import (
	"net/http"
	"real-time-forum/backend/session"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func ServeWS(hub *Hub, w http.ResponseWriter, r *http.Request) {
	// Only logged-in users can open a WebSocket connection.
	// The session cookie identifies which user owns this connection.
	userID, err := session.CheckSession(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Upgrade changes the request from normal HTTP into a persistent
	// WebSocket connection for real-time two-way communication.
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := &Client{
		UserID: userID,
		Hub:    hub,
		Conn:   conn,
		Send:   make(chan []byte),
	}

	hub.Register <- client

	// WritePump sends server events to the browser.
	// ReadPump receives browser events like messages and typing indicators.
	go client.WritePump()
	go client.ReadPump()
}
