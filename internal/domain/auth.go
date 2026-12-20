package domain

import (
	"context"
	"errors"
)

var ErrAccountLinkRequired = errors.New("account linking required")

type AuthUsecase interface {
	GoogleLogin(ctx context.Context) (string, string, error)
	GoogleCallback(ctx context.Context, code string) (string, error)

	Logout(ctx context.Context, cookie string) error
}
