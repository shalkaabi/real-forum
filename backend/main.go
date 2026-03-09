package main

import (
	"log"
	"net/http"
	"real-time-forum/backend/api"
	"real-time-forum/backend/database"
	"real-time-forum/backend/handlers"
	"real-time-forum/backend/websocket"
	"strings"
)

func main() {
	database.InitDB()        // Open DB connection
	database.RunMigrations() // Create tables

	// WebSocket
	hub := websocket.NewHub()
	go hub.Run()

	// Serve static files (frontend)
	fs := http.FileServer(http.Dir("./frontend"))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Prevent stale frontend assets after rebuilds/redeploys.
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")
		fs.ServeHTTP(w, r)
	})

	// Serve avatars
	http.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("./backend/uploads"))))

	// Routes

	http.HandleFunc("/protected-route", handlers.ProtectedRouteHandler)
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/logout", handlers.LogoutHandler) // Logout handler
	http.HandleFunc("/reactions", handlers.ReactToPost)
	http.HandleFunc("/profile", handlers.ProfileHandler)                // GET and PUT for profile
	http.HandleFunc("/profile/avatar", handlers.UploadAvatarHandler)    // POST for avatar upload
	http.HandleFunc("/notifications", handlers.GetNotificationsHandler) // Notifications
	http.HandleFunc("/notifications/", handlers.GetNotificationsHandler)
	http.HandleFunc("/notifications/read", handlers.MarkNotificationRead)
	http.HandleFunc("/notifications/read/", handlers.MarkNotificationRead)
	http.HandleFunc("/messages", api.GetChatHistory)
	http.HandleFunc("/chat/users", api.GetChatUsers(hub))

	http.HandleFunc("/user/online", api.GetOnlineUsers(hub))
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		websocket.ServeWS(hub, w, r)
	})

	http.HandleFunc("/users/online", api.GetOnlineUsers(hub))

	// Categories
	http.HandleFunc("/categories", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handlers.CreateCategoryHandler(w, r)
		case http.MethodGet:
			handlers.GetCategoriesHandler(w, r)
		default:
			http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		}
	})

	// Attach category to post (robust)
	http.HandleFunc("/post-category", func(w http.ResponseWriter, r *http.Request) {
		log.Println("POST CATEGORY HIT:", r.Method, r.URL.Path, r.URL.RawQuery)

		if r.Method != http.MethodPost {
			http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
			return
		}

		handlers.AttachCategoryToPost(w, r)
	})

	// Optional: handle trailing slash automatically
	http.HandleFunc("/post-category/", func(w http.ResponseWriter, r *http.Request) {
		log.Println("POST CATEGORY (slash) HIT:", r.Method, r.URL.Path, r.URL.RawQuery)

		if r.Method != http.MethodPost {
			http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
			return
		}

		handlers.AttachCategoryToPost(w, r)
	})

	// Explicit routes for reactions before the general /posts handler
	http.HandleFunc("/posts/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		// Check for /posts/{id}/reactions
		if strings.Contains(path, "/reactions") && r.Method == http.MethodGet {
			handlers.GetPostReactionsHandler(w, r)
		} else if strings.HasSuffix(path, "/react") {
			handlers.ReactToPost(w, r)
		} else {
			// Regular posts handling
			switch r.Method {
			case http.MethodGet:
				handlers.GetPostsHandler(w, r)
			case http.MethodPost:
				handlers.CreatePostHandler(w, r)
			case http.MethodPut:
				handlers.UpdatePostHandler(w, r)
			case http.MethodDelete:
				// Extract post ID from path: /posts/{id} -> add as query param
				postID := strings.TrimPrefix(path, "/posts/")
				if postID != "" && postID != path {
					query := r.URL.Query()
					query.Set("post_id", postID)
					r.URL.RawQuery = query.Encode()
				}
				handlers.DeletePostHandler(w, r)
			default:
				http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
			}
		}
	})

	http.HandleFunc("/posts", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/react") {
			handlers.ReactToPost(w, r)
		} else if strings.HasSuffix(r.URL.Path, "/reactions") && r.Method == http.MethodGet {
			handlers.GetPostReactionsHandler(w, r)
		} else {
			switch r.Method {
			case http.MethodGet:
				handlers.GetPostsHandler(w, r)
			case http.MethodPost:
				handlers.CreatePostHandler(w, r)
			case http.MethodPut:
				handlers.UpdatePostHandler(w, r)
			case http.MethodDelete:
				// Extract post ID from path: /posts/{id} -> add as query param
				postID := strings.TrimPrefix(r.URL.Path, "/posts/")
				if postID != "" && postID != r.URL.Path {
					query := r.URL.Query()
					query.Set("post_id", postID)
					r.URL.RawQuery = query.Encode()
				}
				handlers.DeletePostHandler(w, r)
			default:
				http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
			}
		}
	})

	http.HandleFunc("/comments/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/react") {
			handlers.ReactToComment(w, r)
		} else if strings.HasSuffix(r.URL.Path, "/reactions") && r.Method == http.MethodGet {
			handlers.GetCommentReactionsHandler(w, r)
		} else {
			// handle GET/POST/PUT/DELETE for /comments
			switch r.Method {
			case http.MethodGet:
				// Extract post ID from path: /comments/{postId} -> add as query param
				postID := strings.TrimPrefix(r.URL.Path, "/comments/")
				if postID != "" && postID != r.URL.Path {
					query := r.URL.Query()
					query.Set("post_id", postID)
					r.URL.RawQuery = query.Encode()
				}
				handlers.GetCommentsHandler(w, r)
			case http.MethodPost:
				handlers.CreateCommentHandler(w, r)
			case http.MethodPut:
				handlers.UpdateCommentHandler(w, r)
			case http.MethodDelete:
				handlers.DeleteCommentHandler(w, r)
			default:
				http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
			}
		}
	})

	log.Println("Server started on :8080")
	// Add your routes here
	http.ListenAndServe(":8080", nil)
}
