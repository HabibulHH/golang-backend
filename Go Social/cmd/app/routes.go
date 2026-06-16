package main

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (app *application) registerRoutes() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)

	limiter := app.NewRateLimiter(100, time.Minute)
	r.Use(limiter.LimitRate)

	fs := http.FileServer(http.Dir("./public"))
	r.Handle("/public/*", http.StripPrefix("/public/", fs))

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", app.healthCheckHandler)

		r.Route("/users", func(r chi.Router) {
			r.Post("/email-signup", app.emailSignupHandler)
			r.Post("/email-login", app.emailLoginHandler)
			r.Post("/refresh-session", app.refreshHandler)
			r.Delete("/logout", app.Authenticate(app.config.JWTKey, app.logoutHandler))
			r.Get("/current-user", app.Authenticate(app.config.JWTKey, app.getCurrentUserHandler))
			r.Get("/{id}", app.Authenticate(app.config.JWTKey, app.getUserHandler))
		})

		r.Route("/follows", func(r chi.Router) {
			r.Post("/{id}", app.Authenticate(app.config.JWTKey, app.toggleFollowHandler))
			r.Get("/followers/{id}", app.Authenticate(app.config.JWTKey, app.getFollowersHandler))
			r.Get("/following/{id}", app.Authenticate(app.config.JWTKey, app.getFollowingHandler))
		})

		r.Route("/posts", func(r chi.Router) {
			r.Post("/create", app.Authenticate(app.config.JWTKey, app.createPostHandler))
			r.Get("/{id}", app.Authenticate(app.config.JWTKey, app.getPostByIDHandler))
			r.Get("/user/{id}", app.Authenticate(app.config.JWTKey, app.getUserPostsHandler))
			r.Put("/{id}", app.Authenticate(app.config.JWTKey, app.updatePostHandler))
			r.Delete("/{id}", app.Authenticate(app.config.JWTKey, app.deletePostHandler))
			// ----------------------
			r.Post("/{id}/images", app.Authenticate(app.config.JWTKey, app.addPostImageHandler))
			r.Delete("/images/{id}", app.Authenticate(app.config.JWTKey, app.deletePostImageHandler))
		})

		// ----------------------------------------------------
		// First feed request - GET /api/feed?limit=10
		// Later feed request - GET /api/feed?limit=10&cursor=2026-06-15T10:20:00Z
		r.Get("/feed", app.Authenticate(app.config.JWTKey, app.getFeedHandler))
	})

	return r
}
