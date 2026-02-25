package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"real-time-forum/backend/api"
	"real-time-forum/backend/database"
	"real-time-forum/backend/session"
)

// ProfileHandler handles both GET (fetch profile) and PUT (update profile)
func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, err := session.CheckSession(r)
	if userID == "" || err != nil {
		http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
		return
	}

	switch r.Method {
	case http.MethodGet:
		user, err := api.GetUserByID(userID)
		if err != nil {
			http.Error(w, `{"error":"Failed to get profile"}`, http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(user)
	case http.MethodPut:
		var input api.UpdateProfileInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, `{"error":"Invalid input"}`, http.StatusBadRequest)
			return
		}
		err = api.UpdateUserProfile(userID, input)
		if err != nil {
			http.Error(w, `{"error":"Failed to update profile"}`, http.StatusInternalServerError)
			return
		}
		w.Write([]byte(`{"status":"profile updated"}`))
	default:
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

// LogoutHandler handles user logout
func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	cookie, err := r.Cookie("session_id")
	if err != nil {
		w.Write([]byte(`{"status":"logged out"}`))
		return
	}

	database.DB.Exec("DELETE FROM sessions WHERE id = ?", cookie.Value)

	http.SetCookie(w, &http.Cookie{
		Name:   "session_id",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	w.Write([]byte(`{"status":"logged out"}`))
}

// UpdateProfileHandler allows updating profile info: nickname, first_name, last_name
func UpdateProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	userID, err := session.CheckSession(r)
	if userID == "" {
		http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
		return
	}

	var input api.UpdateProfileInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, `{"error":"Invalid input"}`, http.StatusBadRequest)
		return
	}

	err = api.UpdateUserProfile(userID, input)
	if err != nil {
		http.Error(w, `{"error":"Failed to update profile"}`, http.StatusInternalServerError)
		return
	}

	w.Write([]byte(`{"status":"profile updated"}`))
}

// UploadAvatarHandler handles avatar file upload
func UploadAvatarHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	userID, err := session.CheckSession(r)
	if userID == "" {
		http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
		return
	}

	// Parse multipart form, max 5MB
	err = r.ParseMultipartForm(5 << 20) // 5MB
	if err != nil {
		http.Error(w, `{"error":"Failed to parse form"}`, http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("avatar")
	if err != nil {
		http.Error(w, `{"error":"Avatar file required"}`, http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Read file data
	fileData, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, `{"error":"Failed to read file"}`, http.StatusInternalServerError)
		return
	}

	// Call API to upload avatar
	newFileName, err := api.UploadUserAvatar(userID, api.UploadAvatarInput{
		Filename: header.Filename,
		FileData: fileData,
	})
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.Write([]byte(fmt.Sprintf(`{"status":"avatar updated","avatar_url":"/uploads/avatars/%s"}`, newFileName)))
}
