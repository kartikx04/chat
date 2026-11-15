package route

import (
	"log/slog"

	"github.com/kartikx04/chat/internal/api/controller"
)

func NewWSController(logger *slog.Logger) *controller.WSController {
	return controller.NewWSController(logger)
}
