package user

import (
	"context"
	"fmt"

	"github.com/kartikx04/chat/internal/domain"
	"github.com/kartikx04/chat/internal/models"
	"github.com/kartikx04/chat/pkg"
)

type usecase struct {
	userRepo domain.UserRepository
}

func NewUsecase(userRepo domain.UserRepository) *usecase {
	return &usecase{
		userRepo: userRepo,
	}
}

func (u *usecase) GetByID(c context.Context, id string) (*models.User, error) {
	userID, ok := pkg.GetUserID(c)
	if !ok {
		return nil, fmt.Errorf("error fetching userID from context")
	}

	if userID != id {
		return nil, fmt.Errorf("unauthorized access")
	}

	user, err := u.userRepo.GetByID(c, id)
	if err != nil {
		return nil, fmt.Errorf("get user by ID for user: %w", err)
	}

	return &models.User{Username: user.Username, Email: user.Email}, nil
}
func (u *usecase) List(c context.Context) ([]models.User, error) {
	return []models.User{}, nil
}
func (u *usecase) GetByEmail(c context.Context, email string) (*models.User, error) {
	return &models.User{}, nil
}
func (u *usecase) GetByOAuthID(c context.Context, id string) (*models.User, error) {
	return &models.User{}, nil
}
