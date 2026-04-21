package database

import (
	"log"
	"strings"
)

// RunMigrations creates all the tables for the real-time forum project
func RunMigrations() {
	// Enable foreign key support so SQLite enforces relations between
	// users, posts, comments, reactions, notifications, and messages.
	_, err := DB.Exec(`PRAGMA foreign_keys = ON;`)
	if err != nil {
		log.Fatal("Failed to enable foreign keys:", err)
	}

	// Each CREATE TABLE IF NOT EXISTS query is safe to run every startup.
	// Existing tables stay untouched, and missing tables are created.
	queries := []string{
		// USERS
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			nickname TEXT UNIQUE NOT NULL,
			email TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			age INTEGER,
			gender TEXT,
			first_name TEXT,
			last_name TEXT,
			avatar TEXT DEFAULT 'default.png',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,

		// SESSIONS
		`CREATE TABLE IF NOT EXISTS sessions (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			expires_at DATETIME,
			FOREIGN KEY (user_id) REFERENCES users(id)
		);`,

		// CATEGORIES
		`CREATE TABLE IF NOT EXISTS categories (
			id TEXT PRIMARY KEY,
			name TEXT UNIQUE NOT NULL
		);`,

		// POSTS
		`CREATE TABLE IF NOT EXISTS posts (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			title TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id)
		);`,

		// MANY-TO-MANY: post_categories
		`CREATE TABLE IF NOT EXISTS post_categories (
			post_id TEXT NOT NULL,
			category_id TEXT NOT NULL,
			PRIMARY KEY (post_id, category_id),
			FOREIGN KEY (post_id) REFERENCES posts(id),
			FOREIGN KEY (category_id) REFERENCES categories(id)
		);`,

		// COMMENTS
		`CREATE TABLE IF NOT EXISTS comments (
			id TEXT PRIMARY KEY,
			post_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (post_id) REFERENCES posts(id),
			FOREIGN KEY (user_id) REFERENCES users(id)
		);`,

		// POST REACTIONS (likes/dislikes)
		`CREATE TABLE IF NOT EXISTS post_reactions (
    id TEXT PRIMARY KEY,
    post_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    reaction TEXT NOT NULL CHECK(reaction IN ('like','dislike')),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,

    UNIQUE(user_id, post_id),

    FOREIGN KEY (post_id) REFERENCES posts(id),
    FOREIGN KEY (user_id) REFERENCES users(id)
);`,

		// COMMENT REACTIONS (likes/dislikes)
		`CREATE TABLE IF NOT EXISTS comment_reactions (
    id TEXT PRIMARY KEY,
    comment_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    reaction TEXT NOT NULL CHECK(reaction IN ('like','dislike')),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,

    UNIQUE(user_id, comment_id),

    FOREIGN KEY (comment_id) REFERENCES comments(id),
    FOREIGN KEY (user_id) REFERENCES users(id)
);
`,

		//notifications

		`CREATE TABLE IF NOT EXISTS notifications (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,        
    actor_id TEXT NOT NULL,        
    post_id TEXT,                 
    comment_id TEXT,              
    type TEXT NOT NULL CHECK(type IN ('like', 'dislike', 'comment', 'message')),  
    read INTEGER DEFAULT 0,        -- 0 = unread, 1 = read
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY(user_id) REFERENCES users(id),
    FOREIGN KEY(actor_id) REFERENCES users(id),
    FOREIGN KEY(post_id) REFERENCES posts(id),
    FOREIGN KEY(comment_id) REFERENCES comments(id)
);`,

		// PRIVATE MESSAGES
		`CREATE TABLE IF NOT EXISTS messages (
			id TEXT PRIMARY KEY,
			sender_id TEXT NOT NULL,
			receiver_id TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (sender_id) REFERENCES users(id),
			FOREIGN KEY (receiver_id) REFERENCES users(id)
		);`,

		// INDEXES for faster queries
		`CREATE INDEX IF NOT EXISTS idx_messages_users 
			ON messages(sender_id, receiver_id, created_at);`,

		`CREATE INDEX IF NOT EXISTS idx_posts_created 
			ON posts(created_at);`,

		`CREATE INDEX IF NOT EXISTS idx_notifications_user ON 
			notifications(user_id, read, created_at);`,

		`CREATE INDEX IF NOT EXISTS idx_messages_chat
ON messages(sender_id, receiver_id, created_at);`,
	}

	for _, q := range queries {
		if _, err := DB.Exec(q); err != nil {
			log.Fatal("Migration error:", err)
		}
	}
	ensureNotificationTypesSupported()

	log.Println("Database migrations completed successfully")
}

func ensureNotificationTypesSupported() {
	var tableSQL string
	err := DB.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'notifications'`).Scan(&tableSQL)
	if err != nil || (strings.Contains(tableSQL, "'dislike'") && strings.Contains(tableSQL, "'message'")) {
		return
	}

	_, err = DB.Exec(`
		PRAGMA foreign_keys = OFF;
		CREATE TABLE notifications_new (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			actor_id TEXT NOT NULL,
			post_id TEXT,
			comment_id TEXT,
			type TEXT NOT NULL CHECK(type IN ('like', 'dislike', 'comment', 'message')),
			read INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(user_id) REFERENCES users(id),
			FOREIGN KEY(actor_id) REFERENCES users(id),
			FOREIGN KEY(post_id) REFERENCES posts(id),
			FOREIGN KEY(comment_id) REFERENCES comments(id)
		);
		INSERT INTO notifications_new (id, user_id, actor_id, post_id, comment_id, type, read, created_at)
			SELECT id, user_id, actor_id, post_id, comment_id, type, read, created_at FROM notifications;
		DROP TABLE notifications;
		ALTER TABLE notifications_new RENAME TO notifications;
		CREATE INDEX IF NOT EXISTS idx_notifications_user ON notifications(user_id, read, created_at);
		PRAGMA foreign_keys = ON;
	`)
	if err != nil {
		log.Fatal("Notification migration error:", err)
	}
}
