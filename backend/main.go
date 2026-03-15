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
	database.InitDB()
	database.RunMigrations()

	hub := websocket.NewHub()
	go hub.Run()

	// API routes FIRST
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/logout", handlers.LogoutHandler)
	http.HandleFunc("/reactions", handlers.ReactToPost)
	http.HandleFunc("/profile/", handlers.PublicProfileHandler)
	http.HandleFunc("/profile", handlers.ProfileHandler)
	http.HandleFunc("/profile/avatar", handlers.UploadAvatarHandler)
	http.HandleFunc("/notifications", handlers.GetNotificationsHandler)
	http.HandleFunc("/notifications/", handlers.GetNotificationsHandler)
	http.HandleFunc("/notifications/read", handlers.MarkNotificationRead)
	http.HandleFunc("/notifications/read/", handlers.MarkNotificationRead)
	http.HandleFunc("/notifications/count", api.GetUnreadNotificationCount)
	http.HandleFunc("/messages", api.GetChatHistory)
	http.HandleFunc("/chat/users", api.GetChatUsers(hub))
	http.HandleFunc("/user/online", api.GetOnlineUsers(hub))
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		websocket.ServeWS(hub, w, r)
	})
	http.HandleFunc("/users/online", api.GetOnlineUsers(hub))
	http.HandleFunc("/categories", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "POST":
			handlers.CreateCategoryHandler(w, r)
		case "GET":
			handlers.GetCategoriesHandler(w, r)
		default:
			http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/post-category", handlers.AttachCategoryToPost)
	http.HandleFunc("/post-category/", handlers.AttachCategoryToPost)

	// Posts
	http.HandleFunc("/posts", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			handlers.GetPostsHandler(w, r)
		case "POST":
			handlers.CreatePostHandler(w, r)
		default:
			http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/posts/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.Contains(path, "/reactions") && r.Method == "GET" {
			handlers.GetPostReactionsHandler(w, r)
		} else if r.Method == "POST" {
			handlers.ReactToPost(w, r)
		} else {
			switch r.Method {
			case "GET":
				handlers.GetPostsHandler(w, r)
			case "POST":
				handlers.CreatePostHandler(w, r)
			case "PUT":
				handlers.UpdatePostHandler(w, r)
			case "DELETE":
				postID := strings.TrimPrefix(path, "/posts/")
				r.URL.RawQuery = "post_id=" + postID
				handlers.DeletePostHandler(w, r)
			default:
				http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
			}
		}
	})

	// Comments
	http.HandleFunc("/comments", handlers.GetCommentsHandler)
	http.HandleFunc("/comments/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.HasSuffix(path, "/react") && r.Method == "POST" {
			handlers.ReactToComment(w, r)
		} else if strings.HasSuffix(path, "/reactions") && r.Method == "GET" {
			handlers.GetCommentReactionsHandler(w, r)
		} else {
			switch r.Method {
			case "GET":
				postID := strings.TrimPrefix(path, "/comments/")
				r.URL.RawQuery = "post_id=" + postID
				handlers.GetCommentsHandler(w, r)
			case "POST":
				handlers.CreateCommentHandler(w, r)
			case "PUT":
				handlers.UpdateCommentHandler(w, r)
			case "DELETE":
				handlers.DeleteCommentHandler(w, r)
			default:
				http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
			}
		}
	})

	// Avatars
	http.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("./backend/uploads"))))

	// Frontend static LAST with index fallback
	fs := http.FileServer(http.Dir("./frontend"))
	http.Handle("/", fs)

	log.Println("Server started on :8080")
	http.ListenAndServe(":8080", nil)
}
