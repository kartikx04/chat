package integrationtest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/kartikx04/chat/internal/models"
	"github.com/kartikx04/chat/internal/repository"
	"github.com/kartikx04/chat/pkg"
)

func TestUser(t *testing.T) {
	var err error

	app := Setup(t)

	userID := uuid.New()
	OAuthID := "mock-oauth-id"

	mockUser := models.User{
		ID:        userID,
		OAuthID:   OAuthID,
		Email:     "kartik@example.com",
		Username:  "Kartik",
		Picture:   "asdf",
		Role:      "user",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	userRepo := repository.NewUserRepository(app.TestDB, app.Logger)

	ctx := pkg.AttachUserID(app.Context, userID.String())
	err = userRepo.Create(ctx, &mockUser)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	token := "test-session-token-123"

	session := models.Session{
		ID:         uuid.New(),
		Token:      token,
		UserID:     userID,
		ExpiresAt:  time.Now().Add(72 * time.Hour),
		CreatedAt:  time.Now(),
		LastUsedAt: time.Now(),
	}

	sessionRepo := repository.NewSessionRepository(app.TestDB, app.Logger)
	err = sessionRepo.Create(app.Context, &session)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/users/"+mockUser.ID.String(), nil)

	req.AddCookie(&http.Cookie{
		Name:  "session_id",
		Value: token,
	})

	rec := httptest.NewRecorder()

	app.Router.ServeHTTP(rec, req)

	if got, want := rec.Code, http.StatusOK; got != want {
		t.Errorf("want %v, got: %v", want, got)
	}

	if got, want := rec.Header().Get("Content-Type"), "application/json"; got != want {
		t.Errorf("wanted content type: %v, got: %v", want, got)
	}

	var user models.User

	err = json.NewDecoder(rec.Body).Decode(&user)
	if err != nil {
		t.Errorf("decode body: %v", err)
	}

	if got, want := user.Username, "Kartik"; got != want {
		t.Errorf("user name = %v, want %v", got, want)
	}
	if got, want := user.Email, "kartik@example.com"; got != want {
		t.Errorf("user email = %v want %v", got, want)
	}
}
