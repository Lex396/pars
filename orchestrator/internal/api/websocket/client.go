package websocket

import (
	"net/http"
	"parser/shared/logger"

	"github.com/gorilla/websocket"
)

type Client struct {
	hub   *Hub
	conn  *websocket.Conn
	send  chan []byte
	jobID string
}

func ServeWs(hub *Hub, w http.ResponseWriter, r *http.Request, jobID string) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		logger.DebugF("ws upgrade failed",
			logger.Field{Key: "err", Val: err.Error()},
			logger.Field{Key: "host", Val: r.Host},
			logger.Field{Key: "origin", Val: r.Header.Get("Origin")},
		)
		http.Error(w, "ws upgrade failed", http.StatusInternalServerError)
		return
	}

	client := &Client{
		hub:   hub,
		conn:  conn,
		send:  make(chan []byte, 256),
		jobID: jobID,
	}

	hub.register <- client

	go client.writePump()
	go client.readPump()
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		_ = c.conn.Close()
	}()

	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			break
		}
	}
}

func (c *Client) writePump() {
	defer func() { _ = c.conn.Close() }()

	for msg := range c.send {
		if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			break
		}
	}
}
