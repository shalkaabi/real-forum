package handlers

import (
	"encoding/json"
	"net/http"
	"real-time-forum/backend/api"
	"real-time-forum/backend/websocket"
	"strings"
)

type CreateCommentInput struct {
	PostID  string `json:"post_id"`
	Content string `json:"content"`
}

type Comment struct {
	ID        string `json:"id"`
	PostID    string `json:"post_id"`
	UserID    string `json:"user_id"`
	Content   string `json:"content"`
	Author    string `json:"author"`
	Avatar    string `json:"avatar"`
	CreatedAt string `json:"created_at"`
}

type UpdateCommentInput struct {
	CommentID string `json:"comment_id"`
	Content   string `json:"content"`
}

func CreateCommentHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	userID, err := getUserIDFromSession(r)
	if err != nil {
		http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
		return
	}

	var input CreateCommentInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, `{"error":"Invalid input"}`, http.StatusBadRequest)
		return
	}

	input.Content = strings.TrimSpace(input.Content)
	if input.PostID == "" || input.Content == "" {
		http.Error(w, `{"error":"PostID and content are required"}`, http.StatusBadRequest)
		return
	}

	commentID, err := api.CreateComment(userID, input.PostID, input.Content)
	if err != nil {
		http.Error(w, `{"error":"Failed to create comment"}`, http.StatusInternalServerError)
		return
	}

	post, err := api.GetPostByID(input.PostID)
	if err == nil && post != nil && post.UserID != userID {
		_ = api.CreateNotification(post.UserID, userID, "comment", input.PostID, commentID)
	}
	if hub := websocket.GetHub(); hub != nil {
		comment, commentErr := api.GetCommentByID(commentID)
		if commentErr == nil && comment != nil {
			recipients := []string{userID}
			if post != nil {
				recipients = append(recipients, post.UserID)
			}
			hub.SendToUsers(recipients, map[string]interface{}{
				"type":    "comment_created",
				"post_id": input.PostID,
				"comment": comment,
			})
		}
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"message":"Comment created successfully"}`))
}

func GetCommentsHandler(w http.ResponseWriter, r *http.Request) {
	api.GetComments(w, r)
}

//edit comment

func UpdateCommentHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPut {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	userID, err := getUserIDFromSession(r)
	if err != nil {
		http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
		return
	}

	var input UpdateCommentInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, `{"error":"Invalid input"}`, http.StatusBadRequest)
		return
	}

	input.Content = strings.TrimSpace(input.Content)
	if input.CommentID == "" || input.Content == "" {
		http.Error(w, `{"error":"Comment ID and content are required"}`, http.StatusBadRequest)
		return
	}

	updated, err := api.UpdateComment(userID, input.CommentID, input.Content)
	if err != nil {
		http.Error(w, `{"error":"Failed to update comment"}`, http.StatusInternalServerError)
		return
	}

	if !updated {
		http.Error(w, `{"error":"Comment not found or unauthorized"}`, http.StatusForbidden)
		return
	}

	w.Write([]byte(`{"message":"Comment updated successfully"}`))
}

//delete comment

func DeleteCommentHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodDelete {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	userID, err := getUserIDFromSession(r)
	if err != nil {
		http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
		return
	}

	commentID := r.URL.Query().Get("comment_id")
	if commentID == "" {
		http.Error(w, `{"error":"comment_id query parameter required"}`, http.StatusBadRequest)
		return
	}

	deleted, err := api.DeleteComment(userID, commentID)
	if err != nil {
		http.Error(w, `{"error":"Failed to delete comment"}`, http.StatusInternalServerError)
		return
	}

	if !deleted {
		http.Error(w, `{"error":"Comment not found or unauthorized"}`, http.StatusForbidden)
		return
	}

	w.Write([]byte(`{"message":"Comment deleted successfully"}`))
}
