package ws

import (
	"context"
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
	return &Hub{}
}

func (h *Hub) Run(ctx context.Context) {

}
