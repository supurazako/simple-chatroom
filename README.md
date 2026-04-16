# simple-chatroom

Single-room chat app built with Go, Gorilla WebSocket, and vanilla HTML/CSS/JS, with Vite for frontend development and bundling.

## Features

- Single room chat with display-name entry on join
- Real-time broadcast over WebSocket
- In-memory only, with no database and no message history replay
- Material Design 3 inspired UI using plain HTML/CSS
- Vite dev server with HMR for frontend development
- Docker support and Go unit tests

## Requirements

- Go 1.24.2 or later
- Node.js 22 or later for frontend development

## Run locally

Start the backend:

```bash
go mod download
go run .
```

Open `http://localhost:8080`.
This is the backend origin. During Vite development, open the frontend on port `5173` instead.
If you want the Go server itself to serve the frontend, build the Vite app first with `cd frontend && npm install && npm run build`.

You can also override the port:

```bash
PORT=3000 go run .
```

In another terminal, start the Vite frontend:

```bash
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173`.

## Run with Docker

```bash
docker build -t simple-chat .
docker run --rm -p 8080:8080 simple-chat
```

Open `http://localhost:8080`.

## Run with Docker Compose

```bash
docker compose up --build
```

Open `http://localhost:5173` for Vite development with HMR.
The Go backend remains available on `http://localhost:8080`.

## Test

```bash
go test ./...
```

## Manual verification

1. Open the app in two browser tabs.
2. Join with different names.
3. Send messages from each tab and confirm both tabs receive them.
4. Close one tab and confirm a leave system message appears in the other tab.
5. Reload a tab and confirm old chat messages are not restored.
