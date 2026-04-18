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
	Type       string `json:"type"` // "message" or "typing"
	ReceiverID string `json:"receiver_id"`
	Content    string `json:"content,omitempty"`
}

func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()

	for {
		var msg WSMessage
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
			c.Hub.SendToUser(msg.ReceiverID, map[string]string{
				"type":      "typing",
				"sender_id": c.UserID,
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

		// Handle regular message - save to DB
		_, err = database.DB.Exec(`
			INSERT INTO messages (id, sender_id, receiver_id, content)
			VALUES (?, ?, ?, ?)`,
			messageID,
			c.UserID,
			msg.ReceiverID,
			msg.Content,
		)
		if err != nil {
			log.Println("Failed to save message:", err)
			continue
		}

		var senderNickname string
		if err := database.DB.QueryRow(`SELECT nickname FROM users WHERE id = ?`, c.UserID).Scan(&senderNickname); err != nil {
			senderNickname = "Unknown"
		}
		createdAt := time.Now().UTC().Format(time.RFC3339)

		c.Hub.SendToUser(msg.ReceiverID, map[string]string{
			"type":            "message",
			"sender_id":       c.UserID,
			"sender_nickname": senderNickname,
			"content":         msg.Content,
			"created_at":      createdAt,
		})
		c.Hub.SendToUser(c.UserID, map[string]string{
			"type":            "message_sent",
			"receiver_id":     msg.ReceiverID,
			"sender_nickname": senderNickname,
			"content":         msg.Content,
			"created_at":      createdAt,
		})
	}
}

func (c *Client) WritePump() {
	for message := range c.Send {
		c.Conn.WriteMessage(websocket.TextMessage, message)
	}
}
