package usecase

import (
	"github.com/gorilla/websocket"
	"github.com/kartikx04/chat/internal/ws"
)

type wsUsecase struct {
}

func NewWSUsecase(hub *ws.Hub) *wsUsecase {
	return &wsUsecase{}
}

func (wsu *wsUsecase) RegisterClient(hub *ws.Hub, conn *websocket.Conn, username string) {
	// client := &ws.Client{}
}
