package services

import (
	"context"
	"datall3/internal/auth"
	"datall3/internal/database"
	"datall3/internal/dtos"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type UserService struct {
	queries *database.Queries
}

func NewUserService(q *database.Queries) *UserService {
	return &UserService{queries: q}
}

func (s *UserService) GetUsers(ctx context.Context) ([]database.User, error) {
	users, err := s.queries.GetUsers(ctx)
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (s *UserService) CreateUser(ctx context.Context, arg dtos.User) (database.User, error) {
	//validate email and username
	if arg.Username == "" || arg.Email == "" {
		return database.User{}, fmt.Errorf("username and email must be provided and you have username: %s & email: %s", arg.Username, arg.Email)
	}

	if len(arg.Username) < 3 {
		return database.User{}, fmt.Errorf("username must contain at least 3 chars lenght and you have %s (%d)", arg.Username, len(arg.Username))
	}

	//validate email is not duplicated
	_, err := s.queries.GetUserByEmail(ctx, arg.Email)

	if err == nil {
		return database.User{}, fmt.Errorf("email %s is already assigned to another user", arg.Email)
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return database.User{}, fmt.Errorf("unable to validate email duplication\n%w", err)
	}

	//validate username is not duplicated
	_, err = s.queries.GetUserByUsername(ctx, arg.Username)
	if err == nil {
		return database.User{}, fmt.Errorf("username %s is already assigned to another user", arg.Username)
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return database.User{}, fmt.Errorf("unable to validate username duplication\n%w", err)
	}

	//hash pwd todo
	if len(arg.Password) < 8 {
		return database.User{}, fmt.Errorf("password must contain at least 8 chars of lenght")
	}

	hashPwd, err := auth.HashPassword(arg.Password)
	if err != nil {
		return database.User{}, fmt.Errorf("password hashing error\n%w", err)
	}

	return s.queries.CreateUser(ctx, database.CreateUserParams{
		Username: arg.Username,
		Email: arg.Email,
		PasswordHash: hashPwd,
	})

}
