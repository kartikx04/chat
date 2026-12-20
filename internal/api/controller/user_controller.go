package controller

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/kartikx04/chat/internal/domain"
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

func (uc *UserController) Get(res http.ResponseWriter, req *http.Request) {
	userID := req.PathValue("id")
	if userID == "" {
		uc.logger.WarnContext(req.Context(), "user ID is missing")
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

func (uc *UserController) Update(res http.ResponseWriter, req *http.Request) {

}

func (uc *UserController) Delete(res http.ResponseWriter, req *http.Request) {

}
