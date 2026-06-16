package main

import (
	"events/internal/db"
	"events/internal/routes"
	"net/http"
)

func main() {
	db.InitDB()
	defer db.CloseDB()

	mux := routes.RegisterRoutes()

	http.ListenAndServe(":8080", mux)
}
