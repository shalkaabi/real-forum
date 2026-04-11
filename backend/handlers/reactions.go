package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"real-time-forum/backend/api"
	"real-time-forum/backend/database"
	"real-time-forum/backend/session"
	"real-time-forum/backend/websocket"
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

	postID := strings.TrimSpace(input.PostID)
	reaction := strings.TrimSpace(input.Reaction)

	var exists bool
	err = database.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM posts WHERE id = ?)`, postID).Scan(&exists)
	if err != nil || !exists {
		http.Error(w, `{"error":"Post not found"}`, http.StatusBadRequest)
		return
	}

	if reaction != "like" && reaction != "dislike" {
		http.Error(w, `{"error":"Invalid reaction type"}`, http.StatusBadRequest)
		return
	}

	tx, err := database.DB.Begin()
	if err != nil {
		http.Error(w, `{"error":"Database error"}`, http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	var existing string
	err = tx.QueryRow(`SELECT reaction FROM post_reactions WHERE user_id = ? AND post_id = ?`, userID, postID).Scan(&existing)
	if err != nil && err != sql.ErrNoRows {
		http.Error(w, `{"error":"Database error"}`, http.StatusInternalServerError)
		return
	}

	status := "updated"
	switch {
	case err == sql.ErrNoRows:
		_, err = tx.Exec(`INSERT INTO post_reactions (id, user_id, post_id, reaction) VALUES (?, ?, ?, ?)`,
			uuid.New().String(), userID, postID, reaction)
		status = "added"
	case existing == reaction:
		_, err = tx.Exec(`DELETE FROM post_reactions WHERE user_id = ? AND post_id = ?`, userID, postID)
		status = "removed"
	default:
		_, err = tx.Exec(`UPDATE post_reactions SET reaction = ? WHERE user_id = ? AND post_id = ?`, reaction, userID, postID)
	}
	if err != nil {
		http.Error(w, `{"error":"Failed to update reaction"}`, http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(); err != nil {
		http.Error(w, `{"error":"Failed to save reaction"}`, http.StatusInternalServerError)
		return
	}

	if status != "removed" {
		_ = maybeCreatePostReactionNotification(userID, postID, reaction)
	}
	broadcastPostReactionUpdate(postID, userID)

	w.Write([]byte(`{"status":"` + status + `"}`))
}

func GetPostReactionsHandler(w http.ResponseWriter, r *http.Request) {
	api.GetPostReactions(w, r)
}

func ReactToComment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	userID, err := session.CheckSession(r)
	if err != nil || userID == "" {
		http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
		return
	}

	commentID := strings.TrimPrefix(r.URL.Path, "/comments/")
	commentID = strings.TrimSuffix(commentID, "/react")
	commentID = strings.Trim(commentID, "/")

	var exists bool
	err = database.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM comments WHERE id = ?)`, commentID).Scan(&exists)
	if err != nil || !exists {
		http.Error(w, `{"error":"Comment not found"}`, http.StatusBadRequest)
		return
	}

	var input CommentReactionInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, `{"error":"Invalid input"}`, http.StatusBadRequest)
		return
	}

	reaction := strings.TrimSpace(input.Reaction)
	if reaction != "like" && reaction != "dislike" {
		http.Error(w, `{"error":"Invalid reaction type"}`, http.StatusBadRequest)
		return
	}

	tx, err := database.DB.Begin()
	if err != nil {
		http.Error(w, `{"error":"Database error"}`, http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	var existing string
	err = tx.QueryRow(`SELECT reaction FROM comment_reactions WHERE user_id = ? AND comment_id = ?`, userID, commentID).Scan(&existing)
	if err != nil && err != sql.ErrNoRows {
		http.Error(w, `{"error":"Database error"}`, http.StatusInternalServerError)
		return
	}

	status := "updated"
	switch {
	case err == sql.ErrNoRows:
		_, err = tx.Exec(`INSERT INTO comment_reactions (id, user_id, comment_id, reaction) VALUES (?, ?, ?, ?)`,
			uuid.New().String(), userID, commentID, reaction)
		status = "added"
	case existing == reaction:
		_, err = tx.Exec(`DELETE FROM comment_reactions WHERE user_id = ? AND comment_id = ?`, userID, commentID)
		status = "removed"
	default:
		_, err = tx.Exec(`UPDATE comment_reactions SET reaction = ? WHERE user_id = ? AND comment_id = ?`, reaction, userID, commentID)
	}
	if err != nil {
		http.Error(w, `{"error":"Failed to update reaction"}`, http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(); err != nil {
		http.Error(w, `{"error":"Failed to save reaction"}`, http.StatusInternalServerError)
		return
	}

	if status != "removed" {
		_ = maybeCreateCommentReactionNotification(userID, commentID, reaction)
	}
	broadcastCommentReactionUpdate(commentID, userID)

	w.Write([]byte(`{"status":"` + status + `"}`))
}

func GetCommentReactionsHandler(w http.ResponseWriter, r *http.Request) {
	api.GetCommentReactions(w, r)
}

func maybeCreatePostReactionNotification(userID, postID, reaction string) error {
	post, err := api.GetPostByID(postID)
	if err != nil {
		return err
	}
	if post == nil || post.UserID == userID {
		return nil
	}
	return api.CreateNotification(post.UserID, userID, reaction, postID, "")
}

func maybeCreateCommentReactionNotification(userID, commentID, reaction string) error {
	comment, err := api.GetCommentByID(commentID)
	if err != nil {
		return err
	}
	if comment == nil || comment.UserID == userID {
		return nil
	}
	return api.CreateNotification(comment.UserID, userID, reaction, comment.PostID, commentID)
}

func broadcastPostReactionUpdate(postID, actorID string) {
	hub := websocket.GetHub()
	if hub == nil {
		return
	}

	post, err := api.GetPostByID(postID)
	if err != nil || post == nil {
		return
	}
	counts := getPostReactionCounts(postID)
	hub.SendToUsers([]string{post.UserID, actorID}, map[string]interface{}{
		"type":      "post_reaction_updated",
		"post_id":   postID,
		"likes":     counts.Likes,
		"dislikes":  counts.Dislikes,
		"updatedBy": actorID,
	})
}

func broadcastCommentReactionUpdate(commentID, actorID string) {
	hub := websocket.GetHub()
	if hub == nil {
		return
	}

	comment, err := api.GetCommentByID(commentID)
	if err != nil || comment == nil {
		return
	}
	post, err := api.GetPostByID(comment.PostID)
	if err != nil || post == nil {
		return
	}
	counts := getCommentReactionCounts(commentID)
	hub.SendToUsers([]string{comment.UserID, post.UserID, actorID}, map[string]interface{}{
		"type":       "comment_reaction_updated",
		"comment_id": commentID,
		"post_id":    comment.PostID,
		"likes":      counts.Likes,
		"dislikes":   counts.Dislikes,
		"updatedBy":  actorID,
	})
}

func getPostReactionCounts(postID string) ReactionCount {
	var likes, dislikes int
	_ = database.DB.QueryRow(`SELECT COUNT(*) FROM post_reactions WHERE post_id = ? AND reaction = 'like'`, postID).Scan(&likes)
	_ = database.DB.QueryRow(`SELECT COUNT(*) FROM post_reactions WHERE post_id = ? AND reaction = 'dislike'`, postID).Scan(&dislikes)
	return ReactionCount{PostID: postID, Likes: likes, Dislikes: dislikes}
}

func getCommentReactionCounts(commentID string) CommentReactionCount {
	var likes, dislikes int
	_ = database.DB.QueryRow(`SELECT COUNT(*) FROM comment_reactions WHERE comment_id = ? AND reaction = 'like'`, commentID).Scan(&likes)
	_ = database.DB.QueryRow(`SELECT COUNT(*) FROM comment_reactions WHERE comment_id = ? AND reaction = 'dislike'`, commentID).Scan(&dislikes)
	return CommentReactionCount{CommentID: commentID, Likes: likes, Dislikes: dislikes}
}
