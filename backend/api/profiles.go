package api

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"real-time-forum/backend/database"

	"github.com/google/uuid"
)

// UpdateProfileInput represents profile update input
type UpdateProfileInput struct {
	Nickname  string `json:"nickname"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// UpdateUserProfile updates user profile information
func UpdateUserProfile(userID string, input UpdateProfileInput) error {
	input.Nickname = strings.TrimSpace(input.Nickname)
	input.FirstName = strings.TrimSpace(input.FirstName)
	input.LastName = strings.TrimSpace(input.LastName)

	if !ValidateNickname(input.Nickname) {
		return errors.New("nickname must be 3-20 characters and use only letters, numbers, dot, dash, or underscore; emails are not allowed")
	}
	if len(input.FirstName) < 2 || len(input.LastName) < 2 {
		return errors.New("first name and last name must be at least 2 characters")
	}

	_, err := database.DB.Exec(`UPDATE users SET nickname=?, first_name=?, last_name=? WHERE id=?`,
		input.Nickname, input.FirstName, input.LastName, userID)
	if err != nil {
		return errors.New("failed to update profile")
	}
	return nil
}

// UploadAvatarInput represents avatar upload data
type UploadAvatarInput struct {
	Filename string
	FileData []byte
}

// UploadUserAvatar handles avatar file upload and returns the new filename
func UploadUserAvatar(userID string, input UploadAvatarInput) (string, error) {
	// Validate extension
	ext := filepath.Ext(input.Filename)
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		return "", errors.New("invalid file type")
	}

	// Generate unique filename
	newFileName := uuid.New().String() + ext
	dstPath := filepath.Join("backend/uploads/avatars", newFileName)

	dst, err := os.Create(dstPath)
	if err != nil {
		return "", errors.New("failed to save file")
	}
	defer dst.Close()

	_, err = io.Copy(dst, bytes.NewReader(input.FileData))
	if err != nil {
		return "", errors.New("failed to save file")
	}

	// Update user record
	_, err = database.DB.Exec(`UPDATE users SET avatar=? WHERE id=?`, newFileName, userID)
	if err != nil {
		return "", errors.New("failed to update avatar")
	}

	return newFileName, nil
}

// GetUserProfile retrieves user profile by ID
func GetUserProfile(userID string) (map[string]interface{}, error) {
	var nickname, email, firstName, lastName, avatar string
	var age int
	var gender interface{}

	err := database.DB.QueryRow(`
		SELECT nickname, email, first_name, last_name, age, gender, avatar 
		FROM users WHERE id = ?`,
		userID,
	).Scan(&nickname, &email, &firstName, &lastName, &age, &gender, &avatar)

	if err != nil {
		return nil, err
	}

	profile := map[string]interface{}{
		"id":         userID,
		"nickname":   nickname,
		"email":      email,
		"first_name": firstName,
		"last_name":  lastName,
		"age":        age,
		"avatar":     avatar,
	}

	if gender != nil {
		profile["gender"] = gender
	}

	return profile, nil
}
