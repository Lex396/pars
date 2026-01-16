package websocket

import "log"

type Hub struct {
	register   chan *Client
	unregister chan *Client
	broadcast  chan *Message
	clients    map[string]map[*Client]bool
}

type Message struct {
	JobID string
	Data  []byte
}

func NewHub() *Hub {
	return &Hub{
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan *Message, 1024),
		clients:    make(map[string]map[*Client]bool),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			if h.clients[c.jobID] == nil {
				h.clients[c.jobID] = make(map[*Client]bool)
			}
			h.clients[c.jobID][c] = true

		case c := <-h.unregister:
			if clients, ok := h.clients[c.jobID]; ok {
				if _, ok := clients[c]; ok {
					delete(clients, c)
					close(c.send)
					if len(clients) == 0 {
						delete(h.clients, c.jobID)
					}
				}
			}

		case m := <-h.broadcast:
			if clients, ok := h.clients[m.JobID]; ok {
				for c := range clients {
					select {
					case c.send <- m.Data:
					default:
						close(c.send)
						delete(clients, c)
					}
				}
			}
		}
	}
}

// Push — отправка сообщения всем клиентам конкретной job.
func (h *Hub) Push(jobID string, data []byte) {
	msg := &Message{
		JobID: jobID,
		Data:  data,
	}
	select {
	case h.broadcast <- msg:
	default:
		log.Printf("websocket hub broadcast channel is full (job=%s, bytes=%d)", jobID, len(data))
	}
}
