package ws

import (
	"sync"
)

type Client struct {
	Send chan []byte
}

type Hub struct {
	mu     sync.RWMutex
	rooms  map[int64]map[*Client]bool
}

func NewHub() *Hub {
	return &Hub{
		rooms: make(map[int64]map[*Client]bool),
	}
}

func (h *Hub) Join(convID int64, c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rooms[convID] == nil {
		h.rooms[convID] = make(map[*Client]bool)
	}
	h.rooms[convID][c] = true
}

func (h *Hub) Broadcast(convID int64, message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for client := range h.rooms[convID] {
		client.Send <- message
	}
}
