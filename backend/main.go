package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"real-time-forum/backend/api"
	"real-time-forum/backend/database"
	"real-time-forum/backend/handlers"
	"real-time-forum/backend/websocket"
	"strings"
)

func main() {
	// The server starts by preparing the database before accepting requests.
	// InitDB opens the SQLite file, and RunMigrations creates missing tables.
	database.InitDB()        // Open DB connection
	database.RunMigrations() // Create tables

	// WebSocket hub keeps all live client connections in one place.
	// It runs in its own goroutine so normal HTTP routes can keep responding.
	hub := websocket.NewHub()
	go hub.Run()

	// Serve static files (frontend)
	fs := http.FileServer(http.Dir("./frontend"))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Prevent stale frontend assets after rebuilds/redeploys.
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")
		path := "./frontend" + r.URL.Path
		if r.URL.Path == "/" {
			path = "./frontend/index.html"
		}
		if _, err := os.Stat(path); err != nil {
			serveAppPage(w, http.StatusNotFound)
			return
		}
		fs.ServeHTTP(w, r)
	})

	// Serve avatars
	http.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("./backend/uploads"))))

	// Routes connect browser requests to their backend handlers.
	// Each handler checks the HTTP method it supports, such as GET or POST.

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
		// /ws is the real-time endpoint. It upgrades HTTP to WebSocket
		// after checking the user's session cookie.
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
	log.Println("Open http://localhost:8080")
	if err := http.ListenAndServe(":8080", recoverServerErrors(http.DefaultServeMux)); err != nil {
		log.Fatal("Server failed:", err)
	}
}

func serveErrorPage(w http.ResponseWriter, status int) {
	serveAppPage(w, status)
}

func serveAppPage(w http.ResponseWriter, status int) {
	body, err := os.ReadFile("./frontend/index.html")
	if err != nil {
		http.Error(w, http.StatusText(status), status)
		return
	}

	if status == http.StatusNotFound || status == http.StatusInternalServerError {
		message := "This page is not available."
		title := "Page not found"
		if status == http.StatusInternalServerError {
			title = "Server error"
			message = "The server hit a problem. Try again in a moment."
		}
		errorScript := fmt.Sprintf(
			`<script>window.__FORUM_ERROR__={status:%d,title:%q,message:%q};</script>`,
			status,
			title,
			message,
		)
		body = []byte(strings.Replace(string(body), `<script src="app.js"></script>`, errorScript+`
  <script src="app.js"></script>`, 1))
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

func recoverServerErrors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Println("Recovered server error:", recovered)
				serveErrorPage(w, http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
