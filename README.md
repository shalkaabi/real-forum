# Real-Time Forum

A full-stack real-time forum application built with Go backend and vanilla JavaScript frontend. Supports posts, comments, reactions, user profiles, real-time chat via WebSockets, notifications, and categories.

## Team
- Shaikha Alkaabi
- Fatima Darraj

## Features
- **User Authentication**: Register, login, logout with session management.
- **Posts & Comments**: Create, read, update, delete posts and comments. Threaded comments.
- **Reactions**: React to posts and comments (like/dislike).
- **Real-Time Chat**: Private messaging and online user status via WebSockets.
- **Profiles**: Public/private profiles, avatar uploads.
- **Notifications**: Real-time notifications for interactions.
- **Categories**: Organize posts into categories.
- **File Uploads**: Avatar images.
- **Responsive Frontend**: Vanilla JS SPA with CSS styling.

## Tech Stack
- **Backend**: Go 1.25, Gorilla WebSocket, SQLite3.
- **Database**: SQLite (`backend/database/forum.db`).
- **Frontend**: HTML/JS/CSS (no frameworks).
- **Deployment**: Docker & docker-compose.

## Quick Start (Docker)

1. Clone the repo:
   ```
   git clone <repo> &amp;&amp; cd real-time-forum
   ```

2. Start the app:
   ```
   docker compose up -d --build
   ```

3. Open in browser: [http://localhost:8080](http://localhost:8080)

**Useful Commands**:
- Check status: `docker compose ps`
- Stop: `docker compose down`
- Restart: `docker compose up -d --build`
- View logs: `docker compose logs -f`

Data persists in `./backend/database` and `./backend/uploads`.

## Local Development

1. Install Go 1.25+.
2. Install dependencies:
   ```
   go mod tidy
   ```
   (Requires CGO for SQLite: install build-essential on Linux/Debian).

3. Run:
   ```
   go run backend/main.go
   ```

4. Open [http://localhost:8080](http://localhost:8080)

## API Endpoints

Base URL: `http://localhost:8080`

### Auth
- `POST /register` - Create account
- `POST /login` - Login
- `POST /logout` - Logout

### Posts
- `GET/POST /posts` - List/create
- `GET/PUT/DELETE /posts/:id`

### Comments
- `GET/POST /comments/:post_id`
- `PUT/DELETE /comments/:id`

### Reactions
- `POST /reactions`, `/posts/:id/reactions`, `/comments/:id/react`

### Profiles
- `GET/POST /profile` - Own profile
- `GET /profile/:id` - Public profile
- `POST /profile/avatar` - Upload avatar

### Chat
- `/ws` - WebSocket connect
- `GET /messages` - Chat history
- `GET /chat/users`, `/users/online` - Users list

### Notifications
- `GET /notifications` - List
- `POST /notifications/read/:id` - Mark read

### Categories
- `GET/POST /categories`
- `POST /post-category` - Attach to post

Static files served from `/uploads/` and `/frontend/`.

## Database
SQLite file: `backend/database/forum.db`. Migrations in `backend/database/migrations.go`.

## Project Structure
Full directory structure:

```
real-time-forum/
├── cookies.txt
├── docker-compose.yml
├── dockerfile
├── go.mod
├── go.sum
├── README.md
├── backend/
│   ├── backend.exe
│   ├── main.go
│   ├── api/
│   │   ├── auth.go
│   │   ├── categories.go
│   │   ├── comment.go
│   │   ├── messages.go
│   │   ├── notifications.go
│   │   ├── post.go
│   │   ├── profiles.go
│   │   └── user.go
│   ├── database/
│   │   ├── db.go
│   │   ├── migrations.go
│   │   ├── forum.db
│   │   ├── forum.from.container.verify.db
│   │   └── forum.container.db
│   ├── handlers/
│   │   ├── auth.go
│   │   ├── categories.go
│   │   ├── comments.go
│   │   ├── Notifications.go
│   │   ├── posts.go
│   │   ├── profiles.go
│   │   └── reactions.go
│   ├── session/
│   │   └── session.go
│   ├── uploads/
│   │   └── avatars/
│   │       └── default.png
│   └── websocket/
│       ├── client.go
│       ├── hub.go
│       └── private_chat.go
└── frontend/
    ├── app.js
    ├── index.html
    └── style.css
```

## Screenshots
*(Add screenshots of forum UI, chat, etc.)*

## Contributing
1. Fork & clone.
2. Create branch: `git checkout -b feature/xyz`.
3. Commit: `git commit -m \"feat: description\"`.
4. Push & PR.

## License
MIT

