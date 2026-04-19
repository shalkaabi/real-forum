package api

import (
	"encoding/json"
	"net/http"
	"real-time-forum/backend/database"
	"real-time-forum/backend/session"
	"real-time-forum/backend/websocket"
	"sort"
	"strings"
)

func GetOnlineUsers(hub *websocket.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		type OnlineUser struct {
			UserID string `json:"user_id"`
		}

		var online []OnlineUser

		for _, userID := range hub.OnlineUserIDs() {
			online = append(online, OnlineUser{UserID: userID})
		}

		json.NewEncoder(w).Encode(online)
	}
}

type ChatUser struct {
	UserID        string `json:"user_id"`
	Nickname      string `json:"nickname"`
	Online        bool   `json:"online"`
	LastMessage   string `json:"last_message,omitempty"`
	LastMessageAt string `json:"last_message_at,omitempty"`
}

func GetChatUsers(hub *websocket.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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

		rows, err := database.DB.Query(`
			SELECT u.id, u.nickname, lm.content, lm.created_at
			FROM users u
			LEFT JOIN messages lm ON lm.id = (
				SELECT m.id
				FROM messages m
				WHERE 
					(m.sender_id = ? AND m.receiver_id = u.id)
					OR
					(m.sender_id = u.id AND m.receiver_id = ?)
				ORDER BY m.created_at DESC, m.rowid DESC
				LIMIT 1
			)
			WHERE u.id != ?
		`, currentUserID, currentUserID, currentUserID)
		if err != nil {
			http.Error(w, `{"error":"Failed to fetch chat users"}`, http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		users := []ChatUser{}
		for rows.Next() {
			var user ChatUser
			var lastMessage, lastMessageAt *string
			if err := rows.Scan(&user.UserID, &user.Nickname, &lastMessage, &lastMessageAt); err != nil {
				continue
			}
			user.Online = hub.IsOnline(user.UserID)
			if lastMessage != nil {
				user.LastMessage = *lastMessage
			}
			if lastMessageAt != nil {
				user.LastMessageAt = *lastMessageAt
			}
			users = append(users, user)
		}

		sort.Slice(users, func(i, j int) bool {
			iHasMsg := users[i].LastMessageAt != ""
			jHasMsg := users[j].LastMessageAt != ""

			if iHasMsg && jHasMsg {
				if users[i].LastMessageAt == users[j].LastMessageAt {
					return strings.ToLower(users[i].Nickname) < strings.ToLower(users[j].Nickname)
				}
				return users[i].LastMessageAt > users[j].LastMessageAt
			}
			if iHasMsg != jHasMsg {
				return iHasMsg
			}

			return strings.ToLower(users[i].Nickname) < strings.ToLower(users[j].Nickname)
		})

		json.NewEncoder(w).Encode(users)
	}
}
