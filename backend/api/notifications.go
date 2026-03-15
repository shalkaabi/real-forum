package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"real-time-forum/backend/database"
	"real-time-forum/backend/session"
	"real-time-forum/backend/websocket"

	"github.com/google/uuid"
)

// Notification represents a notification in API response
type Notification struct {
	ID        string `json:"id"`
	Actor     string `json:"actor"`
	PostID    string `json:"post_id,omitempty"`
	CommentID string `json:"comment_id,omitempty"`
	Type      string `json:"type"`
	Read      bool   `json:"read"`
	CreatedAt string `json:"created_at"`
}

// GetNotifications fetches notifications for the current user
func GetNotifications(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, err := session.CheckSession(r)
	if err != nil {
		http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
		return
	}

	rows, err := database.DB.Query(`
		SELECT n.id, u.nickname, n.post_id, n.comment_id,
		       n.type, n.read, n.created_at
		FROM notifications n
		JOIN users u ON n.actor_id = u.id
		WHERE n.user_id = ?
		ORDER BY n.created_at DESC
		LIMIT 50
	`, userID)

	if err != nil {
		http.Error(w, `{"error":"Failed to fetch notifications"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var notifications []Notification

	for rows.Next() {
		var n Notification
		var read int
		rows.Scan(&n.ID, &n.Actor, &n.PostID, &n.CommentID, &n.Type, &read, &n.CreatedAt)
		n.Read = read == 1
		notifications = append(notifications, n)
	}

	json.NewEncoder(w).Encode(notifications)
}

// MarkNotificationRead marks a notification as read
func MarkNotificationRead(userID, notificationID string) error {
	result, err := database.DB.Exec(
		"UPDATE notifications SET read = 1 WHERE id = ? AND user_id = ?",
		notificationID,
		userID,
	)
	if err != nil {
		return errors.New("failed to update notification")
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("notification not found or unauthorized")
	}

	return nil
}

// CreateNotification creates a new notification and broadcasts it via WebSocket if user online
func CreateNotification(userID, actorID, notificationType, postID, commentID string) error {
	id := uuid.New().String()
	_, err := database.DB.Exec(`
		INSERT INTO notifications (id, user_id, actor_id, post_id, comment_id, type)
		VALUES (?, ?, ?, ?, ?, ?)`,
		id, userID, actorID, postID, commentID, notificationType,
	)
	if err != nil {
		return err
	}

	// Broadcast via WebSocket if recipient is online
	if websocket.GlobalHub != nil {
		notificationMsg, _ := json.Marshal(map[string]string{
			"type": "notification",
		})
		websocket.GlobalHub.BroadcastToUser(userID, notificationMsg)
	}

	return nil
}

// NotificationExists checks if a notification exists
func NotificationExists(notificationID string) (bool, error) {
	var exists bool
	err := database.DB.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM notifications WHERE id = ?)`,
		notificationID,
	).Scan(&exists)
	return exists, err
}

// GetNotificationByID gets a notification by ID
func GetNotificationByID(notificationID string) (*Notification, error) {
	var n Notification
	var read int
	err := database.DB.QueryRow(`
		SELECT n.id, u.nickname, n.post_id, n.comment_id, n.type, n.read, n.created_at
		FROM notifications n
		JOIN users u ON n.actor_id = u.id
		WHERE n.id = ?
	`, notificationID).Scan(&n.ID, &n.Actor, &n.PostID, &n.CommentID, &n.Type, &read, &n.CreatedAt)

	if err != nil {
		return nil, err
	}

	n.Read = read == 1
	return &n, nil
}

// GetUnreadNotificationCount returns unread notification count for user
func GetUnreadNotificationCount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, err := session.CheckSession(r)
	if err != nil {
		http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
		return
	}

	var count int
	err = database.DB.QueryRow(`
		SELECT COUNT(*) FROM notifications 
		WHERE user_id = ? AND read = 0
	`, userID).Scan(&count)
	if err != nil {
		http.Error(w, `{"error":"Failed to fetch count"}`, http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]int{"unread_count": count})
}
