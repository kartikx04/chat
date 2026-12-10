package controller

import (
	"log/slog"
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/kartikx04/chat/internal/domain"
	"github.com/kartikx04/chat/internal/usecase/ws"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type WSController struct {
	wsUsecase domain.WSUsecase
	hub       *ws.Hub
	logger    *slog.Logger
}

func NewWSController(wsUsecase domain.WSUsecase, hub *ws.Hub, logger *slog.Logger) *WSController {
	return &WSController{
		wsUsecase: wsUsecase,
		hub:       hub,
		logger:    logger,
	}
}

func (wsc *WSController) Serve(res http.ResponseWriter, req *http.Request) {
	// temp set username anonymous
	username := "anonymous"

	conn, err := upgrader.Upgrade(res, req, nil)
	if err != nil {
		wsc.logger.ErrorContext(req.Context(), "error upgrading connection")
		http.Error(res, "internal server error", http.StatusInternalServerError)
		return
	}

	wsc.wsUsecase.RegisterClient(wsc.hub, conn, username)
}
