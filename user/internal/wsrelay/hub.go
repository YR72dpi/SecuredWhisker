// Package wsrelay implements the real-time message relay previously provided
// by the standalone "message" Go micro-service: clients connect over
// WebSocket to a "room" and every message sent by one client in a room is
// broadcast to every other client connected to that same room.
package wsrelay

import "github.com/gorilla/websocket"

// Client represents a single WebSocket connection joined to a room.
type Client struct {
	conn *websocket.Conn
	send chan []byte
	room string
}

// Message is a payload broadcast to every client connected to room.
type Message struct {
	room string
	data []byte
}

// Hub keeps track of every connected client, grouped by room, and relays
// messages broadcast by one client to every other client in the same room.
type Hub struct {
	clients    map[*Client]bool
	rooms      map[string]map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan Message
}

// NewHub builds an empty Hub. Call Run (typically in its own goroutine)
// to start processing registrations and broadcasts.
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		rooms:      make(map[string]map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan Message),
	}
}

// Run processes client (un)registrations and broadcasts until the process
// exits. It is meant to be started once, in its own goroutine.
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			if _, ok := h.rooms[client.room]; !ok {
				h.rooms[client.room] = make(map[*Client]bool)
			}
			h.rooms[client.room][client] = true

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				if roomClients, ok := h.rooms[client.room]; ok {
					delete(roomClients, client)
					if len(roomClients) == 0 {
						delete(h.rooms, client.room)
					}
				}
			}

		case msg := <-h.broadcast:
			if clients, ok := h.rooms[msg.room]; ok {
				for client := range clients {
					select {
					case client.send <- msg.data:
					default:
						close(client.send)
						delete(h.clients, client)
						delete(h.rooms[msg.room], client)
					}
				}
			}
		}
	}
}
