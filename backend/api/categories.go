package api

import (
	"encoding/json"
	"net/http"
	"real-time-forum/backend/database"
	"real-time-forum/backend/session"

	"github.com/google/uuid"
)

// Category represents a category in API response
type Category struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// GetCategories fetches all categories
func GetCategories(w http.ResponseWriter, r *http.Request) {
	if _, err := session.CheckSession(r); err != nil {
		http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
		return
	}

	rows, err := database.DB.Query(`
		SELECT id, name
		FROM categories
		ORDER BY
			CASE WHEN lower(name) = 'general' THEN 0 ELSE 1 END,
			name COLLATE NOCASE
	`)
	if err != nil {
		http.Error(w, `{"error":"Database error"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var categories []Category

	for rows.Next() {
		var id, name string
		rows.Scan(&id, &name)

		categories = append(categories, Category{
			ID:   id,
			Name: name,
		})
	}

	json.NewEncoder(w).Encode(categories)
}

// GetCategoryByID fetches a single category by ID
func GetCategoryByID(categoryID string) (*Category, error) {
	var c Category
	err := database.DB.QueryRow("SELECT id, name FROM categories WHERE id = ?", categoryID).Scan(&c.ID, &c.Name)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// GetCategoryByName fetches a single category by name
func GetCategoryByName(name string) (*Category, error) {
	var c Category
	err := database.DB.QueryRow("SELECT id, name FROM categories WHERE name = ?", name).Scan(&c.ID, &c.Name)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// CreateCategory creates a new category
func CreateCategory(name string) error {
	_, err := database.DB.Exec(
		"INSERT INTO categories (id, name) VALUES (?, ?)",
		uuid.New().String(),
		name,
	)
	return err
}

// AttachCategoryToPost attaches a category to a post
func AttachCategoryToPost(postID, categoryID string) error {
	_, err := database.DB.Exec(
		"INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)",
		postID,
		categoryID,
	)
	return err
}
