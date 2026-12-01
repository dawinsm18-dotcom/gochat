package main

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = 54 * time.Second
	maxMessageSize = 2000
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// Demo configuration only. Restrict origins in production.
		return true
	},
}

type Client struct {
	hub        *Hub
	conn       *websocket.Conn
	send       chan []byte
	username   string
	registered chan bool
}

func serveWs(hub *Hub, w http.ResponseWriter, r *http.Request) {
	username := strings.TrimSpace(r.URL.Query().Get("username"))

	if username == "" || len(username) > 30 {
		http.Error(w, "Invalid username", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade:", err)
		return
	}

	client := &Client{
		hub:        hub,
		conn:       conn,
		send:       make(chan []byte, 256),
		username:   username,
		registered: make(chan bool),
	}

	hub.register <- client

	// Wait for the Hub to check username uniqueness.
	accepted := <-client.registered

	if !accepted {
		conn.WriteJSON(Message{
			Type: "error",
			Text: "Username already taken. Please choose another name.",
		})
		conn.Close()
		return
	}

	// Save the username in PostgreSQL.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	err = saveUser(ctx, hub.dbPool, username)

	cancel()

	if err != nil {
		log.Println("Failed to save user:", err)

		// Remove the client from the Hub.
		hub.unregister <- client

		conn.WriteJSON(Message{
			Type: "error",
			Text: "Unable to register user. Please try again.",
		})

		conn.Close()
		return
	}

	log.Println("User successfully registered in PostgreSQL:", username)

	// Start WebSocket read and write operations.
	go client.writePump()
	go client.readPump()
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))

	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		var incoming struct {
			Text string `json:"text"`
		}

		err := c.conn.ReadJSON(&incoming)
		if err != nil {
			break
		}

		text := strings.TrimSpace(incoming.Text)

		if text == "" || len(text) > maxMessageSize {
			continue
		}

		message := Message{
			Type:     "chat",
			Username: c.username,
			Text:     text,
			Time:     time.Now().Format("15:04"),
		}

		select {
		case c.hub.broadcast <- message:
		default:
			return
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)

	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))

			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))

			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
