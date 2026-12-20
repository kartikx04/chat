package controller

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/kartikx04/chat/internal/domain"
)

type OAuthController struct {
	authUsecase domain.AuthUsecase
	env         string
	logger      *slog.Logger
}

func NewOAuthController(authUsecase domain.AuthUsecase, env string, logger *slog.Logger) *OAuthController {
	return &OAuthController{
		authUsecase: authUsecase,
		env:         env,
		logger:      logger,
	}
}

func (ac *OAuthController) GoogleLogin(res http.ResponseWriter, req *http.Request) {
	state, authURL, err := ac.authUsecase.GoogleLogin(req.Context())
	if err != nil {
		ac.logger.WarnContext(req.Context(), "error signing in", "error", err)
		http.Error(res, "internal server error", http.StatusBadRequest)
		return
	}
	http.SetCookie(res, &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		Path:     "/",
		MaxAge:   300,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   ac.env == "production",
	})

	ac.logger.InfoContext(req.Context(), "oauth redirect initiated")
	http.Redirect(res, req, authURL, http.StatusTemporaryRedirect)
}

func (ac *OAuthController) GoogleCallback(res http.ResponseWriter, req *http.Request) {
	state := req.URL.Query().Get("state")
	promptParam := req.URL.Query().Get("prompt")

	stateCookie, err := req.Cookie("oauth_state")

	if err != nil {
		ac.logger.WarnContext(req.Context(), "oauth_state cookie missing on callback",
			"likely_silent_auth", promptParam == "none",
		)
		http.Redirect(res, req, "/auth/google-sso", http.StatusFound)
		return
	}

	if state != stateCookie.Value {
		ac.logger.ErrorContext(req.Context(), "oauth_state MISMATCH")
		http.Error(res, "internal server error", http.StatusBadRequest)
		return
	}

	http.SetCookie(res, &http.Cookie{
		Name:     "oauth_state",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})

	code := req.URL.Query().Get("code")
	if code == "" {
		ac.logger.ErrorContext(req.Context(), "code not found in callback")
		http.Error(res, "internal server error", http.StatusBadRequest)
		return
	}

	token, err := ac.authUsecase.GoogleCallback(req.Context(), code)
	if err != nil {
		ac.logger.ErrorContext(req.Context(), "failed to finalize google auth", "error", err)
		if errors.Is(err, domain.ErrAccountLinkRequired) {
			http.Error(res, "account linking required", http.StatusConflict)
			return
		}
		http.Error(res, "internal server error", http.StatusInternalServerError)
		return
	}

	http.SetCookie(res, &http.Cookie{
		Name:     "session_id",
		Value:    token,
		Path:     "/",
		MaxAge:   72 * 60 * 60,
		HttpOnly: true,
		Secure:   ac.env == "production",
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(res, req, "/auth/success", http.StatusSeeOther)
}

func (ac *OAuthController) Logout(res http.ResponseWriter, req *http.Request) {
	cookie, err := req.Cookie("session_id")
	if err != nil {
		ac.logger.InfoContext(req.Context(), "logout requested without session")
		http.Redirect(res, req, "/", http.StatusSeeOther)
		return
	}

	err = ac.authUsecase.Logout(req.Context(), cookie.Value)
	if err != nil {
		ac.logger.ErrorContext(req.Context(), "failed to logout", "error", err)
		http.Error(res, "internal server error", http.StatusInternalServerError)
		return
	}

	http.SetCookie(res, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   ac.env == "production",
		SameSite: http.SameSiteLaxMode,
	})
	ac.logger.InfoContext(req.Context(), "user logged out")
	http.Redirect(res, req, "/", http.StatusSeeOther)
}
