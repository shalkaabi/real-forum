# syntax=docker/dockerfile:1

FROM golang:1.25-bookworm AS builder

WORKDIR /src

# Build dependencies for CGO (go-sqlite3)
RUN apt-get update && apt-get install -y --no-install-recommends build-essential && rm -rf /var/lib/apt/lists/*

COPY go.mod go.sum ./
RUN go mod download

COPY backend ./backend

RUN CGO_ENABLED=1 GOOS=linux go build -o /out/forum-server ./backend

FROM debian:bookworm-slim

WORKDIR /app

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*

# Keep runtime paths expected by the app:
# - ./backend/database/forum.db
# - ./backend/uploads
COPY --from=builder /out/forum-server ./forum-server
COPY --from=builder /src/backend/database ./backend/database
COPY --from=builder /src/backend/uploads ./backend/uploads

# Copy frontend static files
COPY frontend ./frontend

# Persist database/uploads when the container is recreated.
VOLUME ["/app/backend/database", "/app/backend/uploads"]

EXPOSE 8080

CMD ["./forum-server"]

#1 run - docker compose up -d
#2 http://localhost:8080

# if it running - docker compose ps
# to stop it - docker compose down
# restart - docker compose up -d --build
# n restart - docker compose restart



