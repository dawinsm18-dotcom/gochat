package main

import (
	"encoding/json"
	"sort"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Message struct {
	Type     string   `json:"type"`
	Username string   `json:"username,omitempty"`
	Text     string   `json:"text,omitempty"`
	Time     string   `json:"time,omitempty"`
	Users    []string `json:"users,omitempty"`
}

type Hub struct {
	clients    map[*Client]bool
	broadcast  chan Message
	register   chan *Client
	unregister chan *Client
	dbPool     *pgxpool.Pool

	// Stores usernames that have connected during this server session.
	previousUsers map[string]string

	mu sync.RWMutex
}

func newHub(dbPool *pgxpool.Pool) *Hub {
	return &Hub{
		clients:       make(map[*Client]bool),
		broadcast:     make(chan Message, 256),
		register:      make(chan *Client),
		unregister:    make(chan *Client),
		previousUsers: make(map[string]string),
		dbPool:        dbPool,
	}
}

func (h *Hub) getActiveUsers() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()

	unique := make(map[string]bool)

	for client := range h.clients {
		unique[client.username] = true
	}

	users := make([]string, 0, len(unique))

	for username := range unique {
		users = append(users, username)
	}

	sort.Strings(users)
	return users
}

func (h *Hub) getPreviousUsers() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()

	users := make([]string, 0, len(h.previousUsers))

	for _, username := range h.previousUsers {
		users = append(users, username)
	}

	sort.Strings(users)
	return users
}

func (h *Hub) sendToAll(message Message) {
	data, err := json.Marshal(message)
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for client := range h.clients {
		select {
		case client.send <- data:
		default:
			// Do not block the hub if a client's queue is full.
		}
	}
}

func (h *Hub) broadcastPresence() {
	h.sendToAll(Message{
		Type:  "presence",
		Users: h.getActiveUsers(),
	})
}

func (h *Hub) broadcastHistory() {
	h.sendToAll(Message{
		Type:  "history",
		Users: h.getPreviousUsers(),
	})
}

func (h *Hub) run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()

			duplicate := false

			for existing := range h.clients {
				if strings.EqualFold(existing.username, client.username) {
					duplicate = true
					break
				}
			}

			if !duplicate {
				h.clients[client] = true
				h.previousUsers[strings.ToLower(client.username)] = client.username
			}

			h.mu.Unlock()

			client.registered <- !duplicate

			if !duplicate {
				h.broadcastPresence()
				h.broadcastHistory()
			}

		case client := <-h.unregister:
			h.mu.Lock()

			if h.clients[client] {
				delete(h.clients, client)
				close(client.send)
			}

			h.mu.Unlock()

			h.broadcastPresence()

		case message := <-h.broadcast:
			h.sendToAll(message)
		}
	}
}
