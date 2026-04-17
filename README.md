# simple-chatroom

Single-room chat app built with Go, Gorilla WebSocket, and vanilla HTML/CSS/JS, with Vite for frontend development and bundling.

## Features

- Single room chat with display-name entry on join
- Real-time broadcast over WebSocket
- In-memory only, with no database and no message history replay
- Material Design 3 inspired UI using plain HTML/CSS
- Vite dev server with HMR for frontend development
- Docker-based development and runtime

## Requirements

- Docker
- Docker Compose

## Development with Docker Compose

Start all services:

```bash
docker compose up --build
```

Open `http://localhost:5173`.

This is the Vite development server with HMR enabled.
The Go backend remains available on `http://localhost:8080`.

Frontend edits under `frontend/` are bind-mounted into the container, so saving `frontend/src/main.js`, `frontend/src/styles.css`, or `frontend/index.html` reloads the browser automatically.

Stop services:

```bash
docker compose down
```

## Production-like Docker Run

Build the app image:

```bash
docker build -t simple-chat .
```

Run the container:

```bash
docker run --rm -p 8080:8080 simple-chat
```

Open `http://localhost:8080`.

This path serves the built frontend from Go and does not provide HMR.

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
