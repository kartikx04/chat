package middleware

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/kartikx04/chat/internal/models"
	"github.com/kartikx04/chat/pkg"
)

type fakeSessionFinder struct {
	session  models.Session
	gotToken string
	calls    int
	err      error
}

func (f *fakeSessionFinder) FindByToken(_ context.Context, token string) (models.Session, error) {
	f.gotToken = token
	f.calls += 1

	return f.session, f.err
}

var testLogger = slog.New(slog.NewJSONHandler(io.Discard, nil))

func TestAuth(t *testing.T) {
	t.Run("adds user ID to context for valid session", func(t *testing.T) {
		userID := uuid.New()
		wantToken := "valid-session-token"
		wantUserID := userID.String()

		sessionFinder := &fakeSessionFinder{
			session: models.Session{
				UserID:    userID,
				ExpiresAt: time.Now().Add(time.Hour),
			},
		}

		var nextHandlerCalled bool
		var gotUserID string
		var contextGotUserID bool

		next := http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
			nextHandlerCalled = true
			gotUserID, contextGotUserID = pkg.GetUserID(req.Context())

			res.WriteHeader(http.StatusNoContent)
		})

		req := httptest.NewRequest(http.MethodGet, "/v1/users/"+userID.String(), nil)
		req.AddCookie(&http.Cookie{
			Name:  "session_id",
			Value: wantToken,
		})

		recorder := httptest.NewRecorder()

		Auth(sessionFinder, testLogger)(next).ServeHTTP(recorder, req)

		if got, want := recorder.Code, http.StatusNoContent; got != want {
			t.Errorf("status: got %v, want %v", got, want)
		}

		if !nextHandlerCalled {
			t.Error("next handler was not called")
		}

		if !contextGotUserID {
			t.Error("user ID was not added to context")
		}

		if got, want := gotUserID, wantUserID; got != want {
			t.Errorf("userID: got %v, want %v", got, want)
		}

		if got, want := sessionFinder.gotToken, wantToken; got != want {
			t.Errorf("token: got %v, want %v", got, want)
		}

		if got, want := sessionFinder.calls, 1; got != want {
			t.Errorf("repository calls: got %v, want %v", got, want)
		}
	})
}

func TestAuthRejectsUnauthenticatedRequests(t *testing.T) {
	expiredUserID := uuid.New()

	tests := []struct {
		name      string
		session   models.Session
		cookie    *http.Cookie
		finderErr error
		wantCalls int
	}{
		{
			name:      "rejects request without session cookie",
			wantCalls: 0,
		},
		{
			name: "rejects request when session cannot be found",
			cookie: &http.Cookie{
				Name:  "session_id",
				Value: "unknown-session-id",
			},
			finderErr: errors.New("session not found"),
			wantCalls: 1,
		},
		{
			name: "rejects request with expired session",
			session: models.Session{
				UserID:    expiredUserID,
				ExpiresAt: time.Now().Add(-time.Hour),
			},
			cookie: &http.Cookie{
				Name:  "session_id",
				Value: "expired-session-id",
			},
			wantCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sessionFinder := &fakeSessionFinder{
				session: tt.session,
				err:     tt.finderErr,
			}

			nextHandlerCalled := false
			next := http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
				nextHandlerCalled = true
				res.WriteHeader(http.StatusNoContent)
			})

			req := httptest.NewRequest(http.MethodGet, "/v1/users/"+tt.session.UserID.String(), nil)
			if tt.cookie != nil {
				req.AddCookie(tt.cookie)
			}

			recorder := httptest.NewRecorder()

			Auth(sessionFinder, testLogger)(next).ServeHTTP(recorder, req)

			if got, want := recorder.Code, http.StatusUnauthorized; got != want {
				t.Errorf("status: got %v, want %v", got, want)
			}

			if nextHandlerCalled {
				t.Error("next handler was called for an unauthenticated request")
			}

			if got, want := sessionFinder.calls, tt.wantCalls; got != want {
				t.Errorf("repository calls: got %v, want %v", got, want)
			}
		})
	}
}
