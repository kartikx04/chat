package route

import (
	"log/slog"

	"github.com/kartikx04/chat/internal/api/controller"
	"github.com/kartikx04/chat/internal/usecase"
	"github.com/kartikx04/chat/internal/ws"
)

func NewWSController(logger *slog.Logger, hub *ws.Hub) *controller.WSController {
	wsUsecase := usecase.NewWSUsecase(hub)
	return controller.NewWSController(wsUsecase, hub, logger)
}
