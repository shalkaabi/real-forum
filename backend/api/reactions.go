package api

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"real-time-forum/backend/database"
	"strings"

	"github.com/google/uuid"
)

// PostReactionCount represents reaction counts for a post
type PostReactionCount struct {
	PostID   string `json:"post_id"`
	Likes    int    `json:"likes"`
	Dislikes int    `json:"dislikes"`
}

// CommentReactionCount represents reaction counts for a comment
type CommentReactionCount struct {
	CommentID string `json:"comment_id"`
	Likes     int    `json:"likes"`
	Dislikes  int    `json:"dislikes"`
}

// GetPostReactions fetches reaction counts for a post
func GetPostReactions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	postID := strings.TrimPrefix(r.URL.Path, "/posts/")
	postID = strings.TrimSuffix(postID, "/reactions")

	// Check post exists
	var exists bool
	if err := database.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM posts WHERE id = ?)`, postID).Scan(&exists); err != nil || !exists {
		http.Error(w, `{"error":"Post not found"}`, http.StatusBadRequest)
		return
	}

	rows, err := database.DB.Query(`SELECT reaction, COUNT(*) FROM post_reactions WHERE post_id = ? GROUP BY reaction`, postID)
	if err != nil {
		http.Error(w, `{"error":"Database error"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	counts := map[string]int{"like": 0, "dislike": 0}
	for rows.Next() {
		var reaction string
		var cnt int
		rows.Scan(&reaction, &cnt)
		counts[reaction] = cnt
	}

	json.NewEncoder(w).Encode(PostReactionCount{
		PostID:   postID,
		Likes:    counts["like"],
		Dislikes: counts["dislike"],
	})
}

// GetCommentReactions fetches reaction counts for a comment
func GetCommentReactions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	commentID := strings.TrimPrefix(r.URL.Path, "/comments/")
	commentID = strings.TrimSuffix(commentID, "/reactions")

	// Validate comment exists
	var exists bool
	if err := database.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM comments WHERE id=?)`, commentID).Scan(&exists); err != nil || !exists {
		http.Error(w, `{"error":"Comment not found"}`, http.StatusBadRequest)
		return
	}

	rows, err := database.DB.Query(`SELECT reaction, COUNT(*) FROM comment_reactions WHERE comment_id=? GROUP BY reaction`, commentID)
	if err != nil {
		http.Error(w, `{"error":"Database error"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	counts := map[string]int{"like": 0, "dislike": 0}
	for rows.Next() {
		var reaction string
		var cnt int
		rows.Scan(&reaction, &cnt)
		counts[reaction] = cnt
	}

	json.NewEncoder(w).Encode(CommentReactionCount{
		CommentID: commentID,
		Likes:     counts["like"],
		Dislikes:  counts["dislike"],
	})
}

// GetPostReactionCounts fetches reaction counts for multiple posts
func GetPostReactionCounts(postIDs []string) (map[string]PostReactionCount, error) {
	result := make(map[string]PostReactionCount)

	for _, postID := range postIDs {
		rows, err := database.DB.Query(`SELECT reaction, COUNT(*) FROM post_reactions WHERE post_id = ? GROUP BY reaction`, postID)
		if err != nil {
			continue // skip error for batch
		}
		defer rows.Close()

		counts := map[string]int{"like": 0, "dislike": 0}
		for rows.Next() {
			var reaction string
			var cnt int
			rows.Scan(&reaction, &cnt)
			counts[reaction] = cnt
		}

		result[postID] = PostReactionCount{
			PostID:   postID,
			Likes:    counts["like"],
			Dislikes: counts["dislike"],
		}
	}

	return result, nil
}

// GetUserPostReaction gets the current user's reaction to a post
func GetUserPostReaction(userID, postID string) (string, error) {
	var reaction string
	err := database.DB.QueryRow(`
		SELECT reaction FROM post_reactions WHERE user_id = ? AND post_id = ?
	`, userID, postID).Scan(&reaction)

	if err != nil {
		return "", err
	}
	return reaction, nil
}

// GetUserCommentReaction gets the current user's reaction to a comment
func GetUserCommentReaction(userID, commentID string) (string, error) {
	var reaction string
	err := database.DB.QueryRow(`
		SELECT reaction FROM comment_reactions WHERE user_id = ? AND comment_id = ?
	`, userID, commentID).Scan(&reaction)

	if err != nil {
		return "", err
	}
	return reaction, nil
}

// ReactToPost adds/updates/removes a reaction to a post
func ReactToPost(userID, postID, reaction string) (string, error) {
	if reaction != "like" && reaction != "dislike" {
		return "", fmt.Errorf("invalid reaction type")
	}

	tx, err := database.DB.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	var existing string
	err = tx.QueryRow(`SELECT reaction FROM post_reactions WHERE user_id=? AND post_id=?`, userID, postID).Scan(&existing)
	if err != nil && err != sql.ErrNoRows {
		return "", err
	}

	if err == sql.ErrNoRows {
		// No existing → INSERT
		_, err = tx.Exec(`INSERT INTO post_reactions (id, user_id, post_id, reaction) VALUES (?, ?, ?, ?)`,
			uuid.New().String(), userID, postID, reaction)
		if err != nil {
			return "", err
		}
		tx.Commit()
		return "added", nil
	}

	if existing == reaction {
		// Same reaction → DELETE (toggle off)
		_, err = tx.Exec(`DELETE FROM post_reactions WHERE user_id=? AND post_id=?`, userID, postID)
		if err != nil {
			return "", err
		}
		tx.Commit()
		return "removed", nil
	}

	// Different reaction → UPDATE
	_, err = tx.Exec(`UPDATE post_reactions SET reaction=? WHERE user_id=? AND post_id=?`, reaction, userID, postID)
	if err != nil {
		return "", err
	}

	tx.Commit()
	return "updated", nil
}

// ReactToComment adds/updates/removes a reaction to a comment
func ReactToComment(userID, commentID, reaction string) (string, error) {
	if reaction != "like" && reaction != "dislike" {
		return "", fmt.Errorf("invalid reaction type")
	}

	tx, err := database.DB.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	var existing string
	err = tx.QueryRow(`SELECT reaction FROM comment_reactions WHERE user_id=? AND comment_id=?`, userID, commentID).Scan(&existing)
	if err != nil && err != sql.ErrNoRows {
		return "", err
	}

	if err == sql.ErrNoRows {
		// No existing → INSERT
		_, err = tx.Exec(`INSERT INTO comment_reactions (id, user_id, comment_id, reaction) VALUES (?, ?, ?, ?)`,
			uuid.New().String(), userID, commentID, reaction)
		if err != nil {
			return "", err
		}
		tx.Commit()
		return "added", nil
	}

	if existing == reaction {
		// Same reaction → DELETE (toggle off)
		_, err = tx.Exec(`DELETE FROM comment_reactions WHERE user_id=? AND comment_id=?`, userID, commentID)
		if err != nil {
			return "", err
		}
		tx.Commit()
		return "removed", nil
	}

	// Different reaction → UPDATE
	_, err = tx.Exec(`UPDATE comment_reactions SET reaction=? WHERE user_id=? AND comment_id=?`, reaction, userID, commentID)
	if err != nil {
		return "", err
	}

	tx.Commit()
	return "updated", nil
}
