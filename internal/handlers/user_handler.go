// handlers pkg is in charge of drive user request into services which allows to apply business logic.
// It's main purpose is preprocess request in a valid format (json, text, etc), but it doesnt make any validation against database.
// All functions set a json body responses and send them through the server.
package handlers

import (
	"fmt"
	"net/http"

	"github.com/angelemmavelasco/academies/internal/dtos"
	"github.com/angelemmavelasco/academies/internal/render"
	"github.com/angelemmavelasco/academies/internal/services"
	"github.com/angelemmavelasco/academies/internal/utils"
)

type UserHandler interface {
	GetUsers(w http.ResponseWriter, r *http.Request)
	GetUserByUsername(w http.ResponseWriter, r *http.Request)
	GetUserByEmail(w http.ResponseWriter, r *http.Request)
	CreateUser(w http.ResponseWriter, r *http.Request)
	CreateUserForm(w http.ResponseWriter, r *http.Request)
}

type userHandler struct {
	service *services.UserService
	render  *render.Engine
}

var (
	ListUserstmpl  = "users/list_users.html"
	CreateUserTmpl = "users/create_user.html"
	DetailsUserTmpl = "users/details_user.html"
)

// NewUserHandler allows to init new handler by passing as param a service.
// Service most be UserService type.
// It returns a struct with the available methods for each corresponding route / url
func NewUserHandler(service *services.UserService, render *render.Engine) UserHandler {
	return &userHandler{
		service: service,
		render:  render,
	}
}

// GetUsers retrieves all users information with no any filter
func (uh *userHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := uh.service.GetUsers(r.Context())
	if err != nil {
		err_message := fmt.Sprintf("unable to retreive users: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, err_message)
		return
	}
	uh.render.Render(w, r, ListUserstmpl, render.Context{
		"Title": "Usuarios",
		"Users": users,
		"Actions": []dtos.NavActions{
			{Label: "Academies", URL: "/home"},
			{Label: "Cursos", URL: "/home"},
			{Label: "Mi avance", URL: "/home"},
			{Label: "Mis certificaciones", URL: "/home"},
			{Label: "Organizaciones", URL: "/home"},
			{Label: "Usuarios", URL: "/users"},
			{Label: "Configuración", URL: "/home"},
			{Label: "Cerrar sesión", URL: "/home"},
		},
	})
}

// GetUserByUsername retrieves a single user if exists in database given a username.
// It has not any permission control and any passed value is gonna be transformed into lower and trime spaced.
func (uh *userHandler) GetUserByUsername(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")
	if username == "" {
		utils.WriteError(w, http.StatusBadRequest, "username must be provided")
		return
	}
	user, err := uh.service.GetUserByUsername(r.Context(), username)
	if err != nil {
		err_message := fmt.Sprintf("error while retrieving user: %v", err)
		utils.WriteError(w, http.StatusBadRequest, err_message)
		return
	}
	uh.render.Render(w, r, DetailsUserTmpl, render.Context{
		"Title": "Detalles de usuario",
		"TargetUser": user,
		"Actions": []dtos.NavActions{
			{Label: "Academies", URL: "/home"},
			{Label: "Cursos", URL: "/home"},
			{Label: "Mi avance", URL: "/home"},
			{Label: "Mis certificaciones", URL: "/home"},
			{Label: "Organizaciones", URL: "/home"},
			{Label: "Usuarios", URL: "/users"},
			{Label: "Configuración", URL: "/home"},
			{Label: "Cerrar sesión", URL: "/home"},
		},
	})
}

// GetUserByUsername retrieves a single user if exists in database given a username.
// It has not any permission control and any passed value is gonna be transformed into lower and trime spaced.
// func (uh *userHandler) GetUserByUsernameAPI(w http.ResponseWriter, r *http.Request) {
// 	username := r.PathValue("username")
// 	if username == "" {
// 		utils.WriteError(w, http.StatusBadRequest, "username must be provided")
// 		return
// 	}
// 	user, err := uh.service.GetUserByUsername(r.Context(), username)
// 	if err != nil {
// 		err_message := fmt.Sprintf("error while retrieving user: %v", err)
// 		utils.WriteError(w, http.StatusBadRequest, err_message)
// 		return
// 	}
// 	utils.WriteJSON(w, http.StatusOK, dtos.User{
// 		ID:       user.ID.String(),
// 		Username: user.Username,
// 		Email:    user.Email,
// 	})
// }

// GetUserByEmail retrieves a single user if exists in database given a email.
// It has not any permission control and any passed value is gonna be transformed into lower and trime spaced.
func (uh *userHandler) GetUserByEmail(w http.ResponseWriter, r *http.Request) {
	email := r.PathValue("email")
	if email == "" {
		utils.WriteError(w, http.StatusBadRequest, "user email must be provided")
		return
	}

	user, err := uh.service.GetUserByEmail(r.Context(), email)
	if err != nil {
		err_message := fmt.Sprintf("error while retrieving user: %v", err)
		utils.WriteError(w, http.StatusBadRequest, err_message)
		return
	}

	utils.WriteJSON(w, http.StatusOK, dtos.User{
		ID:       user.ID.String(),
		Username: user.Username,
		Email:    user.Email,
	})
}

// CreateUser handles the user creation with no any filter control.
// any passed value except by the password, is gonna be trime spaced and case lowered.
func (uh *userHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		uh.render.Render(w, r, CreateUserTmpl, render.Context{
			"Title": "Crear usuario",
			"Error": "Formulario inválido",
		})
		return
	}

	req := dtos.User{
		Username: r.FormValue("username"),
		Email:    r.FormValue("email"),
		Password: r.FormValue("password"),
	}

	user, err := uh.service.CreateUser(r.Context(), req)
	if err != nil {
		uh.render.Render(w, r, CreateUserTmpl, render.Context{
			"Title": "Crear usuario",
			"Error": err.Error(),
			"Form":  req,
		})
		return
	}

	target := fmt.Sprintf("/users/get-by-username/%s", user.Username)
	http.Redirect(w, r, target, http.StatusSeeOther)
}

