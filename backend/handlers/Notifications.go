package handlers

import (
	"net/http"
	"real-time-forum/backend/api"
	"real-time-forum/backend/session"
)

func GetNotificationsHandler(w http.ResponseWriter, r *http.Request) {
	api.GetNotifications(w, r)
}

func MarkNotificationRead(w http.ResponseWriter, r *http.Request) {
	userID, err := session.CheckSession(r)
	if err != nil {
		http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
		return
	}

	id := r.URL.Query().Get("id")

	err = api.MarkNotificationRead(userID, id)
	if err != nil {
		http.Error(w, `{"error":"Failed to update"}`, http.StatusInternalServerError)
		return
	}

	w.Write([]byte(`{"status":"updated"}`))
}
