package domain

import "github.com/gorilla/websocket"

type WSUsecase interface {
	RegisterClient(conn *websocket.Conn, username string)
}
