package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"real-time-forum/backend/api"
	"real-time-forum/backend/database"
	"real-time-forum/backend/session"
	"strings"

	"github.com/google/uuid"
)

type ReactionInput struct {
	PostID   string `json:"post_id"`
	Reaction string `json:"reaction"`
}

type ReactionCount struct {
	PostID   string `json:"post_id"`
	Likes    int    `json:"likes"`
	Dislikes int    `json:"dislikes"`
}

type CommentReactionInput struct {
	Reaction string `json:"reaction"`
}

type CommentReactionCount struct {
	CommentID string `json:"comment_id"`
	Likes     int    `json:"likes"`
	Dislikes  int    `json:"dislikes"`
}

func ReactToPost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	userID, err := session.CheckSession(r)

	if err != nil || userID == "" {
		http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
		return
	}

	var input ReactionInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, `{"error":"Invalid input"}`, http.StatusBadRequest)
		return
	}

	postID := input.PostID

	var exists bool
	err = database.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM posts WHERE id = ?)`, postID).Scan(&exists)
	if err != nil || !exists {
		http.Error(w, `{"error":"Post not found"}`, http.StatusBadRequest)
		return
	}

	if input.Reaction != "like" && input.Reaction != "dislike" {
		http.Error(w, `{"error":"Invalid reaction type"}`, http.StatusBadRequest)
		return
	}
	// Transaction for safety
	tx, err := database.DB.Begin()
	if err != nil {
		http.Error(w, `{"error":"Database error"}`, http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	var existing string
	err = tx.QueryRow(`SELECT reaction FROM post_reactions WHERE user_id=? AND post_id=?`, userID, postID).Scan(&existing)
	if err != nil && err != sql.ErrNoRows {
		http.Error(w, `{"error":"Database error"}`, http.StatusInternalServerError)
		return
	}

	if err == sql.ErrNoRows {
		// No existing → INSERT
		_, err = tx.Exec(`INSERT INTO post_reactions (id, user_id, post_id, reaction) VALUES (?, ?, ?, ?)`,
			uuid.New().String(), userID, postID, input.Reaction)
		if err != nil {
			http.Error(w, `{"error":"Failed to insert reaction"}`, http.StatusInternalServerError)
			return
		}
		tx.Commit()
		w.Write([]byte(`{"status":"added"}`))
		return
	}

	if existing == input.Reaction {
		// Same reaction → DELETE (toggle off)
		_, err = tx.Exec(`DELETE FROM post_reactions WHERE user_id=? AND post_id=?`, userID, postID)
		if err != nil {
			http.Error(w, `{"error":"Failed to remove reaction"}`, http.StatusInternalServerError)
			return
		}
		tx.Commit()
		w.Write([]byte(`{"status":"removed"}`))
		return
	}

	// Different reaction → UPDATE
	_, err = tx.Exec(`UPDATE post_reactions SET reaction=? WHERE user_id=? AND post_id=?`, input.Reaction, userID, postID)
	if err != nil {
		http.Error(w, `{"error":"Failed to update reaction"}`, http.StatusInternalServerError)
		return
	}

	var postAuthorID string
	err = database.DB.QueryRow(
		"SELECT user_id FROM posts WHERE id = ?",
		postID,
	).Scan(&postAuthorID)

	if err != nil {
		http.Error(w, `{"error":"Post not found"}`, http.StatusBadRequest)
		return
	}

	reaction := ""
	if userID != postAuthorID && reaction == "like" {
		_, _ = database.DB.Exec(`
			INSERT INTO notifications (id, user_id, actor_id, post_id, type)
			VALUES (?, ?, ?, ?, ?)`,
			uuid.New().String(),
			postAuthorID,
			userID,
			postID,
			"like",
		)
	}

	tx.Commit()
	w.Write([]byte(`{"status":"updated"}`))
}

//return counts

func GetPostReactionsHandler(w http.ResponseWriter, r *http.Request) {
	api.GetPostReactions(w, r)
}

//-----------------------------------------comments reactions ----------------------

func ReactToComment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	userID, err := session.CheckSession(r)
	if userID == "" {
		http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
		return
	}

	// Extract commentID from URL: /comments/{id}/react
	commentID := strings.TrimPrefix(r.URL.Path, "/comments/")
	commentID = strings.TrimSuffix(commentID, "/react")

	// Validate comment exists
	var exists bool
	err = database.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM comments WHERE id=?)`, commentID).Scan(&exists)
	if err != nil || !exists {
		http.Error(w, `{"error":"Comment not found"}`, http.StatusBadRequest)
		return
	}

	// Decode reaction input
	var input CommentReactionInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, `{"error":"Invalid input"}`, http.StatusBadRequest)
		return
	}
	if input.Reaction != "like" && input.Reaction != "dislike" {
		http.Error(w, `{"error":"Invalid reaction type"}`, http.StatusBadRequest)
		return
	}

	// Transaction for safety
	tx, err := database.DB.Begin()
	if err != nil {
		http.Error(w, `{"error":"Database error"}`, http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	var existing string
	err = tx.QueryRow(`SELECT reaction FROM comment_reactions WHERE user_id=? AND comment_id=?`, userID, commentID).Scan(&existing)
	if err != nil && err != sql.ErrNoRows {
		http.Error(w, `{"error":"Database error"}`, http.StatusInternalServerError)
		return
	}

	if err == sql.ErrNoRows {
		// No existing → INSERT
		_, err = tx.Exec(`INSERT INTO comment_reactions (id, user_id, comment_id, reaction) VALUES (?, ?, ?, ?)`,
			uuid.New().String(), userID, commentID, input.Reaction)
		if err != nil {
			http.Error(w, `{"error":"Failed to insert reaction"}`, http.StatusInternalServerError)
			return
		}
		tx.Commit()
		w.Write([]byte(`{"status":"added"}`))
		return
	}

	if existing == input.Reaction {
		// Same reaction → DELETE (toggle off)
		_, err = tx.Exec(`DELETE FROM comment_reactions WHERE user_id=? AND comment_id=?`, userID, commentID)
		if err != nil {
			http.Error(w, `{"error":"Failed to remove reaction"}`, http.StatusInternalServerError)
			return
		}
		tx.Commit()
		w.Write([]byte(`{"status":"removed"}`))
		return
	}

	// Different reaction → UPDATE
	_, err = tx.Exec(`UPDATE comment_reactions SET reaction=? WHERE user_id=? AND comment_id=?`, input.Reaction, userID, commentID)
	if err != nil {
		http.Error(w, `{"error":"Failed to update reaction"}`, http.StatusInternalServerError)
		return
	}

	tx.Commit()
	w.Write([]byte(`{"status":"updated"}`))
}

// GetCommentReactionsHandler returns counts of likes/dislikes for a comment
func GetCommentReactionsHandler(w http.ResponseWriter, r *http.Request) {
	api.GetCommentReactions(w, r)
}
