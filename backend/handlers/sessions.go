package handlers

import (
	"fmt"
	"net/http"
	"real-time-forum/backend/database"
	"real-time-forum/backend/session"
)


func getUserIDFromSession(r *http.Request) (string, error) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return "", err
	}

	var userID string
	err = database.DB.QueryRow(`
		SELECT user_id FROM sessions 
		WHERE id = ? AND expires_at > datetime('now')`,
		cookie.Value,
	).Scan(&userID)

	if err != nil {
		return "", err
	}

	return userID, nil
}

// Example of a protected route
func ProtectedRouteHandler(w http.ResponseWriter, r *http.Request) {
    userID, err := session.CheckSession(r)
    if err != nil {
        http.Error(w, "You must be logged in", http.StatusUnauthorized)
        return
    }

    // userID is available here
    fmt.Fprintf(w, "Hello %s! This is a protected route.", userID)
}

