package domain

import (
	"github.com/gorilla/websocket"
	"github.com/kartikx04/chat/internal/usecase/ws"
)

type WSUsecase interface {
	RegisterClient(hub *ws.Hub, conn *websocket.Conn, username string)
}
