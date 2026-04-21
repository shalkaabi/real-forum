package session

import (
	"database/sql"
	"errors"
	"net/http"
	"real-time-forum/backend/database"
	"time"
)

// CheckSession verifies the session cookie and returns the user ID
func CheckSession(r *http.Request) (string, error) {
	// Protected routes call this function to identify the logged-in user.
	// The browser sends this cookie automatically after a successful login.
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return "", errors.New("no session cookie found")
	}

	var userID string
	var expiresAt string
	// The cookie only contains the session ID. The user ID is looked up
	// server-side so users cannot choose their own identity from the browser.
	err = database.DB.QueryRow(`
		SELECT user_id, expires_at FROM sessions WHERE id = ?`,
		cookie.Value,
	).Scan(&userID, &expiresAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return "", errors.New("invalid session")
		}
		return "", err
	}

	// Check expiration
	expTime, err := time.Parse("2006-01-02 15:04:05", expiresAt)
	if err != nil {
		// Try alternate format
		expTime, err = time.Parse("2006-01-02T15:04:05Z", expiresAt)
		if err != nil {
			return "", errors.New("invalid expiration time format")
		}
	}
	if time.Now().After(expTime) {
		return "", errors.New("session expired")
	}

	return userID, nil
}
