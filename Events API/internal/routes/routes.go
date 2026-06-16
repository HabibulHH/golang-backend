package routes

import (
	"events/internal/middlewares"
	"net/http"
)

func RegisterRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", checkHealth)

	mux.HandleFunc("GET /events", getEvents)
	mux.HandleFunc("POST /events", middlewares.Authenticate(createEvent))
	mux.HandleFunc("GET /events/{id}", getEvent)
	mux.HandleFunc("PUT /events/{id}", middlewares.Authenticate(updateEvent))
	mux.HandleFunc("DELETE /events/{id}", middlewares.Authenticate(deleteEvent))

	mux.HandleFunc("POST /signup", signup)
	mux.HandleFunc("POST /login", login)

	return mux
}
