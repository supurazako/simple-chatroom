package main

import (
	"testing"
	"time"
)

func TestHubBroadcastsToAllClients(t *testing.T) {
	h := newHub()
	c1 := &client{name: "alice", send: make(chan outgoingMessage, 4)}
	c2 := &client{name: "bob", send: make(chan outgoingMessage, 4)}
	h.clients[c1] = struct{}{}
	h.clients[c2] = struct{}{}

	msg := outgoingMessage{Type: "chat", Name: "alice", Text: "hello", SentAt: time.Now().UTC().Format(time.RFC3339)}
	h.dispatch(msg)

	if got := assertMessage(t, c1.send); got.Text != "hello" {
		t.Fatalf("expected hello, got %q", got.Text)
	}
	if got := assertMessage(t, c2.send); got.Text != "hello" {
		t.Fatalf("expected hello, got %q", got.Text)
	}
}

func TestHubRegisterAndUnregisterSendSystemMessages(t *testing.T) {
	h := newHub()
	observer := &client{name: "observer", send: make(chan outgoingMessage, 8)}
	target := &client{name: "alice", send: make(chan outgoingMessage, 8)}
	h.clients[observer] = struct{}{}

	go h.run()
	h.register <- target
	msg := assertMessage(t, observer.send)
	if msg.Type != "system" {
		t.Fatalf("expected system message, got %q", msg.Type)
	}
	if msg.Text != "alice joined the chat" {
		t.Fatalf("expected join message, got %q", msg.Text)
	}

	h.unregister <- target
	msg = assertMessage(t, observer.send)
	if msg.Type != "system" {
		t.Fatalf("expected system message, got %q", msg.Type)
	}
	if msg.Text != "alice left the chat" {
		t.Fatalf("expected leave message, got %q", msg.Text)
	}
}

func TestSanitizeName(t *testing.T) {
	name, err := sanitizeName("  alice  ")
	if err != nil {
		t.Fatalf("expected valid name, got %v", err)
	}
	if name != "alice" {
		t.Fatalf("expected trimmed name, got %q", name)
	}

	if _, err := sanitizeName(" "); err == nil {
		t.Fatal("expected empty name error")
	}
}

func TestDecodeInboundMessage(t *testing.T) {
	text, err := decodeInboundMessage([]byte(`{"text":"  hello  "}`))
	if err != nil {
		t.Fatalf("expected valid message, got %v", err)
	}
	if text != "hello" {
		t.Fatalf("expected trimmed message, got %q", text)
	}

	if _, err := decodeInboundMessage([]byte(`{"text":"   "}`)); err == nil {
		t.Fatal("expected validation error for blank message")
	}
}

func TestParseAllowedOrigins(t *testing.T) {
	allowed := parseAllowedOrigins("https://chat.example.com, https://www.example.com/path, invalid, ")

	if _, ok := allowed["https://chat.example.com"]; !ok {
		t.Fatal("expected chat.example.com to be allowed")
	}
	if _, ok := allowed["https://www.example.com"]; !ok {
		t.Fatal("expected www.example.com to be normalized and allowed")
	}
	if _, ok := allowed["invalid"]; ok {
		t.Fatal("did not expect invalid origin to be included")
	}
}

func TestIsOriginAllowed(t *testing.T) {
	const allowed = "https://chat.example.com,https://www.example.com"

	if !isOriginAllowed("https://chat.example.com", allowed) {
		t.Fatal("expected configured origin to be allowed")
	}
	if isOriginAllowed("https://evil.example.com", allowed) {
		t.Fatal("did not expect unconfigured origin to be allowed")
	}
	if isOriginAllowed("", allowed) {
		t.Fatal("did not expect empty origin to be allowed when allowlist is configured")
	}
	if !isOriginAllowed("https://anywhere.example.com", "") {
		t.Fatal("expected all origins to be allowed when ALLOWED_ORIGINS is empty")
	}
}

func assertMessage(t *testing.T, ch <-chan outgoingMessage) outgoingMessage {
	t.Helper()
	select {
	case msg := <-ch:
		return msg
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for message")
	}
	return outgoingMessage{}
}
