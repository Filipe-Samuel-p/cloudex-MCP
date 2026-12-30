package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type Repository interface {
	Insert(ctx context.Context, u UserCreate) (UserResponse, error)
	FindByID(ctx context.Context, userID uuid.UUID) (UserResponse, error)
}

type UserService struct {
	Repo Repository
}

func (s *UserService) CreateNewUser(ctx context.Context, u UserCreate) (UserResponse, error) {
	if u.Email == "" {
		return UserResponse{}, ErrEmailRequired
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return UserResponse{}, fmt.Errorf("gerando hash da senha: %w", err)
	}
	u.Password = string(hash)

	resp, err := s.Repo.Insert(ctx, u)
	if err != nil {
		return UserResponse{}, fmt.Errorf("criando usuário: %w", err)
	}
	return resp, nil
}

func (s *UserService) GetCurrentUser(ctx context.Context, token jwt.Token) (UserResponse, error) {

	stringUserID, err := token.Claims.GetSubject()
	if err != nil {
		return UserResponse{}, fmt.Errorf("obtendo ID do usuário: %w", err)
	}

	userID, err := uuid.Parse(stringUserID)
	if err != nil {
		return UserResponse{}, fmt.Errorf("ID do usuário inválido: %w", err)
	}

	resp, err := s.Repo.FindByID(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return UserResponse{}, fmt.Errorf("buscando usuário: %w: %w", ErrUserNotFound, err)
	}
	if err != nil {
		return UserResponse{}, fmt.Errorf("buscando usuário: %w", err)
	}
	return resp, nil
}
