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
	if err := authorizeSelf(c, id); err != nil {
		return nil, err
	}

	user, err := u.userRepo.GetByID(c, id)
	if err != nil {
		return nil, fmt.Errorf("get user by ID for user: %w", err)
	}

	return &models.User{Username: user.Username, Email: user.Email}, nil
}
func (u *usecase) List(c context.Context) ([]*models.User, error) {
	user, err := u.userRepo.List(c)
	if err != nil {
		return nil, fmt.Errorf("get user by ID for user: %w", err)
	}

	return user, nil
}
func (u *usecase) GetByEmail(c context.Context, email string) (*models.User, error) {
	return &models.User{}, nil
}
func (u *usecase) GetByOAuthID(c context.Context, id string) (*models.User, error) {
	return &models.User{}, nil
}

func (u *usecase) Update(c context.Context, id string) (*models.User, error) {
	return &models.User{}, nil
}

func (u *usecase) Delete(c context.Context, id string) (*models.User, error) {
	return &models.User{}, nil
}

func authorizeSelf(c context.Context, targetID string) error {
	callerID, ok := pkg.GetUserID(c)
	if !ok {
		return fmt.Errorf("error fetching userID from context")
	}

	if callerID != targetID {
		return fmt.Errorf("unauthorized access")
	}
	return nil
}
