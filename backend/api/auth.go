package api

import (
	"database/sql"
	"errors"
	"net/mail"
	"strings"

	"real-time-forum/backend/database"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// RegisterInput represents registration input
type RegisterInput struct {
	Nickname  string `json:"nickname"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Age       int    `json:"age"`
	Gender    string `json:"gender"`
}

// LoginInput represents login input
type LoginInput struct {
	Identifier string `json:"identifier"` // nickname or email
	Password   string `json:"password"`
}

// ValidateEmail validates email format
func ValidateEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

// ValidatePassword validates password requirements
func ValidatePassword(password string) bool {
	if len(password) < 8 {
		return false
	}

	hasUpper := false
	hasLower := false
	hasNumber := false
	hasSpecial := false
	specialChars := "!@#$%^&*()_+[]{}|;:,.<>?/~`"

	for _, char := range password {
		switch {
		case 'A' <= char && char <= 'Z':
			hasUpper = true
		case 'a' <= char && char <= 'z':
			hasLower = true
		case '0' <= char && char <= '9':
			hasNumber = true
		case strings.ContainsRune(specialChars, char):
			hasSpecial = true
		}
	}

	return hasUpper && hasLower && hasNumber && hasSpecial
}

// RegisterUser creates a new user in the database
func RegisterUser(input RegisterInput) error {
	// Validate required fields
	if input.Email == "" || input.Password == "" || input.Nickname == "" {
		return errors.New("required fields missing")
	}

	// Nickname length check
	if len(input.Nickname) < 3 {
		return errors.New("nickname must be at least 3 characters")
	}

	// Email validation
	if !ValidateEmail(input.Email) {
		return errors.New("invalid email format")
	}

	// Password validation
	if !ValidatePassword(input.Password) {
		return errors.New("password must be at least 8 characters and include uppercase, lowercase, number, and special character")
	}

	if input.Gender != "" {
		gender := strings.ToLower(strings.TrimSpace(input.Gender))
		if gender != "male" && gender != "female" {
			return errors.New("gender must be Male or Female")
		}
		if gender == "male" {
			input.Gender = "Male"
		} else {
			input.Gender = "Female"
		}
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("failed to hash password")
	}

	id := uuid.New().String()

	_, err = database.DB.Exec(`
		INSERT INTO users (id, nickname, email, password_hash, first_name, last_name, age, gender, avatar)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, input.Nickname, input.Email, hashedPassword,
		input.FirstName, input.LastName, input.Age, input.Gender, "default.png",
	)

	if err != nil {
		return errors.New("email or nickname already exists")
	}

	return nil
}

// LoginResult represents the result of a login attempt
type LoginResult struct {
	UserID string `json:"user_id"`
}

// LoginUser authenticates a user and returns session info
func LoginUser(input LoginInput) (string, error) {
	var id, hashedPassword string
	err := database.DB.QueryRow(`
		SELECT id, password_hash FROM users WHERE nickname = ? OR email = ?`,
		input.Identifier, input.Identifier,
	).Scan(&id, &hashedPassword)

	if err != nil {
		if err == sql.ErrNoRows {
			return "", errors.New("invalid credentials")
		}
		return "", errors.New("database error")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(input.Password)); err != nil {
		return "", errors.New("invalid credentials")
	}

	// Create session
	sessionID := uuid.New().String()
	_, err = database.DB.Exec(`
		INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, datetime('now', '+24 hours'))`,
		sessionID, id,
	)
	if err != nil {
		return "", errors.New("failed to create session")
	}

	return sessionID, nil
}

// GetUserByID retrieves user information by ID
func GetUserByID(userID string) (map[string]interface{}, error) {
	var nickname, email, firstName, lastName, avatar string
	var age int
	var gender sql.NullString

	err := database.DB.QueryRow(`
		SELECT nickname, email, first_name, last_name, age, gender, avatar 
		FROM users WHERE id = ?`,
		userID,
	).Scan(&nickname, &email, &firstName, &lastName, &age, &gender, &avatar)

	if err != nil {
		return nil, err
	}

	user := map[string]interface{}{
		"id":         userID,
		"nickname":   nickname,
		"email":      email,
		"first_name": firstName,
		"last_name":  lastName,
		"age":        age,
		"avatar":     avatar,
	}

	if gender.Valid {
		user["gender"] = gender.String
	}

	return user, nil
}

// UserExists checks if a user exists by ID
func UserExists(userID string) (bool, error) {
	var exists bool
	err := database.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)`, userID).Scan(&exists)
	return exists, err
}
