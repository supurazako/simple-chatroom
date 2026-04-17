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

## Temporary Public Access From a Mac

This app is easiest to publish as a single service: Go serves the built frontend and handles `/ws` on the same origin.

For study sessions or demos, run it on your Mac only while the event is active, then stop it afterward.

### 1. Build and start the app

```bash
docker build -t simple-chat .
docker run --rm \
  -p 8080:8080 \
  -e PORT=8080 \
  -e ALLOWED_ORIGINS=https://chat.example.com \
  simple-chat
```

Replace `https://chat.example.com` with the public URL that Cloudflare Tunnel will expose.

### 2. Expose the local server with Cloudflare Tunnel

Install `cloudflared`, authenticate it with your Cloudflare account, create a named tunnel, and map a hostname such as `chat.example.com` to `http://127.0.0.1:8080`.

After the tunnel is created, start it before the session:

```bash
cloudflared tunnel run simple-chat
```

### 3. Verify before the session starts

1. Open the public URL on two devices or two browser tabs.
2. Join with different names.
3. Send messages from each side and confirm both receive them.
4. Close one tab and confirm the other tab shows the leave message.

### Notes

- `ALLOWED_ORIGINS` is a comma-separated allowlist for browser WebSocket origins. Leave it empty for local development, but set it in public runs.
- If your Mac sleeps, the app and tunnel become unavailable. Disable sleep for the event duration.
- This setup is intended for temporary public access, not for always-on production hosting.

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