func (uh *userHandler) CreateUserForm(w http.ResponseWriter, r *http.Request) {
	uh.render.Render(w, r, CreateUserTmpl, render.Context{
		"Title": "Crear usuario",
		"Actions": []dtos.NavActions{
			{Label: "Academies", URL: "/home"},
			{Label: "Cursos", URL: "/home"},
			{Label: "Mi avance", URL: "/home"},
			{Label: "Mis certificaciones", URL: "/home"},
			{Label: "Organizaciones", URL: "/home"},
			{Label: "Usuarios", URL: "/users"},
			{Label: "Configuración", URL: "/home"},
			{Label: "Cerrar sesión", URL: "/home"},
		},
	})
}

// CreateUser handles the user creation with no any filter control.
// any passed value except by the password, is gonna be trime spaced and case lowered.
// func (uh *userHandler) CreateUserAPI(w http.ResponseWriter, r *http.Request) {
// 	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

// 	var req dtos.User
// 	decoder := json.NewDecoder(r.Body)
// 	decoder.DisallowUnknownFields()

// 	if err := decoder.Decode(&req); err != nil {
// 		utils.WriteError(w, http.StatusBadRequest, "invalid json or wrong format")
// 		return
// 	}

// 	user, err := uh.service.CreateUser(r.Context(), dtos.User{
// 		Username: req.Username,
// 		Email:    req.Email,
// 		Password: req.Password,
// 	})

// 	if err != nil {
// 		err_message := fmt.Sprintf("error while creating user: %v", err)
// 		utils.WriteError(w, http.StatusBadRequest, err_message)
// 		return
// 	}

// 	utils.WriteJSON(w, http.StatusOK, user)
// }
