package websocket

import (
	"log"
	"real-time-forum/backend/database"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type Client struct {
	UserID string
	Hub    *Hub
	Conn   *websocket.Conn
	Send   chan []byte
}

type WSMessage struct {
	Type            string `json:"type"` // "message" or "typing"
	ClientMessageID string `json:"client_message_id,omitempty"`
	ReceiverID      string `json:"receiver_id"`
	Content         string `json:"content,omitempty"`
}

func (c *Client) ReadPump() {
	defer func() {
		// When reading stops, remove this connection from the hub and close it.
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()

	for {
		var msg WSMessage
		// ReadJSON waits for a JSON message from the browser WebSocket.
		err := c.Conn.ReadJSON(&msg)
		if err != nil {
			log.Println("Read error:", err)
			break
		}

		// Handle typing indicator
		if msg.Type == "typing" {
			if msg.ReceiverID == "" {
				continue
			}
			if !c.Hub.IsOnline(msg.ReceiverID) {
				continue
			}
			var senderNickname string
			if err := database.DB.QueryRow(`SELECT nickname FROM users WHERE id = ?`, c.UserID).Scan(&senderNickname); err != nil {
				senderNickname = "Unknown"
			}
			c.Hub.SendToUser(msg.ReceiverID, map[string]string{
				"type":            "typing",
				"sender_id":       c.UserID,
				"sender_nickname": senderNickname,
			})
			continue
		}

		// Treat empty type as a regular message for compatibility.
		if msg.Type != "" && msg.Type != "message" {
			continue
		}
		msg.ReceiverID = strings.TrimSpace(msg.ReceiverID)
		msg.Content = strings.TrimSpace(msg.Content)
		if msg.ReceiverID == "" || msg.Content == "" {
			continue
		}
		if !c.Hub.IsOnline(msg.ReceiverID) {
			c.Hub.SendToUser(c.UserID, map[string]string{
				"type":    "message_error",
				"message": "That user is offline. You can message them when they are online.",
			})
			continue
		}

		messageID := uuid.New().String()
		createdAt := time.Now().UTC().Format(time.RFC3339Nano)

		// Save the chat message first so it remains available in history
		// even after users refresh or reconnect later.
		_, err = database.DB.Exec(`
			INSERT INTO messages (id, sender_id, receiver_id, content, created_at)
			VALUES (?, ?, ?, ?, ?)`,
			messageID,
			c.UserID,
			msg.ReceiverID,
			msg.Content,
			createdAt,
		)
		if err != nil {
			log.Println("Failed to save message:", err)
			continue
		}

		var senderNickname string
		if err := database.DB.QueryRow(`SELECT nickname FROM users WHERE id = ?`, c.UserID).Scan(&senderNickname); err != nil {
			senderNickname = "Unknown"
		}
		messagePayload := map[string]string{
			"id":              messageID,
			"sender_id":       c.UserID,
			"sender_nickname": senderNickname,
			"receiver_id":     msg.ReceiverID,
			"content":         msg.Content,
			"created_at":      createdAt,
		}

		// Create the notification in a goroutine while the message is sent.
		// The small channel lets us receive the result before the loop continues.
		notificationDone := make(chan error, 1)
		go func() {
			notificationDone <- createMessageNotification(msg.ReceiverID, c.UserID, senderNickname)
		}()

		messagePayload["type"] = "message"
		c.Hub.SendToUser(msg.ReceiverID, messagePayload)

		messagePayload["type"] = "message_sent"
		messagePayload["client_message_id"] = msg.ClientMessageID
		c.Hub.SendToUser(c.UserID, messagePayload)

		if err := <-notificationDone; err != nil {
			log.Println("Failed to create message notification:", err)
		}
	}
}

func createMessageNotification(receiverID, senderID, senderNickname string) error {
	notificationID := uuid.New().String()
	_, err := database.DB.Exec(`
		INSERT INTO notifications (id, user_id, actor_id, type)
		VALUES (?, ?, ?, ?)`,
		notificationID,
		receiverID,
		senderID,
		"message",
	)
	if err != nil {
		return err
	}

	var createdAt string
	if err := database.DB.QueryRow(`SELECT created_at FROM notifications WHERE id = ?`, notificationID).Scan(&createdAt); err != nil {
		createdAt = time.Now().UTC().Format(time.RFC3339)
	}

	cachedHub := GetHub()
	if cachedHub != nil {
		cachedHub.SendToUser(receiverID, map[string]interface{}{
			"type": "notification",
			"notification": map[string]interface{}{
				"id":         notificationID,
				"actor_id":   senderID,
				"actor":      senderNickname,
				"type":       "message",
				"read":       false,
				"created_at": createdAt,
			},
		})
	}

	return nil
}

func (c *Client) WritePump() {
	for message := range c.Send {
		// Every item placed in c.Send becomes one WebSocket text message
		// delivered to this user's browser.
		c.Conn.WriteMessage(websocket.TextMessage, message)
	}
}
