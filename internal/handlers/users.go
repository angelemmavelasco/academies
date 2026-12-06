package handlers

import (
	"datall3/internal/database"
	"datall3/internal/dtos"
	"datall3/internal/utils"
	"net/http"
	"uuid"
)

type UserHandler interface {
	GetUsers(w http.ResponseWriter, r *http.Request)
	GetUserByUsername(w http.ResponseWriter, r *http.Request)
	GetUserByEmail(w http.ResponseWriter, r *http.Request)
	CreateUser(w http.ResponseWriter, r *http.Request)
}

type userHandler struct {
	queries *database.Queries
}

func NewUserHandler(queries *database.Queries) UserHandler {
	return &userHandler{
		queries: queries,
	}
}

// todo
func (uh *userHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := uh.queries.GetUsers(r.Context())
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "unable to retreive users")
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

	
	utils.WriteJSON(w, http.StatusOK, dtos.User{
		ID:       "9C5D2B49-827D-4A6C-97B3-8C4762853BFE",
		Username: "a.velasco",
		Email:    "angel.emma.velasco@gmail.com",
	})
}

// todo
func (uh *userHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	userID := uuid.NewV4()

	utils.WriteJSON(w, http.StatusOK, dtos.User{
		ID:       string(userID[:]),
		Username: "new.user",
		Email:    "new.user@datall.com.mx",
	})
}
