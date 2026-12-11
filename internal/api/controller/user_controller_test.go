package controller

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kartikx04/chat/internal/models"
	"github.com/kartikx04/chat/pkg"
)

type fakeUserUsecase struct {
	user  *models.User
	gotID string

	callCount int
	err       error
}

func (f *fakeUserUsecase) GetByID(_ context.Context, id string) (*models.User, error) {
	f.gotID = id
	f.callCount++

	return f.user, f.err
}
func (f *fakeUserUsecase) GetByEmail(c context.Context, email string) (*models.User, error) {
	return &models.User{}, nil
}
func (f *fakeUserUsecase) GetByOAuthID(c context.Context, id string) (*models.User, error) {
	return &models.User{}, nil
}
func TestUserControllerReturnsUser(t *testing.T) {
	wantUserID := "user-id-123"
	wantUser := models.User{
		Username: "kartik",
		Email:    "kartik@example.com",
	}
	finder := &fakeUserUsecase{
		user:  &wantUser,
		gotID: wantUserID,
	}
	logger := slog.New(slog.Handler(slog.DiscardHandler))

	userService := NewUserController(finder, logger)

	req := httptest.NewRequest(http.MethodGet, "/v1/users/"+wantUserID, nil)
	req.SetPathValue("id", wantUserID)
	ctx := pkg.AttachUserID(req.Context(), wantUserID)

	req = req.WithContext(pkg.AttachUserID(ctx, wantUserID))
	recorder := httptest.NewRecorder()

	userService.Get(recorder, req)

	if got, want := recorder.Code, http.StatusOK; got != want {
		t.Errorf("code: got %v, want %v", got, want)
	}

	if got, want := recorder.Header().Get("Content-Type"), "application/json"; got != want {
		t.Errorf("content type: got %v, want %v", got, want)
	}

	if got, want := finder.callCount, 1; got != want {
		t.Errorf("usecase calls: got %v, want %v", got, want)
	}

	if got, want := finder.gotID, wantUserID; got != want {
		t.Errorf("user ID: got %v, want %v", got, want)
	}

	var gotUser models.User
	if err := json.NewDecoder(recorder.Body).Decode(&gotUser); err != nil {
		t.Fatalf("decode response json: %v", err)
	}

	if got, want := gotUser, wantUser; got != want {
		t.Errorf("user: got %v, want %v", got, want)
	}
}

func TestUserControllerRejectsRequestWithoutUserID(t *testing.T) {
	finder := &fakeUserUsecase{}
	logger := slog.New(slog.Handler(slog.DiscardHandler))

	userService := NewUserController(finder, logger)

	req := httptest.NewRequest(http.MethodGet, "/v1/users/", nil)
	recorder := httptest.NewRecorder()

	userService.Get(recorder, req)

	if got, want := recorder.Code, http.StatusUnauthorized; got != want {
		t.Errorf("status: got %v, want %v", got, want)
	}

	if got, want := finder.callCount, 0; got != want {
		t.Errorf("usecase calls: got %v, want %v", got, want)
	}
}

func TestUserControllerFailurePaths(t *testing.T) {
	repositoryErr := errors.New("repository unavailable")
	tests := []struct {
		name       string
		userID     string
		wantStatus int
		wantCalls  int
		finderErr  error
	}{
		{
			name:       "reject request without user ID",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "return server error when user lookup fails",
			userID:     "user-id-123",
			wantStatus: http.StatusInternalServerError,
			wantCalls:  1,
			finderErr:  repositoryErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			finder := &fakeUserUsecase{err: tt.finderErr}
			logger := slog.New(slog.Handler(slog.DiscardHandler))

			userService := NewUserController(finder, logger)

			req := httptest.NewRequest(http.MethodGet, "/v1/users/"+tt.userID, nil)
			req.SetPathValue("id", tt.userID)
			if tt.userID != "" {
				req = req.WithContext(pkg.AttachUserID(req.Context(), tt.userID))
			}
			recorder := httptest.NewRecorder()

			userService.Get(recorder, req)

			if got, want := recorder.Code, tt.wantStatus; got != want {
				t.Errorf("code: got %v, want %v", got, want)
			}

			if got, want := finder.callCount, tt.wantCalls; got != want {
				t.Errorf("usecase calls: got %v, want %v", got, want)
			}

			if tt.userID != "" && finder.gotID != tt.userID {
				t.Errorf("user ID: got %v, want %v", finder.gotID, tt.userID)
			}
		})
	}
}
