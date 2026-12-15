package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/angelemmavelasco/academies/internal/auth"
	"github.com/angelemmavelasco/academies/internal/database"
	"github.com/angelemmavelasco/academies/internal/dtos"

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

// CreateUser returns
// This is not a direct call to database, this method is only for business logic and constraints validations.
func (s *UserService) CreateUser(ctx context.Context, arg dtos.User) (database.User, error) {
	//normalizing entries
	username, email, password := strings.TrimSpace(strings.ToLower(arg.Username)), strings.TrimSpace(strings.ToLower(arg.Email)), arg.Password

	//validate email and username
	if username == "" || email == "" {
		return database.User{}, fmt.Errorf("username and email must be provided and you have username: %s & email: %s", username, email)
	}

	if len(username) < 3 {
		return database.User{}, fmt.Errorf("username must contain at least 3 chars lenght and you have %s (%d)", username, len(username))
	}

	//validate email is not duplicated
	_, err := s.queries.GetUserByEmail(ctx, email)

	if err == nil {
		return database.User{}, fmt.Errorf("email %s is already assigned to another user", email)
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return database.User{}, fmt.Errorf("unable to validate email duplication. details: %w", err)
	}

	//validate username is not duplicated
	_, err = s.queries.GetUserByUsername(ctx, username)
	if err == nil {
		return database.User{}, fmt.Errorf("username %s is already assigned to another user", username)
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return database.User{}, fmt.Errorf("unable to validate username duplication. details: %w", err)
	}

	//hash pwd todo
	if len(password) < 8 {
		return database.User{}, fmt.Errorf("password must contain at least 8 chars of lenght")
	}

	hashPwd, err := auth.HashPassword(password)
	if err != nil {
		return database.User{}, fmt.Errorf("password hashing error. details: %w", err)
	}

	//call query, low layer
	newUser, err := s.queries.CreateUser(ctx, database.CreateUserParams{
		Username:     username,
		Email:        email,
		PasswordHash: hashPwd,
	})

	if err != nil {
		return database.User{}, fmt.Errorf("error while calling and saving into database. details: %w", err)
	}

	return newUser, nil
}

func (s *UserService) GetUserByEmail(ctx context.Context, email string) (database.User, error) {
	rtrvUser, err := s.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return database.User{}, fmt.Errorf("no user with email %s was found", email)
		} else {
			return database.User{}, fmt.Errorf("%w", err)
		}
	}

	return rtrvUser, nil
}

func (s *UserService) GetUserByUsername(ctx context.Context, username string) (database.User, error) {
	rtrvUser, err := s.queries.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return database.User{}, fmt.Errorf("no user with username %s was found", username)
		} else {
			return database.User{}, fmt.Errorf("%w", err)
		}
	}

	return rtrvUser, nil
}
