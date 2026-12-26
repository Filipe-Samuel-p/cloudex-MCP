package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
)

type UserRepository struct {
	DB *sql.DB
}

// Insert grava o usuário. u.Password já deve chegar como hash.
func (r *UserRepository) Insert(ctx context.Context, u UserCreate) (UserResponse, error) {
	resp := UserResponse{Name: u.Name, Email: u.Email}
	err := r.DB.QueryRowContext(ctx,
		`INSERT INTO tb_user (name, email, password_hash) VALUES ($1, $2, $3)
		 ON CONFLICT (email) DO NOTHING RETURNING id`,
		u.Name, u.Email, u.Password).Scan(&resp.UserID)

	if errors.Is(err, sql.ErrNoRows) { // nada inserido: email repetido
		return UserResponse{}, ErrEmailTaken
	}
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Constraint == "tb_user_name_key" {
		return UserResponse{}, ErrNameTaken
	}
	if err != nil {
		return UserResponse{}, fmt.Errorf("insert user: %w", err)
	}
	return resp, nil
}
