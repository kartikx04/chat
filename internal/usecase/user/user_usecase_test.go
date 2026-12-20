package user

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/kartikx04/chat/internal/models"
	"github.com/kartikx04/chat/pkg"
)

type fakeUserRepo struct {
	user  models.User
	gotID string

	callCount int
	err       error
}

func (f *fakeUserRepo) GetByID(_ context.Context, id string) (*models.User, error) {
	f.gotID = id
	f.callCount++

	return &f.user, f.err
}
func (f *fakeUserRepo) List(c context.Context) ([]*models.User, error) {
	return []*models.User{}, nil
}
func (f *fakeUserRepo) GetByEmail(c context.Context, email string) (*models.User, error) {
	return &models.User{}, nil
}
func (f *fakeUserRepo) GetByOAuthID(c context.Context, id string) (*models.User, error) {
	return &models.User{}, nil
}
func (f *fakeUserRepo) Create(c context.Context, user *models.User) error {
	return nil
}

func TestUserUsecaseGetUserByID(t *testing.T) {
	userID := uuid.NewString()
	repositoryError := errors.New("user was not found")

	tests := []struct {
		name            string
		user            models.User
		wantUser        models.User
		repositoryError error
		wantError       error
	}{
		{
			name: "maps user to user",
			user: models.User{
				Username: "kartik",
				Email:    "kartik@example.com",
			},
			wantUser: models.User{
				Username: "kartik",
				Email:    "kartik@example.com",
			},
		},
		{
			name:            "repository returns error",
			repositoryError: repositoryError,
			wantError:       repositoryError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := &fakeUserRepo{
				user: tt.user,
				err:  tt.repositoryError,
			}
			userService := NewUsecase(userRepo)

			ctx := pkg.AttachUserID(context.Background(), userID)
			gotUser, gotError := userService.GetByID(ctx, userID)

			if got, want := userRepo.gotID, userID; got != want {
				t.Errorf("user ID passed to repository: got %v, want %v", got, want)
			}

			if got, want := userRepo.callCount, 1; got != want {
				t.Errorf("repository calls: got %v, want %v", got, want)
			}

			if tt.wantError != nil {
				if !errors.Is(gotError, tt.wantError) {
					t.Errorf("error: got %v, want %v", gotError, tt.wantError)
				}
				if gotUser != nil {
					t.Errorf("user: got %#v, want nil", gotUser)
				}
				return
			}

			if gotError != nil {
				t.Fatalf("GetUserByID returned unexpected error: %v", gotError)
			}

			if gotUser == nil {
				t.Fatalf("user: got nil, want a user")
			}

			if got, want := *gotUser, tt.wantUser; got != want {
				t.Errorf("profiel: got %v, want %v", got, want)
			}
		})
	}

}
