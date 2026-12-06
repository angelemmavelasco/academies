package handlers

import (
	"datall3/internal/dtos"
	"datall3/internal/services"
	"datall3/internal/utils"
	"encoding/json"
	"fmt"
	"net/http"
)

type UserHandler interface {
	GetUsers(w http.ResponseWriter, r *http.Request)
	GetUserByUsername(w http.ResponseWriter, r *http.Request)
	GetUserByEmail(w http.ResponseWriter, r *http.Request)
	CreateUser(w http.ResponseWriter, r *http.Request)
}

type userHandler struct {
	service *services.UserService
}

func NewUserHandler(service *services.UserService) UserHandler {
	return &userHandler{
		service: service,
	}
}

// todo
func (uh *userHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := uh.service.GetUsers(r.Context())
	if err != nil {
		err_message := fmt.Sprintf("unable to retreive users\n%v", err)
		utils.WriteError(w, http.StatusInternalServerError, err_message)
		return
	}
	utils.WriteJSON(w, http.StatusOK, users)
}

// todo
func (uh *userHandler) GetUserByUsername(w http.ResponseWriter, r *http.Request) {
	utils.WriteJSON(w, http.StatusOK, dtos.User{
		ID:       "9C5D2B49-827D-4A6C-97B3-8C4762853BFE",
		Username: "a.velasco",
		Email:    "angel.emma.velasco@gmail.com",
	})
}

// todo
func (uh *userHandler) GetUserByEmail(w http.ResponseWriter, r *http.Request) {
	email := r.PathValue("email")
	if email == "" {
		utils.WriteError(w, http.StatusBadRequest, "user email must be provided")
		return
	}

	user, err := uh.service.GetUserByEmail(r.Context(), email)
	if err != nil {
		err_message := fmt.Sprintf("error while retrieving user\n%v", err)
		utils.WriteError(w, http.StatusBadRequest, err_message)
		return
	}

	utils.WriteJSON(w, http.StatusOK, dtos.User{
		ID:       user.ID.String(),
		Username: user.Username,
		Email:    user.Email,
	})
}

// todo
func (uh *userHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req dtos.User
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid json or wrong format")
		return
	}

	user, err := uh.service.CreateUser(r.Context(), dtos.User{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
	})

	if err != nil {
		err_message := fmt.Sprintf("error while creating user\n%v", err)
		utils.WriteError(w, http.StatusInternalServerError, err_message)
		return
	}

	utils.WriteJSON(w, http.StatusOK, user)
}
