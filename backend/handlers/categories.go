package handlers

import (
	"encoding/json"
	"net/http"
	"real-time-forum/backend/api"
)

type CategoryInput struct {
	Name string `json:"name"`
}

func CreateCategoryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var input CategoryInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, `{"error":"Invalid input"}`, http.StatusBadRequest)
		return
	}

	if input.Name == "" {
		http.Error(w, `{"error":"Category name required"}`, http.StatusBadRequest)
		return
	}

	err := api.CreateCategory(input.Name)
	if err != nil {
		http.Error(w, `{"error":"Category already exists"}`, http.StatusBadRequest)
		return
	}

	w.Write([]byte(`{"status":"category created"}`))
}

func GetCategoriesHandler(w http.ResponseWriter, r *http.Request) {
	api.GetCategories(w, r)
}

func AttachCategoryToPost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	postID := r.URL.Query().Get("post_id")
	categoryID := r.URL.Query().Get("category_id")

	if postID == "" || categoryID == "" {
		http.Error(w, `{"error":"Missing parameters"}`, http.StatusBadRequest)
		return
	}

	err := api.AttachCategoryToPost(postID, categoryID)
	if err != nil {
		http.Error(w, `{"error":"Already attached or invalid IDs"}`, http.StatusBadRequest)
		return
	}

	w.Write([]byte(`{"status":"attached"}`))
}
