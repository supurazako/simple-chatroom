package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	defaultAddr      = ":8080"
	maxNameLength    = 32
	maxMessageLength = 1000
)

type inboundMessage struct {
	Text string `json:"text"`
}

func main() {
	addr := defaultAddr
	if port := strings.TrimSpace(os.Getenv("PORT")); port != "" {
		addr = ":" + port
	}

	hub := newHub()
	go hub.run()

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir("./frontend/dist")))
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		handleWebSocket(hub, w, r)
	})

	server := &http.Server{
		Addr:              addr,
		Handler:           withLogging(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("listening on %s", addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func decodeInboundMessage(data []byte) (string, error) {
	var payload inboundMessage
	if err := json.Unmarshal(data, &payload); err != nil {
		return "", err
	}

	text := strings.TrimSpace(payload.Text)
	switch {
	case text == "":
		return "", errors.New("message must not be empty")
	case len([]rune(text)) > maxMessageLength:
		return "", errors.New("message too long")
	default:
		return text, nil
	}
}

func sanitizeName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	switch {
	case name == "":
		return "", errors.New("name must not be empty")
	case len([]rune(name)) > maxNameLength:
		return "", errors.New("name too long")
	default:
		return name, nil
	}
}
