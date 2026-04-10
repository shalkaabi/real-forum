package api

import (
	"encoding/json"
	"net/http"
	"real-time-forum/backend/database"
	"real-time-forum/backend/session"

	"github.com/google/uuid"
)

// Comment represents a comment in API response
type Comment struct {
	ID        string `json:"id"`
	PostID    string `json:"post_id"`
	UserID    string `json:"user_id"`
	Content   string `json:"content"`
	Author    string `json:"author"`
	Avatar    string `json:"avatar"`
	CreatedAt string `json:"created_at"`
}

// GetComments fetches comments for a specific post
func GetComments(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	if _, err := session.CheckSession(r); err != nil {
		http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
		return
	}

	postID := r.URL.Query().Get("post_id")
	if postID == "" {
		http.Error(w, `{"error":"post_id query parameter required"}`, http.StatusBadRequest)
		return
	}

	rows, err := database.DB.Query(`
        SELECT comments.id, comments.post_id, comments.user_id, comments.content, users.nickname, users.avatar, comments.created_at
        FROM comments
        JOIN users ON comments.user_id = users.id
        WHERE comments.post_id = ?
        ORDER BY comments.created_at ASC
    `, postID)
	if err != nil {
		http.Error(w, `{"error":"Failed to fetch comments"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var c Comment
		if err := rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.Content, &c.Author, &c.Avatar, &c.CreatedAt); err != nil {
			continue
		}
		comments = append(comments, c)
	}

	json.NewEncoder(w).Encode(comments)
}

// GetCommentByID fetches a single comment by ID
func GetCommentByID(commentID string) (*Comment, error) {
	var c Comment
	err := database.DB.QueryRow(`
		SELECT comments.id, comments.post_id, comments.user_id, comments.content, users.nickname, users.avatar, comments.created_at
		FROM comments
		JOIN users ON comments.user_id = users.id
		WHERE comments.id = ?
	`, commentID).Scan(&c.ID, &c.PostID, &c.UserID, &c.Content, &c.Author, &c.Avatar, &c.CreatedAt)

	if err != nil {
		return nil, err
	}

	return &c, nil
}

// CommentExists checks if a comment exists
func CommentExists(commentID string) (bool, error) {
	var exists bool
	err := database.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM comments WHERE id=?)`, commentID).Scan(&exists)
	return exists, err
}

// GetCommentsByUser fetches all comments by a specific user
func GetCommentsByUser(userID string) ([]Comment, error) {
	rows, err := database.DB.Query(`
		SELECT comments.id, comments.post_id, comments.user_id, comments.content, users.nickname, users.avatar, comments.created_at
		FROM comments
		JOIN users ON comments.user_id = users.id
		WHERE comments.user_id = ?
		ORDER BY comments.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var c Comment
		if err := rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.Content, &c.Author, &c.Avatar, &c.CreatedAt); err != nil {
			continue
		}
		comments = append(comments, c)
	}

	return comments, nil
}

// UpdateComment updates a comment's content
func UpdateComment(userID, commentID, content string) (bool, error) {
	res, err := database.DB.Exec(`
		UPDATE comments
		SET content = ?
		WHERE id = ? AND user_id = ?`,
		content, commentID, userID,
	)
	if err != nil {
		return false, err
	}

	rowsAffected, _ := res.RowsAffected()
	return rowsAffected > 0, nil
}

// DeleteComment deletes a comment
func DeleteComment(userID, commentID string) (bool, error) {
	res, err := database.DB.Exec(`
		DELETE FROM comments
		WHERE id = ? AND user_id = ?`,
		commentID, userID,
	)
	if err != nil {
		return false, err
	}

	rowsAffected, _ := res.RowsAffected()
	return rowsAffected > 0, nil
}

// CreateComment creates a new comment
func CreateComment(userID, postID, content string) (string, error) {
	commentID := uuid.New().String()
	_, err := database.DB.Exec(`
		INSERT INTO comments (id, post_id, user_id, content)
		VALUES (?, ?, ?, ?)`,
		commentID, postID, userID, content,
	)
	if err != nil {
		return "", err
	}
	return commentID, nil
}
