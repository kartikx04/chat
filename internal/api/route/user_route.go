package route

import (
	"log/slog"

	"github.com/kartikx04/chat/internal/api/controller"
	"github.com/kartikx04/chat/internal/repository"
	"github.com/kartikx04/chat/internal/usecase/user"
	"gorm.io/gorm"
)

func NewUserController(db *gorm.DB, logger *slog.Logger) *controller.UserController {
	ur := repository.NewUserRepository(db, logger)
	return controller.NewUserController(user.NewUsecase(ur), logger)
}
