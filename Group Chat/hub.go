package main

import "sync"

type Hub struct {
	clients map[*Client]bool
	mu      sync.Mutex
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[*Client]bool),
	}
}

func (h *Hub) Register(c *Client) {
	h.mu.Lock()
	h.clients[c] = true
	h.mu.Unlock()
}

func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	h.clients[c] = false
	h.mu.Unlock()
}

func (h *Hub) Broadcast(message []byte, sender *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for c := range h.clients {
		if c != sender {
			select {
			case c.send <- message:
			default:
			}
		}
	}
}
