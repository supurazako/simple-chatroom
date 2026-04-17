package main

import (
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return isOriginAllowed(r.Header.Get("Origin"), os.Getenv("ALLOWED_ORIGINS"))
	},
}

func isOriginAllowed(originHeader string, allowedOriginsEnv string) bool {
	allowedOrigins := parseAllowedOrigins(allowedOriginsEnv)
	if len(allowedOrigins) == 0 {
		return true
	}

	origin := strings.TrimSpace(originHeader)
	if origin == "" {
		return false
	}

	parsedOrigin, err := url.Parse(origin)
	if err != nil || parsedOrigin.Scheme == "" || parsedOrigin.Host == "" {
		return false
	}

	normalizedOrigin := parsedOrigin.Scheme + "://" + parsedOrigin.Host
	_, ok := allowedOrigins[normalizedOrigin]
	return ok
}

func parseAllowedOrigins(raw string) map[string]struct{} {
	allowed := make(map[string]struct{})

	for _, part := range strings.Split(raw, ",") {
		origin := strings.TrimSpace(part)
		if origin == "" {
			continue
		}

		parsedOrigin, err := url.Parse(origin)
		if err != nil || parsedOrigin.Scheme == "" || parsedOrigin.Host == "" {
			continue
		}

		allowed[parsedOrigin.Scheme+"://"+parsedOrigin.Host] = struct{}{}
	}

	return allowed
}

type client struct {
	hub  *hub
	conn *websocket.Conn
	send chan outgoingMessage
	name string
}

func handleWebSocket(hub *hub, w http.ResponseWriter, r *http.Request) {
	name, err := sanitizeName(r.URL.Query().Get("name"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	c := &client{
		hub:  hub,
		conn: conn,
		send: make(chan outgoingMessage, 32),
		name: name,
	}

	hub.register <- c

	go c.writePump()
	c.readPump()
}

func (c *client) readPump() {
	defer func() {
		c.hub.unregister <- c
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			break
		}

		text, err := decodeInboundMessage(data)
		if err != nil {
			continue
		}

		c.hub.broadcast <- outgoingMessage{
			Type:   "chat",
			Name:   c.name,
			Text:   text,
			SentAt: time.Now().UTC().Format(time.RFC3339),
		}
	}
}

func (c *client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.conn.WriteJSON(msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
