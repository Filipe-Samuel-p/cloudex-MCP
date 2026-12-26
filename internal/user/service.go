package user

import (
	"context"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type Repository interface {
	Insert(ctx context.Context, u UserCreate) (UserResponse, error)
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
