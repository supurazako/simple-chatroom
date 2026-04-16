package main

import "time"

type outgoingMessage struct {
	Type   string `json:"type"`
	Name   string `json:"name,omitempty"`
	Text   string `json:"text"`
	SentAt string `json:"sent_at"`
}

type hub struct {
	clients    map[*client]struct{}
	register   chan *client
	unregister chan *client
	broadcast  chan outgoingMessage
}

func newHub() *hub {
	return &hub{
		clients:    make(map[*client]struct{}),
		register:   make(chan *client),
		unregister: make(chan *client),
		broadcast:  make(chan outgoingMessage, 32),
	}
}

func (h *hub) run() {
	for {
		select {
		case c := <-h.register:
			h.clients[c] = struct{}{}
			h.sendSystemMessage(c.name + " joined the chat")
		case c := <-h.unregister:
			if _, ok := h.clients[c]; !ok {
				continue
			}
			delete(h.clients, c)
			close(c.send)
			h.sendSystemMessage(c.name + " left the chat")
		case msg := <-h.broadcast:
			h.dispatch(msg)
		}
	}
}

func (h *hub) dispatch(msg outgoingMessage) {
	for c := range h.clients {
		select {
		case c.send <- msg:
		default:
			delete(h.clients, c)
			close(c.send)
		}
	}
}

func (h *hub) sendSystemMessage(text string) {
	h.dispatch(outgoingMessage{
		Type:   "system",
		Text:   text,
		SentAt: time.Now().UTC().Format(time.RFC3339),
	})
}
