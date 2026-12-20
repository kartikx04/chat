package route

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/kartikx04/chat/cmd/app/config"
	"github.com/kartikx04/chat/internal/api/middleware"
	"github.com/kartikx04/chat/internal/database"
	"github.com/kartikx04/chat/internal/repository"
	"github.com/kartikx04/chat/internal/usecase/ws"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
)

// http method grouping and permissions

func Register(cfg *config.App, db *gorm.DB, r *chi.Mux, logger *slog.Logger, oauthConfig *oauth2.Config, hub *ws.Hub) {
	oauthHandler := NewOAuthController(cfg, db, logger, oauthConfig)
	userHandler := NewUserController(db, logger)
	wsHandler := NewWSController(logger, hub)

	sessionRepo := repository.NewSessionRepository(db, logger)

	// temporary frontend
	http.Handle("/", http.FileServer(http.Dir("./static")))

	// observability
	r.Get("/success", returnSuccess)
	r.Get("/health", health)

	r.Route("/v1", func(r chi.Router) {
		// auth
		r.Route("/auth", func(r chi.Router) {
			// public
			r.Get("/google/login", oauthHandler.GoogleLogin)
			r.Get("/google/callback", oauthHandler.GoogleCallback)

			// protected
			r.Group(func(r chi.Router) {
				r.Use(middleware.Auth(sessionRepo, logger))
				r.Post("/logout", oauthHandler.Logout)
			})
		})

		// users
		r.Route("/users", func(r chi.Router) {
			r.Group(func(r chi.Router) {
				r.Use(middleware.Auth(sessionRepo, logger))
				r.Get("/{id}", userHandler.Get)
			})

		})
		r.Get("/ws", wsHandler.Serve)
	})
}

func health(w http.ResponseWriter, req *http.Request) {
	sqlDB, err := database.DB.DB()
	if err != nil || sqlDB.Ping() != nil {
		slog.ErrorContext(req.Context(), "health: db unreachable")
		http.Error(w, `{"status":"error","db":false}`, http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
}

func returnSuccess(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Login successful"))
}
