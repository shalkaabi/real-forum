package api

import (
	"encoding/json"
	"net/http"
	"real-time-forum/backend/database"
	"real-time-forum/backend/session"
	"strconv"
)

type ChatMessage struct {
	ID             string `json:"id"`
	SenderID       string `json:"sender_id"`
	SenderNickname string `json:"sender_nickname"`
	ReceiverID     string `json:"receiver_id"`
	Content        string `json:"content"`
	CreatedAt      string `json:"created_at"`
}

func GetChatHistory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	currentUserID, err := session.CheckSession(r)
	if err != nil {
		http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
		return
	}

	otherUserID := r.URL.Query().Get("user_id")
	if otherUserID == "" {
		http.Error(w, `{"error":"Missing user_id"}`, http.StatusBadRequest)
		return
	}

	limit := 10
	offset := 0

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if parsed, err := strconv.Atoi(limitStr); err == nil && parsed > 0 && parsed <= 50 {
			limit = parsed
		}
	}
	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if parsed, err := strconv.Atoi(offsetStr); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	rows, err := database.DB.Query(`
		SELECT m.id, m.sender_id, su.nickname, m.receiver_id, m.content, m.created_at
		FROM messages m
		JOIN users su ON m.sender_id = su.id
		WHERE 
			(m.sender_id = ? AND m.receiver_id = ?)
			OR
			(m.sender_id = ? AND m.receiver_id = ?)
		ORDER BY m.created_at DESC, m.rowid DESC
		LIMIT ? OFFSET ?
	`, currentUserID, otherUserID, otherUserID, currentUserID, limit, offset)

	if err != nil {
		http.Error(w, `{"error":"Failed to fetch messages"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	messages := []ChatMessage{}

	for rows.Next() {
		var msg ChatMessage
		rows.Scan(
			&msg.ID,
			&msg.SenderID,
			&msg.SenderNickname,
			&msg.ReceiverID,
			&msg.Content,
			&msg.CreatedAt,
		)
		messages = append(messages, msg)
	}

	// Return oldest -> newest for easier rendering in the client.
	for left, right := 0, len(messages)-1; left < right; left, right = left+1, right-1 {
		messages[left], messages[right] = messages[right], messages[left]
	}

	json.NewEncoder(w).Encode(messages)
}
