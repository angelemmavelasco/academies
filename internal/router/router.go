package router

import (
	"datall3/internal/database"
	"datall3/internal/handlers"
	"datall3/internal/services"
	"datall3/internal/utils"
	"net/http"
)

func handleRoot(w http.ResponseWriter, r *http.Request) {
	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"app":           "Datall",
		"major_version": "3",
		"available_endpoints": []map[string]string{
			{"url": "/users", "method": "GET"},
			{"url": "/users/get-by-email/{email}", "method": "GET"},
			{"url": "/users/get-by-email/{username}", "method": "GET"},
			{"url": "/users/create", "method": "POST"},
		},
	})
}

// Routes define the urls and access points from user to the app and how to handle them
// It returns an http hanlder
func NewRouter(queries *database.Queries) http.Handler {
	mux := http.NewServeMux()

	//handlers & services
	userSvc := services.NewUserService(queries)
	userHandler := handlers.NewUserHandler(userSvc)

	//base app
	mux.HandleFunc("GET /", handleRoot)

	//users
	mux.HandleFunc("GET /users", userHandler.GetUsers)
	mux.HandleFunc("GET /users/get-by-email/{email}", userHandler.GetUserByEmail)
	mux.HandleFunc("GET /users/get-by-username/{username}", userHandler.GetUserByUsername)
	mux.HandleFunc("POST /users/create", userHandler.CreateUser)

	return loggingMiddleware(stripTrailingSlash(mux))

}
