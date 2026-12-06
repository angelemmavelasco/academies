package router

import (
	"datall3/internal/utils"
	"net/http"
)

func handleRoot(w http.ResponseWriter, r *http.Request) {
	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"app":           "Datall",
		"major_version": "3",
	})
}

// Routes define the urls and access points from user to the app and how to handle them
// It returns an http hanlder
func NewRouter() http.Handler {
	mux := http.NewServeMux()

	//
	mux.HandleFunc("GET /", handleRoot)

	return loggingMiddleware(mux)

}
