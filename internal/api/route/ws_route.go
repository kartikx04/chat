package route

import (
	"log/slog"

	"github.com/kartikx04/chat/internal/api/controller"
	"github.com/kartikx04/chat/internal/usecase/ws"
)

func NewWSController(logger *slog.Logger, hub *ws.Hub) *controller.WSController {
	wsUsecase := ws.NewWSHandler(hub)
	return controller.NewWSController(wsUsecase, hub, logger)
}
