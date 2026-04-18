# Real-Time Forum

A full-stack single page forum built with Go, SQLite, vanilla JavaScript, and WebSockets.

## Features

- Register, login, and logout with sessions.
- SPA frontend served from one HTML file: `frontend/index.html`.
- Posts feed with categories, comments, and reactions.
- Private real-time chat with online/offline status.
- Chat history pagination: latest 10 messages first, then 10 more on throttled scroll.
- Notifications for interactions.
- Avatar upload support.
- Responsive desktop and phone layouts.

## Tech Stack

- Backend: Go, Gorilla WebSocket, SQLite.
- Frontend: HTML, CSS, vanilla JavaScript.
- Deployment: Docker and Docker Compose.

## Quick Start

```bash restart 
docker compose up -d --build 
```

```bash run 
docker compose up -d 
```

PowerShell:

```powershell
docker compose up -d; Write-Host "Open http://localhost:8080"
```

Open:

```text 
http://localhost:8080
```
push the database :

``` 
git add backend/database/forum.db
git commit -m "Update forum database"
git push

```

Useful commands:

```bash
docker compose ps
docker compose logs -f
docker compose down 
docker compose restart
```

## Local Development

```bash
go mod tidy
go run backend/main.go
```

Then open:

```text
http://localhost:8080
```

SQLite uses CGO, so local Go builds need a working C compiler.

## Project Structure

```text
real-time-forum/
  Dockerfile
  docker-compose.yml
  go.mod
  go.sum
  README.md
  backend/
    main.go
    api/
    database/
      db.go
      migrations.go
    handlers/
    session/
    uploads/
      avatars/
        default.png
    websocket/
  frontend/
    index.html
    app.js
    style.css
    profile.png
```

## Generated Files

These files are local runtime/build artifacts and should not be committed:

- `backend/backend.exe`
- `backend/database/*.db`
- `backend/database/*.db-*`
- uploaded avatar files except `backend/uploads/avatars/default.png`

The app creates `backend/database/forum.db` when it starts if the file does not already exist.

## Main Routes

- `POST /register`
- `POST /login`
- `POST /logout`
- `GET /profile`
- `GET /posts`
- `POST /posts`
- `GET /comments/{post_id}`
- `POST /comments/`
- `GET /categories`
- `GET /chat/users`
- `GET /messages?user_id={id}&limit=10&offset=0`
- `GET /notifications`
- `GET /ws`

## Notes

- The frontend is a single page application. View changes are rendered by `frontend/app.js`.
- 404 and 500 screens are rendered inside the SPA through `frontend/index.html`.
- Runtime data is stored in `backend/database` and `backend/uploads`.
