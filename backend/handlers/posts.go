package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"real-time-forum/backend/api"
	"real-time-forum/backend/websocket"
	"strings"
)

const (
	maxPostTitleLength   = 120
	maxPostContentLength = 1200
)

type CreatePostInput struct {
	Title      string   `json:"title"`
	Content    string   `json:"content"`
	Categories []string `json:"categories"` // category names
}

// Standard JSON response structure
type JSONResponse struct {
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

// Post structure for JSON output
type Post struct {
	ID      string `json:"id"`
	UserID  string `json:"user_id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Author  string `json:"author,omitempty"` // nickname
	Avatar  string `json:"avatar"`           // profile picture
}

type UpdatePostInput struct {
	PostID  string `json:"post_id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

// CreatePost handles creating a new forum post
func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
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

	var input CreatePostInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, `{"error":"Invalid input"}`, http.StatusBadRequest)
		return
	}

	input.Title = strings.TrimSpace(input.Title)
	input.Content = strings.TrimSpace(input.Content)

	if input.Title == "" || input.Content == "" {
		http.Error(w, `{"error":"Title and content are required"}`, http.StatusBadRequest)
		return
	}
	if len([]rune(input.Title)) > maxPostTitleLength || len([]rune(input.Content)) > maxPostContentLength {
		http.Error(w, fmt.Sprintf(`{"error":"Post title must be %d characters or fewer and content must be %d characters or fewer"}`, maxPostTitleLength, maxPostContentLength), http.StatusBadRequest)
		return
	}

	postID, err := api.CreatePost(userID, input.Title, input.Content)
	if err != nil {
		http.Error(w, `{"error":"Failed to create post"}`, http.StatusInternalServerError)
		return
	}

	// Attach categories if provided
	if len(input.Categories) > 0 {
		for _, catName := range input.Categories {
			catName = strings.TrimSpace(catName)
			if catName == "" {
				continue
			}
			// Get category by name
			category, err := api.GetCategoryByName(catName)
			if err != nil {
				continue // Skip invalid categories
			}
			// Attach category to post
			api.AttachCategoryToPost(postID, category.ID)
		}
	}

	if hub := websocket.GetHub(); hub != nil {
		if post, err := api.GetPostByID(postID); err == nil && post != nil {
			hub.Broadcast(map[string]interface{}{
				"type": "post_created",
				"post": post,
			})
		}
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"message":"Post created successfully"}`))
}

// GetPostsHandler handles fetching posts - delegates to api.GetPosts
func GetPostsHandler(w http.ResponseWriter, r *http.Request) {
	api.GetPosts(w, r)
}

//edit post

func UpdatePostHandler(w http.ResponseWriter, r *http.Request) {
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

	var input UpdatePostInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, `{"error":"Invalid input"}`, http.StatusBadRequest)
		return
	}

	input.Title = strings.TrimSpace(input.Title)
	input.Content = strings.TrimSpace(input.Content)
	if input.PostID == "" || input.Title == "" || input.Content == "" {
		http.Error(w, `{"error":"Post ID, title and content are required"}`, http.StatusBadRequest)
		return
	}
	if len([]rune(input.Title)) > maxPostTitleLength || len([]rune(input.Content)) > maxPostContentLength {
		http.Error(w, fmt.Sprintf(`{"error":"Post title must be %d characters or fewer and content must be %d characters or fewer"}`, maxPostTitleLength, maxPostContentLength), http.StatusBadRequest)
		return
	}

	// Ensure only the post author can update
	updated, err := api.UpdatePost(userID, input.PostID, input.Title, input.Content)
	if err != nil {
		http.Error(w, `{"error":"Failed to update post"}`, http.StatusInternalServerError)
		return
	}

	if !updated {
		http.Error(w, `{"error":"Post not found or unauthorized"}`, http.StatusForbidden)
		return
	}

	w.Write([]byte(`{"message":"Post updated successfully"}`))
}

//delete post

func DeletePostHandler(w http.ResponseWriter, r *http.Request) {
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

	postID := r.URL.Query().Get("post_id")
	if postID == "" {
		pathPostID := strings.TrimPrefix(r.URL.Path, "/posts/")
		pathPostID = strings.Trim(pathPostID, "/")
		if pathPostID != "" && pathPostID != r.URL.Path {
			postID = pathPostID
		}
	}
	if postID == "" {
		http.Error(w, `{"error":"post_id query parameter required"}`, http.StatusBadRequest)
		return
	}

	deleted, err := api.DeletePost(userID, postID)
	if err != nil {
		http.Error(w, `{"error":"Failed to delete post"}`, http.StatusInternalServerError)
		return
	}

	if !deleted {
		http.Error(w, `{"error":"Post not found or unauthorized"}`, http.StatusForbidden)
		return
	}

	if hub := websocket.GetHub(); hub != nil {
		hub.Broadcast(map[string]interface{}{
			"type":    "post_deleted",
			"post_id": postID,
		})
	}

	w.Write([]byte(`{"message":"Post deleted successfully"}`))
}
