package controller

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/kartikx04/chat/internal/domain"
	"github.com/kartikx04/chat/pkg"
)

type UserController struct {
	userUsecase domain.UserUsecase
	logger      *slog.Logger
}

func NewUserController(userRepository domain.UserUsecase, logger *slog.Logger) *UserController {
	return &UserController{
		userUsecase: userRepository,
		logger:      logger,
	}
}

func (uc *UserController) User(res http.ResponseWriter, req *http.Request) {
	userID, ok := pkg.GetUserID(req.Context())
	if !ok {
		uc.logger.WarnContext(req.Context(), "user ID is missing from request context")
		http.Error(res, "unauthorized", http.StatusUnauthorized)
		return
	}

	user, err := uc.userUsecase.GetByID(req.Context(), userID)
	if err != nil {
		uc.logger.ErrorContext(req.Context(), "unable to load user", "error", err)
		http.Error(res, "unable to load user", http.StatusInternalServerError)
		return
	}

	res.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(res).Encode(user); err != nil {
		uc.logger.ErrorContext(req.Context(), "unable to encode user response", "error", err)
	}
}
