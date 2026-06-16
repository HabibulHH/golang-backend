package routes

import "net/http"

func checkHealth(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Events API is active"))
}
