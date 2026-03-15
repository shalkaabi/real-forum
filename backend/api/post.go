package api

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"real-time-forum/backend/database"

	"github.com/google/uuid"
)

// PostResponse represents a post in API response
type PostResponse struct {
	ID         string   `json:"id"`
	UserID     string   `json:"user_id"`
	Title      string   `json:"title"`
	Content    string   `json:"content"`
	Author     string   `json:"author"`
	Avatar     string   `json:"avatar"`
	Likes      int      `json:"likes"`
	Dislikes   int      `json:"dislikes"`
	CreatedAt  string   `json:"created_at"`
	Categories []string `json:"categories"`
}

// GetPosts fetches posts with filtering, sorting, and pagination
func GetPosts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	// Query params
	q := r.URL.Query().Get("q")
	categoryID := r.URL.Query().Get("category_id")
	sort := r.URL.Query().Get("sort") // "newest", "oldest", "most_liked"
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	// Pagination defaults
	page, limit := 1, 10
	if pageStr != "" {
		fmt.Sscan(pageStr, &page)
	}
	if limitStr != "" {
		fmt.Sscan(limitStr, &limit)
	}
	offset := (page - 1) * limit

	// Base query with likes/dislikes counts
	query := `
	SELECT 
		posts.id, posts.user_id, posts.title, posts.content, posts.created_at,
		users.nickname, users.avatar,
		COALESCE(likes_count, 0) as likes,
		COALESCE(dislikes_count, 0) as dislikes
	FROM posts
	JOIN users ON posts.user_id = users.id
	LEFT JOIN (
		SELECT post_id, 
			SUM(CASE WHEN reaction='like' THEN 1 ELSE 0 END) as likes_count,
			SUM(CASE WHEN reaction='dislike' THEN 1 ELSE 0 END) as dislikes_count
		FROM post_reactions 
		GROUP BY post_id
	) reactions ON reactions.post_id = posts.id
	`
	args := []interface{}{}

	// Join with post_categories if filtering by category
	if categoryID != "" {
		query += "JOIN post_categories pc ON pc.post_id = posts.id WHERE pc.category_id = ? "
		args = append(args, categoryID)
	} else {
		query += "WHERE 1=1 "
	}

	// Search by title/content
	if q != "" {
		query += "AND (posts.title LIKE ? OR posts.content LIKE ?) "
		searchPattern := "%" + q + "%"
		args = append(args, searchPattern, searchPattern)
	}

	// Sorting - all use same base query now
	switch sort {
	case "oldest":
		query += "ORDER BY posts.created_at ASC "
	case "most_liked":
		query += "ORDER BY likes DESC "
	default: // newest
		query += "ORDER BY posts.created_at DESC "
	}

	// Add pagination
	query += " LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		http.Error(w, `{"error":"Failed to fetch posts"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var posts []PostResponse
	for rows.Next() {
		var p PostResponse
		var likes, dislikes int
		if err := rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Content, &p.CreatedAt, &p.Author, &p.Avatar, &likes, &dislikes); err != nil {
			continue
		}
		p.Likes = likes
		p.Dislikes = dislikes
		// Fetch categories for this post
		categories, _ := GetCategoriesForPost(p.ID)
		p.Categories = categories
		posts = append(posts, p)
	}

	json.NewEncoder(w).Encode(posts)
}

// GetPostByID fetches a single post by ID
func GetPostByID(postID string) (*PostResponse, error) {
	var p PostResponse
	var likes, dislikes int
	err := database.DB.QueryRow(`
		SELECT 
			posts.id, posts.user_id, posts.title, posts.content, posts.created_at,
			users.nickname, users.avatar,
			COALESCE(likes_count, 0) as likes,
			COALESCE(dislikes_count, 0) as dislikes
		FROM posts
		JOIN users ON posts.user_id = users.id
		LEFT JOIN (
			SELECT post_id, 
				SUM(CASE WHEN reaction='like' THEN 1 ELSE 0 END) as likes_count,
				SUM(CASE WHEN reaction='dislike' THEN 1 ELSE 0 END) as dislikes_count
			FROM post_reactions 
			GROUP BY post_id
		) reactions ON reactions.post_id = posts.id
		WHERE posts.id = ?
	`, postID).Scan(&p.ID, &p.UserID, &p.Title, &p.Content, &p.CreatedAt, &p.Author, &p.Avatar, &likes, &dislikes)

	p.Likes = likes
	p.Dislikes = dislikes

	if err != nil {
		return nil, err
	}

	// Fetch categories for this post
	categories, _ := GetCategoriesForPost(p.ID)
	p.Categories = categories

	return &p, nil
}

// PostExists checks if a post exists
func PostExists(postID string) (bool, error) {
	var exists bool
	err := database.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM posts WHERE id = ?)`, postID).Scan(&exists)
	return exists, err
}

// GetPostsByUser fetches all posts by a specific user
func GetPostsByUser(userID string) ([]PostResponse, error) {
	rows, err := database.DB.Query(`
		SELECT posts.id, posts.user_id, posts.title, posts.content, posts.created_at,
		       users.nickname, users.avatar
		FROM posts
		JOIN users ON posts.user_id = users.id
		WHERE posts.user_id = ?
		ORDER BY posts.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []PostResponse
	for rows.Next() {
		var p PostResponse
		if err := rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Content, &p.CreatedAt, &p.Author, &p.Avatar); err != nil {
			continue
		}
		// Fetch categories for this post
		categories, _ := GetCategoriesForPost(p.ID)
		p.Categories = categories
		posts = append(posts, p)
	}

	return posts, nil
}

// GetCategoriesForPost fetches categories for a specific post
func GetCategoriesForPost(postID string) ([]string, error) {
	rows, err := database.DB.Query(`
		SELECT c.name FROM categories c
		JOIN post_categories pc ON pc.category_id = c.id
		WHERE pc.post_id = ?
	`, postID)
	if err != nil {
		if err == sql.ErrNoRows {
			return []string{}, nil
		}
		return nil, err
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			continue
		}
		categories = append(categories, name)
	}

	return categories, nil
}

// UpdatePost updates a post's title and content
func UpdatePost(userID, postID, title, content string) (bool, error) {
	res, err := database.DB.Exec(`
		UPDATE posts
		SET title = ?, content = ?
		WHERE id = ? AND user_id = ?`,
		title, content, postID, userID,
	)
	if err != nil {
		return false, err
	}

	rowsAffected, _ := res.RowsAffected()
	return rowsAffected > 0, nil
}

// DeletePost deletes a post
func DeletePost(userID, postID string) (bool, error) {
	res, err := database.DB.Exec(`
		DELETE FROM posts
		WHERE id = ? AND user_id = ?`,
		postID, userID,
	)
	if err != nil {
		return false, err
	}

	rowsAffected, _ := res.RowsAffected()
	return rowsAffected > 0, nil
}

// CreatePost creates a new post
func CreatePost(userID, title, content string) (string, error) {
	postID := uuid.New().String()
	_, err := database.DB.Exec(`
		INSERT INTO posts (id, user_id, title, content)
		VALUES (?, ?, ?, ?)`,
		postID, userID, title, content,
	)
	if err != nil {
		return "", err
	}
	return postID, nil
}
