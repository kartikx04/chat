package domain

import (
	"context"

	"github.com/kartikx04/chat/internal/models"
)

type UserUsecase interface {
	GetByEmail(c context.Context, email string) (*models.User, error)
	GetByID(c context.Context, id string) (*models.User, error)
	GetByOAuthID(c context.Context, id string) (*models.User, error)
}

type UserRepository interface {
	Create(c context.Context, user *models.User) error
	List(c context.Context) ([]*models.User, error)
	GetByEmail(c context.Context, email string) (*models.User, error)
	GetByID(c context.Context, id string) (*models.User, error)
	GetByOAuthID(c context.Context, id string) (*models.User, error)
}
