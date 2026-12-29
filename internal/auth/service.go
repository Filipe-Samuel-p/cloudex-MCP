package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"github.com/Filipe-Samuel-p/cloudex-MCP/internal/user"
	"golang.org/x/crypto/bcrypt"
)

type UserFinder interface {
	FindByEmail(ctx context.Context, email string) (user.User, error)
}

type AuthService struct {
	UserFinder UserFinder
}

func (s *AuthService) Login(ctx context.Context, req LoginRequest) (LoginResponse, error) {

	user, err := s.UserFinder.FindByEmail(ctx, req.Email)
	if errors.Is(err, sql.ErrNoRows) {
		log.Printf("service - user not found: %v", err)
		return LoginResponse{}, fmt.Errorf("login: %w: %w", ErrInvalidCredentials, err)
	}
	if err != nil {
		log.Printf("service - user lookup failed: %v", err)
		return LoginResponse{}, fmt.Errorf("login: %w", err)
	}

	err = verifyPassword(user.Password, req.Password)
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		log.Printf("service - invalid password: %v", err)
		return LoginResponse{}, fmt.Errorf("login: %w: %w", ErrInvalidCredentials, err)
	}
	if err != nil {
		log.Printf("service - password not verified: %v", err)
		return LoginResponse{}, fmt.Errorf("login: checking password: %w", err)
	}

	token, err := CreateAccessToken(user)
	if err != nil {
		log.Printf("service - token not generated: %v", err)
		return LoginResponse{}, fmt.Errorf("login: %w", err)
	}

	log.Println("service - token generated")

	return LoginResponse{
		AccessToken: token,
	}, nil

}

func verifyPassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
