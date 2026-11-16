package ws

import (
	"encoding/json"
	"log"
	"log/slog"

	"github.com/kartikx04/chat/internal/models"
)

type RoomRequest struct {
	client *Client
	room   string
}

type ClientMessage struct {
	client  *Client
	message *models.Message
}

type Hub struct {
	clients    map[*Client]bool
	rooms      map[string]map[*Client]bool
	broadcast  chan *ClientMessage
	register   chan *Client
	unregister chan *Client
	joinRoom   chan *RoomRequest
	leaveRoom  chan *RoomRequest
}

func NewHub(logger *slog.Logger) *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		rooms:      make(map[string]map[*Client]bool),
		broadcast:  make(chan *ClientMessage),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		joinRoom:   make(chan *RoomRequest),
		leaveRoom:  make(chan *RoomRequest),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			log.Printf("Client connected: %s", client.username)

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				// Remove from current room if in one
				if room := h.clientRoom(client); room != "" {
					h.removeFromRoom(client, room)
				}
				delete(h.clients, client)
				close(client.send)
				log.Printf("Client disconnected: %s", client.username)
			}

		case req := <-h.joinRoom:
			h.handleJoinRoom(req.client, req.room)

		case req := <-h.leaveRoom:
			h.removeFromRoom(req.client, req.room)

		case req := <-h.broadcast:
			h.handleMessage(req.client, req.message)
		}
	}
}

func (h *Hub) handleMessage(client *Client, msg *models.Message) {
	room := h.clientRoom(client)
	if room == "" {
		return
	}

	msg.Room = room
	msg.Username = client.username
	h.broadcastToRoom(msg)
}

func (h *Hub) clientRoom(client *Client) string {
	for room, clients := range h.rooms {
		if clients[client] {
			return room
		}
	}
	return ""
}

func (h *Hub) broadcastToRoom(msg *models.Message) {
	clients, ok := h.rooms[msg.Room]
	if !ok {
		return
	}

	data, err := json.Marshal(msg)
	if err != nil {
		// error handling
		log.Printf("error marshaling message: %v", err)
		return
	}

	for client := range clients {
		select {
		case client.send <- data:
			// message sent successfully
		default:
			close(client.send)
			delete(clients, client)
			delete(h.clients, client)
		}
	}

}

func (h *Hub) handleJoinRoom(client *Client, room string) {
	// leave current room if in one
	if clientRoom := h.clientRoom(client); clientRoom != "" {
		h.removeFromRoom(client, clientRoom)
	}

	// create room if not created
	if h.rooms[room] == nil {
		h.rooms[room] = make(map[*Client]bool)
		log.Printf("room created: %v", room)
	}

	// add client to the room
	h.rooms[room][client] = true
	log.Printf("%s joined the room %s", client.username, room)

	// notify already members of room
	joinMsg := &models.Message{
		Type:     "join",
		Room:     room,
		Username: client.username,
		Content:  client.username + " joined the room",
	}
	h.broadcastToRoom(joinMsg)
}

func (h *Hub) removeFromRoom(client *Client, room string) {
	if clients, ok := h.rooms[room]; ok {
		if _, ok := clients[client]; ok {
			delete(clients, client)

			// notify about departure
			leaveMsg := &models.Message{
				Type:     "leave",
				Room:     room,
				Username: client.username,
				Content:  client.username + "left the room",
			}
			h.broadcastToRoom(leaveMsg)

			// clean up empty room
			if len(clients) == 0 {
				delete(h.rooms, room)
				log.Printf("Room deleted: %s", room)
			}

			log.Printf("%s left the room: %s", client.username, room)
		}
	}
}
